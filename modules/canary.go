package modules

import (
	"errors"
	"fmt"
	"github.com/levi380/contrib/conn"
	"github.com/redis/go-redis/v9"
)

type Canary struct {
	rdb *redis.ClusterClient
}

func NewCanary(addr []string, pwd string) *Canary {

	var obj Canary
	obj.rdb = conn.InitRedisCluster(addr, pwd, 0, 10)

	return &obj
}

func (that Canary) Append(key string, members ...any) (bool, error) {

	ok, err := that.check(key, true, members)
	if err != nil {
		return ok, err
	}

	cacheKey := that.buildKey(key)
	_, err = that.rdb.SAdd(ctx, cacheKey, members...).Result()
	if err != nil {
		return false, err
	}

	return true, nil
}

func (that Canary) Remove(key string, members ...any) (bool, error) {

	ok, err := that.check(key, true, members)
	if err != nil {
		return ok, err
	}

	cacheKey := that.buildKey(key)
	_, err = that.rdb.SRem(ctx, cacheKey, members...).Result()
	if err != nil {
		return false, err
	}

	return true, nil
}

func (that Canary) Delete(key string) (bool, error) {

	var members []any

	ok, err := that.check(key, false, members)
	if err != nil {
		return ok, err
	}

	cacheKey := that.buildKey(key)
	_, err = that.rdb.Del(ctx, cacheKey).Result()
	if err != nil {
		return false, err
	}

	return true, nil
}

func (that Canary) IsHit(key string, member any) bool {

	var hit bool

	ok, err := that.check(key, true, member)
	if err != nil {
		fmt.Printf("Canary.IsHit.Check.ERR %s %+v \n", key, member)
		return hit
	}

	if !ok {
		fmt.Printf("Canary.IsHit.Check.Failed %s\n", key)
		return hit
	}

	cacheKey := that.buildKey(key)
	hit = that.rdb.SIsMember(ctx, cacheKey, member).Val()

	return hit
}

func (that Canary) IsHitInCond(args map[string]any) bool {

	var hit bool

	for key, member := range args {

		if key == "" {
			continue
		}

		cacheKey := that.buildKey(key)
		if ok := that.rdb.SIsMember(ctx, cacheKey, member).Val(); ok {
			hit = true
			break
		}
	}

	return hit
}

func (that Canary) check(key string, ckMember bool, members ...any) (bool, error) {

	if key == "" {
		return false, errors.New("key is empty")
	}

	if !ckMember {
		return true, nil
	}

	if len(members) == 0 {
		return false, errors.New("members are empty")
	}

	return true, nil
}

func (that Canary) buildKey(key string) string {
	return fmt.Sprintf("fb:canary:%s", key)
}
