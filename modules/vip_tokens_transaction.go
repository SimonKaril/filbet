package modules

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"strconv"
	"time"
)

const (
	vipTokensLockKey = "vip:tokens:transaction:%s"
	AddSymbol        = 1
	SubSymbol        = 2
	// 代币业务类型
	NewsTaskBusiness       TokensBusinessTypeConst = 10000 // 新手活动
	DailyTaskBusiness      TokensBusinessTypeConst = 20000 // 日常活动活动
	BackendScoreBusiness   TokensBusinessTypeConst = 30000 // 后台上下分
	ShopConsumeBusiness    TokensBusinessTypeConst = 40000 // 商城下单
	ActivityPointsBusiness TokensBusinessTypeConst = 50000 // 商城下单
	// 代币账变类型
	ReceiveCashType       TokensCashTypeConst = 100000 // 领取
	ConsumeCashType       TokensCashTypeConst = 100001 // 消费
	ManuallyClearCashType TokensCashTypeConst = 100002 // 手动清零
	UpwardScoreCashType   TokensCashTypeConst = 100003 // 手动上分
	DownwardScoreCashType TokensCashTypeConst = 100004 // 手动下分
)

type TokensCashTypeConst int64 // 代币账变类型
func (t TokensCashTypeConst) CashTypeName() string {
	return tokensBusinessTypeMap[t]
}

type TokensBusinessTypeConst int64 // 代币业务类型
func (t TokensBusinessTypeConst) BusinessTypeName() string {
	return tokensCashTypeMap[t]
}

var (
	// TokensBusinessTypeConst 代币业务类型
	tokensCashTypeMap = map[TokensBusinessTypeConst]string{
		NewsTaskBusiness:     "任务中心-新手任务",
		DailyTaskBusiness:    "任务中心-日常任务",
		BackendScoreBusiness: "上下分",
	}

	// TokensCashTypeConst 代币账变类型
	tokensBusinessTypeMap = map[TokensCashTypeConst]string{
		ReceiveCashType:       "领取",
		ConsumeCashType:       "消费",
		ManuallyClearCashType: "手动清零",
		UpwardScoreCashType:   "手动上分",
		DownwardScoreCashType: "手动下分",
	}
)

// VipTokensTransaction vip代币账变
type VipTokensTransaction struct {
	ID           string                  `json:"id" borm:"id"`
	BillNo       string                  `json:"bill_no" borm:"bill_no"`             // bill_no
	Pid          string                  `json:"pid" borm:"pid"`                     // 活动ID
	Uid          string                  `json:"uid" borm:"uid"`                     // 用户ID
	Username     string                  `json:"username" borm:"username"`           // 用户名
	Phone        string                  `json:"phone" borm:"phone"`                 // phone
	CashType     TokensCashTypeConst     `json:"cash_type" borm:"cash_type"`         // 帐变类型
	BusinessType TokensBusinessTypeConst `json:"business_type" borm:"business_type"` // 业务类型
	Symbol       int64                   `json:"symbol" borm:"symbol"`               // 符号1加，2减
	Amount       string                  `json:"amount" borm:"amount"`               // 账变金额
	BeforeAmount string                  `json:"before_amount" borm:"before_amount"` // 账变前的金额（钱包）
	AfterAmount  string                  `json:"after_amount" borm:"after_amount"`   // 账变后的金额（钱包）
	CreatedAt    int64                   `json:"created_at" borm:"created_at"`       // 帐变时间
	Remark       string                  `json:"remark" borm:"remark"`               // 备注
	OperatorUid  string                  `json:"operator_uid" borm:"operator_uid"`   // 操作人uid
	OperatorName string                  `json:"operator_name" borm:"operator_name"` // 操作人
}

type VipTokensTransactionInfo struct {
	Mb           Member                  `json:"member"`        // 会员信息
	BillNo       string                  `json:"bill_no"`       // 业务订单号
	Pid          string                  `json:"pid"`           // 子任务ID（vip任务中心）
	Amount       decimal.Decimal         `json:"amount"`        // 变动金额（正数）
	CashType     TokensCashTypeConst     `json:"cash_type"`     // 账变类型 查看 TokensCashTypeConst
	BusinessType TokensBusinessTypeConst `json:"business_type"` // 业务类型 查看 TokensBusinessTypeConst
	Remark       string                  `json:"remark"`        // 后台上下分备注
	OperatorUid  string                  `json:"operator_uid"`  // 后台操作人ID
	OperatorName string                  `json:"operator_name"` // 操作人（如果是会员发起的就是会员名称）
}

