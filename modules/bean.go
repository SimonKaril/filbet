package modules

import (
	"errors"
	"fmt"
	"github.com/beanstalkd/go-beanstalk"
	"time"
)

type BeanPublishArgs struct {
	Conn    *beanstalk.Conn
	Prefix  string
	Topic   string
	Payload []byte
	Delay   time.Duration
	Ttr     time.Duration
	IsDebug bool
}

type GameDispatchPayload struct {
	Uid     string `json:"uid"`
	LoginAt int64  `json:"login_at"`
	Device  int    `json:"device"`
}

type AgencySettlePayload struct {
	Uid            string `json:"uid"`
	LastSettleType int    `json:"last_settle_type"`
	LastAccType    int    `json:"last_acc_type"`
	SetSettleType  int    `json:"set_settle_type"`
	SetAccType     int    `json:"set_acc_type"`
	SetType        int    `json:"set_type"`       // 设置类型 1 修改settle_type 2 修改acc_type 3 都修改
	EffectiveDate  int    `json:"effective_date"` // 生效日期
}

func BeansPublish(args BeanPublishArgs) (uint64, error) {

	if args.Conn == nil {
		return 0, errors.New("beans conn is nil")
	}

	topic := args.Prefix + "_" + args.Topic
	tube := beanstalk.NewTube(args.Conn, topic)
	if args.Ttr == 0 {
		args.Ttr = 5 * time.Minute
	}

	taskID, err := tube.Put(args.Payload, 0, time.Second*args.Delay, args.Ttr)
	if err != nil {
		return taskID, err
	}

	if args.IsDebug {
		fmt.Println("BeansPublishSucceed", topic, taskID, time.Second*args.Delay, string(args.Payload))
	}

	return taskID, nil
}
