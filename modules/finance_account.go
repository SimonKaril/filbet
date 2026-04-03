package modules

import (
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

type FinanceAccount struct {
	Id                  string   `json:"id,omitempty" borm:"id"`
	Uid                 string   `json:"uid,omitempty" borm:"uid"`
	Username            string   `json:"username,omitempty" borm:"username"`
	Account             string   `json:"account,omitempty" borm:"account"`
	ChannelName         string   `json:"channel_name,omitempty" borm:"channel_name"`
	Currency            string   `json:"currency,omitempty" borm:"currency"`
	FirstName           string   `json:"first_name,omitempty" borm:"first_name"`
	MiddleName          string   `json:"middle_name,omitempty" borm:"middle_name"`
	LastName            string   `json:"last_name,omitempty" borm:"last_name"`
	Status              int      `json:"status,omitempty" borm:"status"`
	TotalOut            string   `json:"total_out,omitempty" borm:"total_out"`
	CreatedAt           int64    `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt           int64    `json:"updated_at,omitempty" borm:"updated_at"`
	LastUsedAt          int64    `json:"last_used_at,omitempty" borm:"last_used_at"`
	UsedTimes           int      `json:"used_times,omitempty" borm:"used_times"`
	PaymentPlatformId   string   `json:"payment_platform_id,omitempty" borm:"payment_platform_id"`
	BankName            string   `json:"bank_name,omitempty" borm:"bank_name"`
	BankCode            string   `json:"bank_code,omitempty" borm:"bank_code"`
	AmountLimit         []string `json:"amount_limit,omitempty"`
	BankImg             string   `json:"bank_img,omitempty"`
	MinAmount           string   `json:"min_amount"`
	MaxAmount           string   `json:"max_amount"`
	PaymentPlatformCate int      `json:"payment_platform_cate"`
}

func FinanceAccountFindWithCache(db *sql.DB, rdb *redis.ClusterClient,
	uid, platformId string) (FinanceAccount, error) {

	var acc FinanceAccount
	key := fmt.Sprintf("m:acount:%s:%s", uid, platformId)
	payload, _ := rdb.Get(ctx, key).Bytes()
	if len(payload) > 0 {
		err := cbor.Unmarshal(payload, &acc)
		if err != nil {
			fmt.Println("FinanceAccountFindWithCache.Unmarshal.ERR", uid, platformId, err)
		}
		if acc.Uid != "" {
			return acc, nil
		}
	}

	acc, err := MemberFinanceAccountFind(db, uid, platformId)
	if err != nil || acc.Id != "" {
		return acc, err
	}

	payload, _ = cbor.Marshal(acc)
	rdb.Set(ctx, key, payload, 24*time.Hour)

	return acc, nil
}

func MemberFinanceAccountFind(db *sql.DB, uid, platformId string) (FinanceAccount, error) {

	var curAccount FinanceAccount

	conds := []any{
		b.Eq("uid", uid),
		b.Eq("payment_platform_id", platformId),
		b.Eq("status", 1),
	}

	_, err := b.Table(db, "fb_finance_accounts").Where(conds...).Select(&curAccount)
	return curAccount, err
}

func MemberAccountFind(db *sql.DB, uid, accountId string) (FinanceAccount, error) {

	var curAccount FinanceAccount

	uidInt, _ := strconv.ParseInt(uid, 10, 64)
	conds := []any{
		b.Eq("id", accountId),
		b.Eq("uid", uidInt),
		b.Eq("status", 1),
	}

	_, err := b.Table(db, "fb_finance_accounts").Where(conds...).Select(&curAccount)

	return curAccount, err
}

func AccountFindOne(db *sql.DB, accountId string) (FinanceAccount, error) {

	var curAccount FinanceAccount

	t := b.Table(db, "fb_finance_accounts")
	_, err := t.Where(b.Eq("id", accountId), b.Eq("status", 1)).Select(&curAccount)

	return curAccount, err
}

func AccountFindByUidAndChannelName(db *sql.DB, uid, channelName string) (FinanceAccount, error) {

	var curAccount FinanceAccount

	t := b.Table(db, "fb_finance_accounts")
	_, err := t.Where(b.Eq("uid", uid), b.Eq("channel_name", channelName), b.Eq("status", 1)).Select(&curAccount)
	if err != nil {
		return curAccount, err
	}

	if curAccount.Uid == "" {
		return curAccount, fmt.Errorf("no record")
	}

	return curAccount, err
}
