package modules

import (
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type DepositDb struct {
	Id                  string `json:"id" db:"id" borm:"id"`
	Uid                 string `json:"uid,omitempty" db:"uid" borm:"uid"`
	Username            string `json:"username,omitempty" db:"username" borm:"username"`
	ParentUid           string `borm:"parent_uid"  json:"parent_uid,omitempty"`   //父级代理id
	ParentName          string `borm:"parent_name"  json:"parent_name,omitempty"` //父级代理名
	Amount              string `json:"amount" db:"amount" borm:"amount"`
	ChannelCategory     string `json:"channel_category" db:"channel_category" borm:"channel_category"`
	ChannelName         string `json:"channel_name" db:"channel_name" borm:"channel_name"`
	Currency            string `json:"currency" db:"currency" borm:"currency"`
	ExternalOrderID     string `json:"external_order_id" db:"external_order_id" borm:"external_order_id"`
	ExternalTransId     string `json:"external_trans_id,omitempty" db:"external_trans_id" borm:"external_trans_id"`
	PaymentMethod       string `json:"payment_method,omitempty" db:"payment_method" borm:"payment_method"`
	RolloverMultiplier  string `json:"rollover_multiplier" db:"rollover_multiplier" borm:"rollover_multiplier"`
	Status              string `json:"status" db:"status" borm:"status"`
	PaidAt              int64  `json:"paid_at" db:"paid_at" borm:"paid_at"`
	CreatedAt           int64  `json:"created_at" db:"created_at" borm:"created_at"`
	UpdatedAt           int64  `json:"updated_at,omitempty" db:"updated_at" borm:"updated_at"`
	CancelReason        string `json:"cancel_reason,omitempty" db:"cancel_reason" borm:"cancel_reason"`
	PaymentChannelId    string `json:"payment_channel_id,omitempty" db:"payment_channel_id" borm:"payment_channel_id"`
	Remark              string `json:"remark,omitempty" db:"remark" borm:"remark"`
	Gt                  int    `json:"gt,omitempty" db:"gt" borm:"gt"`
	Phone               string `json:"phone,omitempty" db:"phone" borm:"phone"`
	Sid                 string `json:"sid,omitempty" db:"sid" borm:"sid"`
	PaidAmount          string `json:"paid_amount,omitempty" db:"paid_amount" borm:"paid_amount"` //到账金额
	PaymentName         string `json:"payment_name,omitempty"`
	ChannelImg          string `json:"channel_img,omitempty"`
	GamingSite          string `json:"gaming_site,omitempty"`
	Domain              string `json:"domain,omitempty" db:"domain" borm:"domain"`                            // 订单来源域名
	PaidAccountId       string `json:"paid_account_id,omitempty" db:"paid_account_id" borm:"paid_account_id"` // 入账账户ID
	Fee                 string `json:"fee,omitempty" db:"fee" borm:"fee"`                                     //手续费
	ActivityId          int64  `json:"activity_id" db:"activity_id" borm:"activity_id"`
	SaveTy              int64  `json:"save_ty" db:"save_ty" borm:"save_ty"` //1=会员提交 2=系统自动生成
	PaymentPlatformId   string `json:"payment_platform_id,omitempty" db:"payment_platform_id" borm:"payment_platform_id"`
	PaymentPlatformName string `json:"payment_platform_name,omitempty"`
}

func SetupCompletedDeposit(rdb *redis.ClusterClient, mb Member,
	amount decimal.Decimal, ct, ut int64) DepositDb {

	var pChannel PaymentChannel

	channelId, _ := GetRandomPayChannel(rdb, "deposit", true)
	if channelId != "" {
		pChannel, _ = PaymentRedis(rdb, channelId)
	} else {
		channelId = "0"
	}

	dep := DepositDb{
		Id:                 helper.GenId(),
		Uid:                mb.Uid,
		Username:           mb.Username,
		ParentUid:          mb.ParentUid,
		ParentName:         mb.ParentName,
		Amount:             amount.String(),
		ChannelCategory:    "E_WALLET",
		ChannelName:        pChannel.Name,
		Currency:           "PHP",
		PaymentMethod:      "WEB",
		RolloverMultiplier: "0",
		Status:             "COMPLETED",
		PaidAt:             ut,
		CreatedAt:          ct,
		UpdatedAt:          ut,
		CancelReason:       "",
		PaymentChannelId:   channelId,
		Remark:             "system load",
		Gt:                 0,
		Phone:              mb.Phone,
		Sid:                "0",
		Domain:             "",
		PaidAmount:         "0",
		Fee:                "0",
		SaveTy:             2,
		PaymentPlatformId:  pChannel.PaymentPlatformId,
	}

	return dep
}
