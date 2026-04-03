package modules

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
)

type MemberBalance struct {
	Uid          string `borm:"uid" db:"uid" json:"uid"`
	Balance      string `borm:"balance"  db:"balance" json:"balance,omitempty"`                   //余额
	Available    string `borm:"available"  db:"available" json:"available,omitempty"`             //可用余额
	Withdrawable string `borm:"withdrawable"  db:"withdrawable" json:"withdrawable,omitempty"`    //可提现余额
	Locked       string `borm:"locked"  db:"locked" json:"locked,omitempty"`                      //锁定余额
	PriBalance   string `borm:"pri_balance"  db:"pri_balance" json:"pri_balance,omitempty"`       //隐私钱包余额
	TotalBalance string `borm:"total_balance"  db:"total_balance" json:"total_balance,omitempty"` //总余额
	CreatedAt    int64  `borm:"created_at"  db:"created_at" json:"created_at,omitempty"`          //创建时间
	UpdatedAt    int64  `borm:"updated_at"  db:"updated_at" json:"updated_at,omitempty"`          //创建时间
}

type MemberBalanceSave struct {
	Uid          string `borm:"uid" db:"uid" json:"uid"`
	Balance      string `borm:"balance"  db:"balance" json:"balance,omitempty"`                //余额
	Available    string `borm:"available"  db:"available" json:"available,omitempty"`          //可用余额
	Withdrawable string `borm:"withdrawable"  db:"withdrawable" json:"withdrawable,omitempty"` //可提现余额
	PriBalance   string `borm:"pri_balance"  db:"pri_balance" json:"pri_balance,omitempty"`    //隐私钱包余额
	CreatedAt    int64  `borm:"created_at"  db:"created_at" json:"created_at,omitempty"`       //创建时间
	UpdatedAt    int64  `borm:"updated_at"  db:"updated_at" json:"updated_at,omitempty"`       //创建时间
}

// WithdrawBalance 兼容系统,仅供前台展示的钱包结构体
type WithdrawBalance struct {
	Balance  decimal.Decimal //总钱包余额
	Withdraw decimal.Decimal //可提现余额
	Locked   decimal.Decimal //锁定余额
}

// MemberWallet 会员真实钱包结构体
type MemberWallet struct {
	Balance      decimal.Decimal //合规钱包余额
	PriBalance   decimal.Decimal //隐私钱包余额
	TotalBalance decimal.Decimal //总余额
	Withdraw     decimal.Decimal //可提现余额
}

// MemberBalanceDb 获取会员总余额
func MemberBalanceDb(db *sql.DB, suid string) (decimal.Decimal, error) {

	var (
		balanceStr string
		balance    decimal.Decimal
		uid, _     = strconv.ParseUint(suid, 10, 64)
	)

	if uid == 0 {
		fmt.Println("MemberBalanceDbUidInvalid", uid)
		return balance, fmt.Errorf("uid err:%s", suid)
	}

	t := b.Table(db, "fb_members_balance")
	n, err := t.Fields("total_balance").Where("uid = ?", uid).Limit(1).MasterSelect(&balanceStr)
	if err != nil {
		fmt.Println("MemberBalanceDb.Select.Err", uid, err)
		return balance, err
	}

	if n == 0 {
		//钱包不存在 创建钱包
		err = MemberWalletInit(db, suid)
		return decimal.Zero, err
	}

	return decimal.NewFromString(balanceStr)
}

// MemberBalanceWithdraw 获取会员总余额和可提现余额
func MemberBalanceWithdraw(db *sql.DB, suid string) (WithdrawBalance, error) {

	var (
		balance string
		lc      string
		uid, _  = strconv.ParseUint(suid, 10, 64)
	)

	wb := WithdrawBalance{}
	if uid == 0 {
		fmt.Println("MemberBalanceWithdrawUidInvalid", uid)
		return wb, fmt.Errorf("uid err:%s", suid)
	}

	t := b.Table(db, "fb_members_balance")
	n, err := t.Fields("total_balance").Where(b.Eq("uid", uid)).Limit(1).MasterSelect(&balance)
	if err != nil {
		fmt.Println("MemberBalanceWithdraw.Select.Err", uid, err)
		return wb, err
	}

	if n == 0 {
		//钱包不存在 创建钱包
		err = MemberWalletInit(db, suid)
		return wb, err
	}

	wb.Balance, _ = decimal.NewFromString(balance)
	_, err = b.Table(db, "fb_members_turnover").
		Fields("sum(locked)").Where(b.Eq("uid", uid), b.Eq("state", 1)).Select(&lc)
	if err != nil {
		fmt.Println("MemberBalanceWithdraw.Select.Err", uid, err)
		return wb, err
	}

	locked, _ := decimal.NewFromString(lc)
	wb.Withdraw = wb.Balance.Sub(locked)
	if wb.Withdraw.IsNegative() {
		wb.Withdraw = decimal.Zero
	}
	wb.Locked = locked

	return wb, nil
}

// MemberWalletGet 获取会员真实钱包 allFields=true 包含会员可提现金额
func MemberWalletGet(db *sql.DB, suid string, allFields bool) (MemberWallet, error) {

	var (
		lockAmount string
		wallet     MemberWallet
		mBalance   MemberBalance
	)

	uid, _ := strconv.ParseUint(suid, 10, 64)
	if uid == 0 {
		fmt.Println("MemberWalletGet.UidInvalid", uid)
		return wallet, fmt.Errorf("uid err:%s", suid)
	}

	fields := []string{
		"balance", "pri_balance", "total_balance",
	}

	t := b.Table(db, "fb_members_balance")
	n, err := t.Fields(fields...).Where(b.Eq("uid", uid)).Limit(1).MasterSelect(&mBalance)
	if err != nil {
		return wallet, err
	}

	if n == 0 {
		//钱包不存在 创建钱包
		err = MemberWalletInit(db, suid)
		return wallet, err
	}

	wallet.Balance, _ = decimal.NewFromString(mBalance.Balance)
	wallet.TotalBalance, _ = decimal.NewFromString(mBalance.TotalBalance)
	wallet.PriBalance, _ = decimal.NewFromString(mBalance.PriBalance)

	if allFields {
		_, err = b.Table(db, "fb_members_turnover").Fields("sum(locked)").
			Where(b.Eq("uid", uid), b.Eq("state", 1)).Select(&lockAmount)
		if err != nil {
			fmt.Println("MemberWalletGet.SelectLocked.ERR:", suid)
			return wallet, err
		}

		locked, _ := decimal.NewFromString(lockAmount)
		wallet.Withdraw = wallet.TotalBalance.Sub(locked)
		if wallet.Withdraw.IsNegative() {
			wallet.Withdraw = decimal.Zero
		}
	}

	return wallet, nil
}

func MemberWalletInit(db *sql.DB, uid string) error {

	mb := MemberBalanceSave{
		Uid:          uid,
		Balance:      "0",
		PriBalance:   "0",
		Available:    "0",
		Withdrawable: "0",
		CreatedAt:    time.Now().UnixMilli(),
	}

	if _, err := b.Table(db, "fb_members_balance").Insert(&mb); err != nil {
		if strings.Contains(err.Error(), "Error 1062") {
			return nil
		}
		return err
	}

	return nil
}
