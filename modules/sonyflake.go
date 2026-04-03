package modules

import (
	"fmt"
	"log"
	"time"

	"github.com/sony/sonyflake/v2"
)

var sf *sonyflake.Sonyflake

// TODO 验证 TimeUnit 在相同机器号下降低ID碰撞概率
func init() {
	var err error
	st := sonyflake.Settings{
		TimeUnit:     5 * time.Millisecond, // 调整为 5ms
		BitsSequence: 10,                   // 序列 1024
	}
	sf, err = sonyflake.New(st) // 使用默认设置
	if err != nil {
		log.Fatalf("failed to create sonyflake: %v", err)
	}
}

func SfGenId() string {
	id, err := sf.NextID()
	if err != nil {
		fmt.Println("GenId NextID err = ", err)
		id, err = sf.NextID()
		return fmt.Sprintf("%d", id)
	}

	return fmt.Sprintf("%d", id)
}
