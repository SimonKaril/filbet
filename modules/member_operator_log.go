package modules

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-clients/golang"
	"github.com/beanstalkd/go-beanstalk"
	"github.com/redis/go-redis/v9"
	"time"

	"github.com/apache/rocketmq-client-go/v2/primitive"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

type MemberOperatorLogDb struct {
	Id            string `borm:"id" json:"id" db:"id"`                                     //id
	UserName      string `borm:"username" json:"username" db:"username"`                   //用户名
	Uid           string `borm:"uid" json:"uid" db:"uid"`                                  //用户id
	Ip            string `borm:"ip" json:"ip" db:"ip"`                                     // ip地址
	CountryCode   string `borm:"country_code" json:"country_code" db:"country_code"`       // 国家code
	Phone         string `borm:"phone" json:"phone" db:"phone"`                            // 电话号码
	OperatorType  string `borm:"operator_type" json:"operator_type" db:"operator_type"`    // 操作类型
	ClientId      string `borm:"client_id" json:"client_id" db:"client_id"`                // 位子
	Note          string `borm:"note" json:"note" db:"note"`                               // 内容
	Body          string `borm:"body" json:"body" db:"body"`                               // 内容
	Location      string `borm:"location" json:"location" db:"location"`                   // 客户端id
	ClientVersion string `borm:"client_version" json:"client_version" db:"client_version"` // 客户端版本
	RegDeviceNo   string `borm:"reg_device_no" json:"reg_device_no" db:"reg_device_no"`    // 设备ID
	RegDevice     string `borm:"reg_device" json:"reg_device" db:"reg_device"`             // 设备ID
	State         int64  `borm:"state" json:"state" db:"state"`                            // 提交结果 1成功  0失败
	CreatedAt     int64  `borm:"created_at" json:"created_at" db:"created_at"`             // 提交时间
	TimeConsuming int64  `borm:"time_consuming" json:"time_consuming" db:"time_consuming"` // 耗时毫秒
	Prefix        string `json:"prefix" `                                                  // 日志投递环境
	IsReg         int64  `json:"is_reg" `                                                  // 是否注册 1是 0否
	IsFirstToday  bool   `json:"is_first_today"`                                           //是否首次登录
}

/*
operatorResult [成功｜失败]
manticore meta.Manticore
tblName fmt.Sprintf("%s:rt_%s_member_operator_log", meta.MantiMaster, meta.Prefix)
operator [登陆|注册]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
*/
func InsertMemberLog(fctx *fasthttp.RequestCtx, manticore *sql.DB, tblName string, m Member, operator string, note string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		TimeConsuming: time.Since(startTime).Milliseconds(),
	}

	_, err := b.Table(manticore, tblName).InsertSQL(&log)
	if err != nil {
		fmt.Printf("InsertMemberLog %s err : %s\n", tblName, err.Error())
		return
	}
}

/*
operatorResult [成功｜失败]
operator [opt登陆|opt注册|glife登陆|glife注册]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
prefix etcd prefix环境变量
*/
func PublishMemberLog(fctx *fasthttp.RequestCtx, rProducer rocketmq.Producer, m Member, operator string, note string, prefix string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Prefix:        prefix,
	}
	bytes, _ := helper.JsonMarshal(log)
	err := rProducer.SendAsync(context.Background(),
		func(ctx context.Context, result *primitive.SendResult, e error) {
			if e != nil {
				fmt.Printf("receive message error: %s\n", e)
			}

		}, primitive.NewMessage(fmt.Sprintf("%s_member_login_log", prefix), bytes))

	if err != nil {
		fmt.Println("member_login_log err ", err, " data ", string(bytes))
	}
}

/*
operatorResult [成功｜失败]
operator [opt登陆|opt注册|glife登陆|glife注册]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
prefix etcd prefix环境变量
*/
func MemberLogByRedisStream(fctx *fasthttp.RequestCtx, redisStream *redis.Client, m Member, operator string, note string, prefix string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		Location:      DomainGetByReq(fctx),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Prefix:        prefix,
	}
	bytes, _ := helper.JsonMarshal(log)
	topic := fmt.Sprintf("%s_member_login_log", prefix)
	id, err := redisStream.XAdd(ctx, &redis.XAddArgs{
		Stream: topic,
		MaxLen: 10000,
		Values: map[string]interface{}{
			"data": string(bytes),
		},
	}).Result()
	if err != nil {
		fmt.Println("RedisStreamXAddERR ", topic, string(bytes), id, err.Error())
	}
}

/*
operatorResult [成功｜失败]
operator [opt登陆|opt注册|glife登陆|glife注册]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
prefix etcd prefix环境变量
*/
func MemberLogByBeanstalk(fctx *fasthttp.RequestCtx, bean *beanstalk.Conn, m Member, operator string, note string, prefix string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		Location:      DomainGetByReq(fctx),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Prefix:        prefix,
	}
	bytes, _ := helper.JsonMarshal(log)
	topic := fmt.Sprintf("%s_member_login_log", prefix)

	tube := beanstalk.NewTube(bean, topic)
	taskID, err := tube.Put(bytes, 0, 0, time.Hour)
	if err != nil {
		fmt.Println("MemberLogByBeanstalk ", topic, string(bytes), taskID, err.Error())
	}
}

func MemberLogByRocketMq(fctx *fasthttp.RequestCtx, producer golang.Producer, m Member, operator string, note string, prefix string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		Location:      DomainGetByReq(fctx),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Prefix:        prefix,
	}
	bytes, _ := helper.JsonMarshal(log)

	_, err := producer.Send(fctx, &golang.Message{
		Topic: GetTopic(prefix, MemberLoginLogQueue),
		Body:  bytes,
		Tag:   &log.Id,
	})
	if err != nil {
		fmt.Println("MemberLogByRocketMq ", GetTopic(prefix, MemberLoginLogQueue), string(bytes), err.Error())
	}
}

func MemberLogByKafka(fctx *fasthttp.RequestCtx, brokers []string, m Member, operator string, note string, prefix string, startTime time.Time, isReg int64, isFirstToday bool) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := MemberOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.Uid,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   m.CountryCode,
		Phone:         m.Phone,
		OperatorType:  operator,
		Note:          note,
		Body:          m.Source,
		ClientId:      string(fctx.Request.Header.Peek("d")),
		ClientVersion: string(fctx.Request.Header.Peek("X-Device-Version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().Unix(),
		Location:      DomainGetByReq(fctx),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Prefix:        prefix,
		IsReg:         isReg,
		IsFirstToday:  isFirstToday,
	}
	bytes, _ := helper.JsonMarshal(log)

	_, err := ProduceMessage(prefix, MemberLoginLogQueue, bytes, SetKafkaBrokers(brokers))
	if err != nil {
		fmt.Println("MemberLogByRocketMq", GetTopic(prefix, MemberLoginLogQueue), string(bytes), err.Error())
	}
}
