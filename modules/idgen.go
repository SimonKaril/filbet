package modules

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SegmentSize = int64(1024)
	LoadFactor  = 0.7
)

/* ================= Segment: 增加 CAS 保护 ================= */

type Segment struct {
	base int64
	end  int64
	seq  atomic.Int64
}

func NewSegment(base, size int64) *Segment {
	return &Segment{
		base: base,
		end:  base + size,
	}
}

// NextID 使用 CAS 确保 seq 绝不越界
func (s *Segment) NextID() (int64, bool) {
	for {
		cur := s.seq.Load()
		id := s.base + cur
		if id >= s.end {
			return 0, false
		}
		if s.seq.CompareAndSwap(cur, cur+1) {
			return id, true
		}
	}
}

// Take 使用 CAS 确保批量获取的连续性与安全性
func (s *Segment) Take(n int64) (start, end int64, ok bool) {
	for {
		cur := s.seq.Load()
		if s.base+cur+n > s.end {
			return 0, 0, false
		}
		if s.seq.CompareAndSwap(cur, cur+n) {
			return s.base + cur, s.base + cur + n - 1, true
		}
	}
}

func (s *Segment) Remaining() int64 {
	rem := s.end - (s.base + s.seq.Load())
	if rem < 0 {
		return 0
	}
	return rem
}

/* ================= Generator: 增加并发控制 ================= */

type ring struct {
	current   atomic.Pointer[Segment]
	next      atomic.Pointer[Segment]
	batch     atomic.Pointer[Segment]
	batchNext atomic.Pointer[Segment]

	loading  atomic.Bool
	syncLock sync.Mutex // 用于保护同步加载过程，防止惊群
}

type IdGenerator struct {
	redis *redis.ClusterClient
	rings sync.Map // tag -> *ring
}

func (g *IdGenerator) getRing(tag string) *ring {
	if r, ok := g.rings.Load(tag); ok {
		return r.(*ring)
	}
	r := &ring{}
	actual, _ := g.rings.LoadOrStore(tag, r)
	return actual.(*ring)
}

func (g *IdGenerator) fetchSegment(tag string) (*Segment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("id:leaf:%s", tag)
	max, err := g.redis.IncrBy(ctx, key, SegmentSize).Result()
	if err != nil {
		return nil, fmt.Errorf("redis error: %w", err)
	}
	return NewSegment(max-SegmentSize, SegmentSize), nil
}

/* ================= 逻辑优化 ================= */

func (g *IdGenerator) NextID(tag string) (int64, error) {
	r := g.getRing(tag)

	// 1. 尝试当前号段
	curr := r.current.Load()
	if curr != nil {
		if id, ok := curr.NextID(); ok {
			// 触发异步预加载

			threshold := float64(SegmentSize) * (1.0 - LoadFactor)
			preloadThreshold := int64(threshold)
			if curr.Remaining() < preloadThreshold {
				g.asyncPreload(tag, r, &r.next)
			}
			return id, nil
		}
	}

	// 2. 当前号段耗尽，尝试切换到 next
	r.syncLock.Lock()
	defer r.syncLock.Unlock()

	// Double check
	curr = r.current.Load()
	if curr != nil {
		if id, ok := curr.NextID(); ok {
			return id, nil
		}
	}
	next := r.next.Load()
	if next != nil {
		r.current.Store(next)
		r.next.Store(nil)
		id, ok := next.NextID()
		if !ok {
			return 0, errors.New("segment exhausted after switch")
		}
		return id, nil
	}

	// 3. 兜底：彻底没号了，同步加载
	seg, err := g.fetchSegment(tag)
	if err != nil {
		return 0, err
	}
	r.current.Store(seg)
	id, ok := seg.NextID()
	if !ok {
		return 0, errors.New("new segment empty (should not happen)")
	}
	return id, nil
}

func (g *IdGenerator) Batch(tag string, n int64) (int64, int64, error) {
	if n <= 0 || n > SegmentSize {
		return 0, 0, errors.New("invalid batch size")
	}
	r := g.getRing(tag)

	// 1. 尝试从 batch 号段取
	b := r.batch.Load()
	if b != nil {
		if start, end, ok := b.Take(n); ok {
			return start, end, nil
		}
	}

	// 2. 切换或同步加载
	r.syncLock.Lock()
	defer r.syncLock.Unlock()

	// Double Check
	b = r.batch.Load()
	if b != nil {
		if start, end, ok := b.Take(n); ok {
			return start, end, nil
		}
	}
	next := r.batchNext.Load()
	if next != nil {
		r.batch.Store(next)
		r.batchNext.Store(nil)
		start, end, ok := next.Take(n)
		if !ok {
			return 0, 0, errors.New("batch take failed")
		}
		return start, end, nil
	}

	seg, err := g.fetchSegment(tag)
	if err != nil {
		return 0, 0, err
	}
	r.batch.Store(seg)
	start, end, ok := seg.Take(n)
	if !ok {
		return 0, 0, errors.New("batch take failed")
	}
	return start, end, nil

}

func (g *IdGenerator) asyncPreload(tag string, r *ring, slot *atomic.Pointer[Segment]) {
	if !r.loading.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer r.loading.Store(false)
		if slot.Load() != nil {
			return
		}
		seg, err := g.fetchSegment(tag)
		if err != nil {
			log.Printf("[idgen] preload error: %v", err)
			return
		}
		slot.Store(seg)
	}()
}
