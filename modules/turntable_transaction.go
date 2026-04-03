package modules

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
)

type TurntableCashTypeConst int64 // 代币账变类型
func (t TurntableCashTypeConst) CashTypeName() string {
	return turntableBusinessTypeMap[t]
}

type TurntableTypeConst int64 // 转盘类型
func (t TurntableTypeConst) BusinessTypeName() string {
	return turntableCashTypeMap[t]
}

const (
	TurntableByLucky  = 1 // lucky 幸运转盘
	TurntableByRoyal  = 2 // royal 皇家转盘
	TurntableByLegend = 3 // legend 传奇转盘

	TurntableActionIssuance    = 1 // issuance 结算发放
	TurntableActionConsumption = 2 // consumption 旋转消耗
	TurntableActionDestruction = 3 // destruction 失效销毁
)

var (
	turntableLockKey = "turntable:transaction:%s"
	// TokensBusinessTypeConst 代币业务类型
	turntableCashTypeMap = map[TurntableTypeConst]string{
		TurntableByLucky:  "幸运转盘",
		TurntableByRoyal:  "皇家转盘",
		TurntableByLegend: "传奇转盘",
	}

	// TokensCashTypeConst 代币账变类型
	turntableBusinessTypeMap = map[TurntableCashTypeConst]string{
		TurntableActionIssuance:    "结算发放",
		TurntableActionConsumption: "旋转消耗",
		TurntableActionDestruction: "失效销毁",
	}
)

type TurntableTransactionInfo struct {
	Mb           Member                 `json:"member"`        // 会员信息
	BillNo       string                 `json:"bill_no"`       // 业务订单号
	Level        string                 `json:"level"`         // level
	BetAmount    string                 `json:"bet_amount"`    // bet_amount
	Pid          string                 `json:"pid"`           // 子任务ID
	Num          int64                  `json:"num"`           // 变动数量（正数）
	CashType     TurntableCashTypeConst `json:"cash_type"`     // 账变类型 查看 TurntableCashTypeConst
	BusinessType TurntableTypeConst     `json:"business_type"` // 业务类型 查看 TurntableTypeConst
	Remark       string                 `json:"remark"`        // 后台上下分备注
	OperatorUid  string                 `json:"operator_uid"`  // 后台操作人ID
	OperatorName string                 `json:"operator_name"` // 操作人（如果是会员发起的就是会员名称）
}

// tokensTransCallback 处理业务db操作
type TurntableTransCallback func(ctx context.Context, tx *sql.Tx, info TurntableTransactionInfo) error

