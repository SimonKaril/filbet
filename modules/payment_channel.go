package modules

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"lukechampine.com/frand"
)

type PaymentChannel struct {
	Id                  string `json:"id,omitempty" borm:"id"`
	PaymentId           string `json:"payment_id,omitempty" borm:"payment_id"`
	PaymentName         string `json:"payment_name,omitempty" borm:"payment_name"`
	PaymentPlatformId   string `json:"payment_platform_id,omitempty" borm:"payment_platform_id"`
	PaymentPlatformName string `json:"payment_platform_name,omitempty" borm:"payment_platform_name"`
	Name                string `json:"name,omitempty" borm:"name"`
	TaName              string `json:"ta_name,omitempty" borm:"ta_name"`
	Config              string `json:"config,omitempty" borm:"config"`
	Mode                string `json:"mode,omitempty" borm:"mode"` //deposit 代收  withdraw 代付
	Flag                int    `json:"flag,omitempty" borm:"flag"` //通道类型 1 银行卡 ,2 电子钱包 3 信用卡, 4 加密货币,5 预付卡,6 third_party 7 线下
	State               int    `json:"state,omitempty" borm:"state"`
	Remark              string `json:"remark,omitempty"  borm:"remark"`
	CreatedAt           int64  `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt           int64  `json:"updated_at,omitempty" borm:"updated_at"`
	UpdatedUid          string `json:"updated_uid,omitempty" borm:"updated_uid"`
	UpdatedName         string `json:"updated_name,omitempty" borm:"updated_name"`
	Img                 string `json:"img,omitempty" borm:"img"`
	Sort                int    `json:"sort,omitempty" borm:"sort"`
	EnableTimeout       int    `json:"enable_timeout,omitempty" borm:"enable_timeout"`
	TimeoutHour         int    `json:"timeout_hour,omitempty" borm:"timeout_hour"`
	SupportLevel        string `json:"support_level,omitempty" borm:"support_level"`
}

type PayChannelRedis struct {
	Id                string   `json:"id"`
	PaymentPlatformId string   `json:"payment_platform_id"`
	Name              string   `json:"name"`
	Mode              string   `json:"mode"`
	PaymentName       string   `json:"payment_name"`
	Flag              int      `json:"flag"`
	Sort              int      `json:"sort"`
	MinAmount         string   `json:"min_amount"`
	MaxAmount         string   `json:"max_amount"`
	AmountLimit       []string `json:"amount_limit"`
	Config            string   `json:"config"`
	EnableTimeout     int      `json:"enable_timeout"`
	TimeoutHour       int      `json:"timeout_hour"`
	SupportLevel      string   `json:"support_level"`
}

type PaymentPlatformDb struct {
	Id              string `json:"id" borm:"id"`
	Name            string `json:"name" borm:"name"`
	TaName          string `json:"ta_name" borm:"ta_name"`
	Mode            string `json:"mode" borm:"mode"` //deposit 代收  withdraw 代付
	State           int    `json:"state" borm:"state"`
	SupportDevice   string `json:"support_device" borm:"support_device"`
	SupportLevel    string `json:"support_level" borm:"support_level"`
	MinAmount       string `json:"min_amount" borm:"min_amount"`
	MaxAmount       string `json:"max_amount" borm:"max_amount"`
	PayOptions      string `json:"pay_options" borm:"pay_options"`
	FirstPayOptions string `json:"first_pay_options" borm:"first_pay_options"`
	UpdatedUid      string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName     string `json:"updated_name" borm:"updated_name"`
	Img             string `json:"img" borm:"img"`
	Sort            int    `json:"sort" borm:"sort"`
	CreatedAt       int64  `json:"created_at" borm:"created_at"`
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`
	Cate            int    `json:"cate" borm:"cate"`
	Ty              int    `json:"ty,omitempty"` //1 webPay 2 billPay 3 bankTransfer 4 qrcode 5 miniAPP 6 filCoins
}

func PaymentRedis(rdb *redis.ClusterClient, id string) (PaymentChannel, error) {

	var data PaymentChannel

	key := fmt.Sprintf("payment:channel:%s", id)
	payload, err := rdb.Get(ctx, key).Bytes()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return data, nil
		}
		fmt.Println("PaymentRedisGetChannelERR: ", id, err)
		return data, err
	}

	err = cbor.Unmarshal(payload, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func ChannelListResRedis(rdb *redis.ClusterClient, chanMode string) ([]PayChannelRedis, error) {

	var result []PayChannelRedis

	payload, err := rdb.HGet(ctx, "f:channel", chanMode).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return result, nil
		}
		return result, err
	}

	err = cbor.Unmarshal(payload, &result)

	return result, err
}

// GetRandomPayChannel 随机获取当前可用的支付通道ID
func GetRandomPayChannel(rdb *redis.ClusterClient, chanMode string, useGuaranteed bool) (string, error) {

	list, err := ChannelListResRedis(rdb, chanMode)
	if err != nil {
		return "", err
	}

	cnt := len(list)
	if cnt == 0 {
		if useGuaranteed {
			guaranteed := "1010"
			fmt.Println("RandomPayChannel.Hit", guaranteed)
			return guaranteed, nil
		}
		return "", nil
	}

	idx := 0
	if cnt > 1 {
		idx = frand.Intn(cnt - 1)
	}

	return list[idx].Id, nil
}

func ChannelPayment(db *sql.DB) (map[string]PaymentChannel, error) {

	var (
		channel        []PaymentChannel
		channelPayment = make(map[string]PaymentChannel)
	)
	_, err := b.Table(db, "fb_payment_channel").Where(b.Cond("state = 1")).Select(&channel)
	if err != nil {
		return channelPayment, err
	}
	if len(channel) == 0 {
		return channelPayment, nil
	}

	for _, data := range channel {
		channelPayment[data.PaymentPlatformId] = data
	}

	return channelPayment, nil
}

func PaymentPlatform(db *sql.DB) (map[string]PaymentPlatformDb, error) {

	var (
		platform        []PaymentPlatformDb
		platformPayment = make(map[string]PaymentPlatformDb)
	)
	_, err := b.Table(db, "fb_payment_platform").Where(b.Cond("state = 1")).Select(&platform)
	if err != nil {
		return platformPayment, err
	}
	if len(platform) == 0 {
		return platformPayment, nil
	}

	for _, data := range platform {
		platformPayment[data.Id] = data
	}

	return platformPayment, nil
}

// GetPaymentChannel 获取支付通道
func GetPaymentChannel(rdb *redis.ClusterClient, id, mode string) (PayChannelRedis, error) {

	var rsp PayChannelRedis

	list, err := ChannelListResRedis(rdb, mode)
	if err != nil {
		return rsp, err
	}

	if len(list) == 0 {
		return rsp, nil
	}

	for _, data := range list {
		if data.Id == id {
			rsp = data
			break
		}
	}

	return rsp, nil
}
