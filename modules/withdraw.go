package modules

import (
	"database/sql"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type WithdrawDb struct {
	Id                  string `json:"id,omitempty" db:"id" borm:"id"`
	Uid                 string `json:"uid,omitempty" db:"uid" borm:"uid"`
	Username            string `json:"username,omitempty" db:"username" borm:"username"`
	Account             string `json:"account,omitempty" db:"account" borm:"account"`
	ParentUid           string `borm:"parent_uid" db:"parent_uid"   json:"parent_uid,omitempty"`    //父级代理id
	ParentName          string `borm:"parent_name" db:"parent_name"   json:"parent_name,omitempty"` //父级代理名
	AccountID           string `json:"account_id,omitempty" db:"account_id" borm:"account_id"`
	Amount              string `json:"amount,omitempty" db:"amount" borm:"amount"`
	ChannelCategory     string `json:"channel_category,omitempty" db:"channel_category" borm:"channel_category"`
	ChannelName         string `json:"channel_name,omitempty" db:"channel_name" borm:"channel_name"`
	Currency            string `json:"currency,omitempty" db:"currency" borm:"currency"`
	ExternalOrderID     string `json:"external_order_id,omitempty" db:"external_order_id" borm:"external_order_id"`
	ExternalTransId     string `json:"external_trans_id,omitempty" db:"external_trans_id" borm:"external_trans_id"`
	FirstName           string `json:"first_name,omitempty" db:"first_name" borm:"first_name"`
	MiddleName          string `json:"middle_name,omitempty" db:"middle_name" borm:"middle_name"`
	LastName            string `json:"last_name,omitempty" db:"last_name" borm:"last_name"`
	Status              string `json:"status,omitempty" db:"status" borm:"status"`
	CreatedAt           int64  `json:"created_at,omitempty" db:"created_at" borm:"created_at"`
	UpdatedAt           int64  `json:"updated_at,omitempty" db:"updated_at" borm:"updated_at"`
	Reviewer            string `json:"reviewer,omitempty"  db:"reviewer" borm:"reviewer"`
	ReviewedAt          int64  `json:"reviewed_at,omitempty" db:"reviewed_at" borm:"reviewed_at"`
	Comment             string `json:"comment,omitempty" db:"comment" borm:"comment"`
	CancelReason        string `json:"cancel_reason,omitempty" db:"cancel_reason" borm:"cancel_reason"`
	PaymentChannelId    string `json:"payment_channel_id,omitempty" db:"payment_channel_id" borm:"payment_channel_id"`
	Approval            int    `json:"approval" db:"approval" borm:"approval"`
	Payout              int    `json:"payout" db:"payout" borm:"payout"`
	Phone               string `json:"phone,omitempty" db:"phone" borm:"phone"`
	Sid                 string `json:"sid,omitempty" db:"sid" borm:"sid"`
	Domain              string `json:"domain,omitempty" db:"domain" borm:"domain"`
	PaidAmount          string `json:"paid_amount,omitempty" db:"paid_amount" borm:"paid_amount"` // 到账金额
	Fee                 string `json:"fee,omitempty" db:"fee" borm:"fee"`
	SaveTy              int64  `json:"save_ty" db:"save_ty" borm:"save_ty"` //1=会员提交 2=系统自动生成
	PaymentName         string `json:"payment_name,omitempty"`
	MemberStatus        string `json:"member_status,omitempty"`
	ChannelImg          string `json:"channel_img,omitempty"`
	GamingSite          string `json:"gaming_site,omitempty"` // 手续费
	PaymentPlatformId   string `json:"payment_platform_id,omitempty" db:"payment_platform_id" borm:"payment_platform_id"`
	PaymentPlatformName string `json:"payment_platform_name,omitempty" `
	BankName            string `json:"bank_name,omitempty" db:"bank_name" borm:"bank_name"`
	BankCode            string `json:"bank_code,omitempty" db:"bank_code" borm:"bank_code"`
	Method              string `json:"method,omitempty"`
	MethodImg           string `json:"method_img,omitempty"`
}

// WithdrawsLimitRecord 提现限制记录
type WithdrawsLimitRecord struct {
	ID           string `json:"id" borm:"id"`
	Uid          string `json:"uid" borm:"uid"`                     // 用户ID
	Username     string `json:"username" borm:"username"`           // 用户名
	Phone        string `json:"phone" borm:"phone"`                 // 手机号
	ParentUid    string `json:"parent_uid" borm:"parent_uid"`       // 上级UID
	ParentName   string `json:"parent_name" borm:"parent_name"`     // 上级用户名
	State        int64  `json:"state" borm:"state"`                 // 状态 1限制，2手动解除限制，3超时解除限制
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
	LimitAt      int64  `json:"limit_at" borm:"limit_at"`           // 限制时间
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`       // 更新时间
	LimitTy      int64  `json:"limit_ty" borm:"limit_ty"`           // 限制类型
	OperatorName string `json:"operator_name" borm:"operator_name"` // 操作人
}

func SetupCompletedWithdraw(db *sql.DB, rdb *redis.ClusterClient, mb Member,
	amount decimal.Decimal, ct, ut int64) WithdrawDb {

	var (
		acc      FinanceAccount
		pChannel PaymentChannel
	)

	channelId, _ := GetRandomPayChannel(rdb, "withdraw", true)
	if channelId != "" {
		pChannel, _ = PaymentRedis(rdb, channelId)
		acc, _ = FinanceAccountFindWithCache(db, rdb, mb.Uid, pChannel.PaymentPlatformId)
	} else {
		channelId = "0"
	}

	data := WithdrawDb{
		Id:               helper.GenId(),
		Uid:              mb.Uid,
		Username:         mb.Username,
		ParentUid:        mb.ParentUid,
		ParentName:       mb.ParentName,
		Phone:            mb.Phone,
		Account:          acc.Account,
		AccountID:        acc.Id,
		Amount:           amount.String(),
		ChannelCategory:  "E_WALLET",
		ChannelName:      pChannel.Name,
		Currency:         "PHP",
		ExternalOrderID:  helper.GenId(),
		ExternalTransId:  "",
		FirstName:        acc.FirstName,
		MiddleName:       acc.MiddleName,
		LastName:         acc.LastName,
		Status:           "completed",
		CreatedAt:        ct,
		UpdatedAt:        ut,
		Reviewer:         "system",
		ReviewedAt:       ut,
		Comment:          "system load",
		CancelReason:     "",
		PaymentChannelId: channelId,
		Approval:         3,
		Payout:           2,
		Sid:              "0",
		Domain:           "",
		PaidAmount:       amount.String(),
		Fee:              "0",
		SaveTy:           2,
	}

	return data
}