// tokensTransCallback 处理业务db操作
type tokensTransCallback func(ctx context.Context, tx *sql.Tx, info VipTokensTransactionInfo) error

func SubVipTokensTransaction(ctx context.Context, db *sql.DB, red *redis.ClusterClient, info VipTokensTransactionInfo, fn tokensTransCallback) error {

	var (
		err        error
		vipBalance string
		curTime    = time.Now()
	)

	if len(info.Mb.Uid) <= 0 {
		return errors.New("token")
	}
	if len(info.BillNo) <= 0 {
		return errors.New("info.BillNo is empty")
	}
	if info.Amount.IsZero() && info.CashType != ManuallyClearCashType {
		return errors.New("amount is zero")
	}
	lockKey := fmt.Sprintf(vipTokensLockKey, info.Mb.Uid)
	err = Lock(red, fmt.Sprintf(vipTokensLockKey, info.Mb.Uid))
	if err != nil {
		return errors.New("lock")
	}

	defer LockRelease(red, lockKey)
	// fb_vip_tokens_transaction
	uidInt, err := strconv.Atoi(info.Mb.Uid)
	if err != nil {
		fmt.Println("SubVipTokensTransaction err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("uid err")
	}
	_, err = b.Table(db, GetTableName(TableMembers)).
		Fields("tokens_balance").
		Where(b.Eq("uid", uidInt)).Select(&vipBalance)
	if err != nil {
		fmt.Println("SubVipTokensTransaction get balance err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("balance err")
	}

	beforeAmount, err := decimal.NewFromString(vipBalance)
	if err != nil {
		fmt.Println("SubVipTokensTransaction decimal.NewFromString err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("decimal.NewFromString err")
	}

	if beforeAmount.LessThan(info.Amount.Abs()) {
		return fmt.Errorf("余额不足")
	}

	if len(info.Pid) <= 0 {
		info.Pid = "0"
	}

	if len(info.OperatorUid) <= 0 {
		info.OperatorUid = "0"
	}
	afterAmount := beforeAmount.Sub(info.Amount.Abs())
	if info.CashType == ManuallyClearCashType {
		afterAmount, _ = decimal.NewFromString("0")
		info.Amount = beforeAmount
	}

	record := VipTokensTransaction{
		ID:           helper.GenId(),
		BillNo:       info.BillNo,
		Pid:          info.Pid,
		Uid:          info.Mb.Uid,
		Username:     info.Mb.Username,
		Phone:        info.Mb.Phone,
		CashType:     info.CashType,
		BusinessType: info.BusinessType,
		Symbol:       SubSymbol,
		Amount:       info.Amount.Abs().String(),
		BeforeAmount: beforeAmount.String(),
		AfterAmount:  afterAmount.String(),
		CreatedAt:    curTime.UnixMilli(),
		Remark:       info.Remark,
		OperatorUid:  info.OperatorUid,
		OperatorName: info.OperatorName,
	}
	err = b.Transaction(db, func(tx *sql.Tx) error {
		// data,err :=tx.Exec("select * from fb_members where uid= ? for update ",uidInt)
		//err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		//	Where(`user_id = ? and money_type=? `, req.UserId, merchantMoneyType).
		//	First(&userBalance).Error
		//if err != nil {
		//	return err
		//}
		// 单纯处理业务
		if fn != nil {
			err1 := fn(ctx, tx, info)
			if err1 != nil {
				return err1
			}
		}

		t := b.Table(tx, "fb_vip_tokens_transaction")
		_, err1 := t.Insert(&record)
		if err1 != nil {
			return err1
		}
		rowsAffected, err1 := b.Table(tx, GetTableName(TableMembers)).Where("uid = ? and  tokens_balance= ?",
			uidInt,
			vipBalance).
			Update(b.V{"tokens_balance": afterAmount.String()})
		if err1 != nil {
			return err1
		}

		if rowsAffected <= 0 {
			return fmt.Errorf("Operations are too frequent")
		}
		return nil
	})

	if err != nil {
		fmt.Println("SubVipTokensTransaction err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return err
	}
	MemberFlushOne(db, red, info.Mb.Uid)
	return nil
}

func AddVipTokensTransaction(ctx context.Context, db *sql.DB, red *redis.ClusterClient, info VipTokensTransactionInfo, fn tokensTransCallback) error {

	var (
		err        error
		vipBalance string
		curTime    = time.Now()
	)

	if len(info.Mb.Uid) <= 0 {
		return errors.New("token")
	}
	if len(info.BillNo) <= 0 {
		return errors.New("info.BillNo is empty")
	}
	if info.Amount.IsZero() {
		return errors.New("amount is zero")
	}

	lockKey := fmt.Sprintf(vipTokensLockKey, info.Mb.Uid)
	err = Lock(red, fmt.Sprintf(vipTokensLockKey, info.Mb.Uid))
	if err != nil {
		return errors.New("lock")
	}

	defer LockRelease(red, lockKey)
	// fb_vip_tokens_transaction
	uidInt, err := strconv.Atoi(info.Mb.Uid)
	if err != nil {
		fmt.Println("SubVipTokensTransaction err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("uid err")
	}
	_, err = b.Table(db, GetTableName(TableMembers)).
		Fields("tokens_balance").
		Where(b.Eq("uid", uidInt)).Select(&vipBalance)
	if err != nil {
		fmt.Println("SubVipTokensTransaction get balance err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("balance err")
	}

	beforeAmount, err := decimal.NewFromString(vipBalance)
	if err != nil {
		fmt.Println("SubVipTokensTransaction decimal.NewFromString err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("decimal.NewFromString err")
	}

	if len(info.Pid) <= 0 {
		info.Pid = "0"
	}

	if len(info.OperatorUid) <= 0 {
		info.OperatorUid = "0"
	}
	afterAmount := beforeAmount.Add(info.Amount.Abs())
	record := VipTokensTransaction{
		ID:           helper.GenId(),
		BillNo:       info.BillNo,
		Pid:          info.Pid,
		Uid:          info.Mb.Uid,
		Username:     info.Mb.Username,
		Phone:        info.Mb.Phone,
		CashType:     info.CashType,
		BusinessType: info.BusinessType,
		Symbol:       AddSymbol,
		Amount:       info.Amount.String(),
		BeforeAmount: beforeAmount.String(),
		AfterAmount:  afterAmount.String(),
		CreatedAt:    curTime.UnixMilli(),
		Remark:       info.Remark,
		OperatorUid:  info.OperatorUid,
		OperatorName: info.OperatorName,
	}
	err = b.Transaction(db, func(tx *sql.Tx) error {

		// data,err :=tx.Exec("select * from fb_members where uid= ? for update ",uidInt)
		//err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		//	Where(`user_id = ? and money_type=? `, req.UserId, merchantMoneyType).
		//	First(&userBalance).Error
		//if err != nil {
		//	return err
		//}
		// 单纯处理业务
		if fn != nil {
			err1 := fn(ctx, tx, info)
			if err1 != nil {
				return err1
			}
		}
		t := b.Table(tx, "fb_vip_tokens_transaction")
		_, err1 := t.Insert(&record)
		if err1 != nil {
			return err1
		}
		rowsAffected, err1 := b.Table(tx, GetTableName(TableMembers)).Where("uid = ? and  tokens_balance= ?",
			uidInt,
			vipBalance).
			Update(b.V{"tokens_balance": afterAmount.String()})
		if err1 != nil {
			return err1
		}

		if rowsAffected <= 0 {
			return fmt.Errorf("Operations are too frequent")
		}
		return nil
	})

	if err != nil {
		fmt.Println("SubVipTokensTransaction err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		//if strings.Contains(err.Error(), "Duplicate entry") {
		//	return errors.New("余额加款，重复提交～")
		//}
		return err
	}
	MemberFlushOne(db, red, info.Mb.Uid)
	return nil
}