func SubTurntableTransaction(ctx context.Context, db *sql.DB, red *redis.ClusterClient, info TurntableTransactionInfo, fn TurntableTransCallback) error {

	var (
		err          error
		turntableNum PromoTurntableUserNumDb
		curTime      = time.Now()
		beforeAmount int64
	)

	if len(info.Mb.Uid) <= 0 {
		return errors.New("token")
	}
	if len(info.BillNo) <= 0 {
		return errors.New("info.BillNo is empty")
	}
	if info.Num <= 0 {
		return errors.New("amount is zero")
	}
	lockKey := fmt.Sprintf(turntableLockKey, info.Mb.Uid)
	err = Lock(red, lockKey)
	if err != nil {
		return errors.New("lock")
	}

	defer LockRelease(red, lockKey)
	// fb_vip_tokens_transaction
	uidInt, err := strconv.Atoi(info.Mb.Uid)
	if err != nil {
		fmt.Println("SubTurntableTransaction err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("uid err")
	}
	_, err = b.Table(db, "fb_promo_turntable_user_num").
		Where(b.Eq("uid", uidInt)).Select(&turntableNum)
	if err != nil {
		fmt.Println("SubTurntableTransaction get balance err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("num err")
	}

	// TODO 补全缺失数据
	if len(turntableNum.Uid) <= 0 {
		_, err = b.Table(db, "fb_promo_turntable_user_num").Insert(&PromoTurntableUserNumDb{
			ID:           helper.GenId(),
			Uid:          info.Mb.Uid,
			Username:     info.Mb.Username,
			Phone:        info.Mb.Phone,
			LastTransId:  "0",
			Bonus:        "0",
			LastRewardId: "0",
			NetAmount:    "0",
			CreatedAt:    curTime.UnixMilli(),
		})
		if err != nil {
			fmt.Println("SubTurntableTransaction fb_promo_turntable_user_num err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
			return fmt.Errorf("fb_promo_turntable_user_num err")
		}
	}

	switch info.BusinessType {
	case TurntableByLucky: // lucky 幸运转盘
		beforeAmount = turntableNum.LuckyNum
	case TurntableByRoyal: // royal 皇家转盘
		beforeAmount = turntableNum.RoyalNum
	case TurntableByLegend: // legend 传奇转盘
		beforeAmount = turntableNum.LegendNum
	}

	if beforeAmount < info.Num {
		return fmt.Errorf("数量不足")
	}

	if len(info.Pid) <= 0 {
		info.Pid = "0"
	}

	if len(info.OperatorUid) <= 0 {
		info.OperatorUid = "0"
	}

	afterAmount := beforeAmount - info.Num
	record := PromoTurntableNumTransactionDb{
		ID:           helper.GenId(),
		BillNo:       info.BillNo,
		Pid:          info.Pid,
		Uid:          info.Mb.Uid,
		Vip:          info.Level,
		Username:     info.Mb.Username,
		Phone:        info.Mb.Phone,
		CashType:     info.CashType,
		BusinessType: info.BusinessType,
		Symbol:       SubSymbol,
		Num:          info.Num,
		BeforeNum:    beforeAmount,
		AfterNum:     afterAmount,
		CreatedAt:    curTime.UnixMilli(),
		Remark:       info.Remark,
		OperatorUid:  info.OperatorUid,
		OperatorName: info.OperatorName,
	}

	err = b.Transaction(db, func(tx *sql.Tx) error {

		// 单纯处理业务
		if fn != nil {
			err1 := fn(ctx, tx, info)
			if err1 != nil {
				return err1
			}
		}

		t := b.Table(tx, "fb_promo_turntable_num_transaction")
		_, err1 := t.Insert(&record)
		if err1 != nil {
			return err1
		}

		var userNum b.V
		switch info.BusinessType {
		case TurntableByLucky: // lucky 幸运转盘
			userNum = b.V{"lucky_num": afterAmount}
			if info.CashType == TurntableActionDestruction {
				userNum["lucky_destroy"] = turntableNum.LuckyDestroy + info.Num
			}
		case TurntableByRoyal: // royal 皇家转盘
			userNum = b.V{"royal_num": afterAmount}
			if info.CashType == TurntableActionDestruction {
				userNum["royal_destroy"] = turntableNum.RoyalDestroy + info.Num
			}
		case TurntableByLegend: // legend 传奇转盘
			userNum = b.V{"legend_num": afterAmount}
			if info.CashType == TurntableActionDestruction {
				userNum["legend_destroy"] = turntableNum.LegendDestroy + info.Num
			}
		}

		rowsAffected, err1 := b.Table(tx, "fb_promo_turntable_user_num").Where(
			b.Eq("uid", uidInt)).
			Update(userNum)
		if err1 != nil {
			return err1
		}

		if rowsAffected <= 0 {
			return fmt.Errorf("Operations are too frequent")
		}
		return nil
	})

	if err != nil {
		fmt.Println("SubTurntableTransaction err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return err
	}
	return nil
}

func AddTurntableTransaction(ctx context.Context, db *sql.DB, red *redis.ClusterClient, info TurntableTransactionInfo, fn TurntableTransCallback) error {

	var (
		err          error
		curTime      = time.Now()
		beforeAmount int64
		turntableNum PromoTurntableUserNumDb
	)

	if len(info.Mb.Uid) <= 0 {
		return errors.New("token")
	}
	if len(info.BillNo) <= 0 {
		return errors.New("info.BillNo is empty")
	}
	if info.Num <= 0 {
		return errors.New("num is zero")
	}

	lockKey := fmt.Sprintf(turntableLockKey, info.Mb.Uid)
	err = Lock(red, lockKey)
	if err != nil {
		return errors.New("lock")
	}

	defer LockRelease(red, lockKey)

	uidInt, err := strconv.Atoi(info.Mb.Uid)
	if err != nil {
		fmt.Println("AddTurntableTransaction err", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("uid err")
	}
	_, err = b.Table(db, "fb_promo_turntable_user_num").
		Where(b.Eq("uid", uidInt)).Select(&turntableNum)
	if err != nil {
		fmt.Println("AddTurntableTransaction get balance err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		return fmt.Errorf("fb_promo_turntable_user_num err")
	}

	// TODO 补全缺失数据,正常是不会执行到，兜底策略
	if len(turntableNum.Uid) <= 0 {
		_, err = b.Table(db, "fb_promo_turntable_user_num").Insert(&PromoTurntableUserNumDb{
			ID:           helper.GenId(),
			Uid:          info.Mb.Uid,
			Username:     info.Mb.Username,
			Phone:        info.Mb.Phone,
			Bonus:        "0",
			LastTransId:  "0",
			LastRewardId: "0",
			NetAmount:    "0",
			CreatedAt:    curTime.UnixMilli(),
		})
		if err != nil {
			fmt.Println("AddTurntableTransaction fb_promo_turntable_user_num err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
			return fmt.Errorf("fb_promo_turntable_user_num err")
		}
	}

	switch info.BusinessType {
	case TurntableByLucky: // lucky 幸运转盘
		beforeAmount = turntableNum.LuckyNum
	case TurntableByRoyal: // royal 皇家转盘
		beforeAmount = turntableNum.RoyalNum
	case TurntableByLegend: // legend 传奇转盘
		beforeAmount = turntableNum.LegendNum
	}

	if len(info.Pid) <= 0 {
		info.Pid = "0"
	}

	if len(info.OperatorUid) <= 0 {
		info.OperatorUid = "0"
	}
	afterAmount := beforeAmount + info.Num
	record := PromoTurntableNumTransactionDb{
		ID:           helper.GenId(),
		BillNo:       info.BillNo,
		Pid:          info.Pid,
		Uid:          info.Mb.Uid,
		Vip:          info.Level,
		Username:     info.Mb.Username,
		Phone:        info.Mb.Phone,
		CashType:     info.CashType,
		BusinessType: info.BusinessType,
		Symbol:       AddSymbol,
		Num:          info.Num,
		BeforeNum:    beforeAmount,
		AfterNum:     afterAmount,
		CreatedAt:    curTime.UnixMilli(),
		Remark:       info.Remark,
		OperatorUid:  info.OperatorUid,
		OperatorName: info.OperatorName,
	}
	err = b.Transaction(db, func(tx *sql.Tx) error {
		// 单纯处理业务
		if fn != nil {
			err1 := fn(ctx, tx, info)
			if err1 != nil {
				return err1
			}
		}
		t := b.Table(tx, "fb_promo_turntable_num_transaction")
		_, err1 := t.Insert(&record)
		if err1 != nil {
			return err1
		}
		var userNum b.V
		switch info.BusinessType {
		case TurntableByLucky: // lucky 幸运转盘
			userNum = b.V{
				"lucky_num":       afterAmount,
				"lucky_num_total": turntableNum.LuckyNumTotal + info.Num,
				"last_trans_id":   record.ID,
			}
		case TurntableByRoyal: // royal 皇家转盘
			userNum = b.V{
				"royal_num":       afterAmount,
				"royal_num_total": turntableNum.RoyalNumTotal + info.Num,
				"last_trans_id":   record.ID,
			}
		case TurntableByLegend: // legend 传奇转盘
			userNum = b.V{
				"legend_num":       afterAmount,
				"legend_num_total": turntableNum.LegendNumTotal + info.Num,
				"last_trans_id":    record.ID,
			}
		}
		rowsAffected, err1 := b.Table(tx, "fb_promo_turntable_user_num").Where(
			b.Eq("uid", uidInt),
		).
			Update(userNum)
		if err1 != nil {
			return err1
		}

		if rowsAffected <= 0 {
			return fmt.Errorf("Operations are too frequent")
		}
		return nil
	})

	if err != nil {
		fmt.Println("AddTurntableTransaction err ", err, " uid ", info.Mb.Uid, " username ", info.Mb.Username)
		//if strings.Contains(err.Error(), "Duplicate entry") {
		//	return errors.New("余额加款，重复提交～")
		//}
		return err
	}
	return nil
}
