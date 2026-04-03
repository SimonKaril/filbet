package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
)

type SiteWallet struct {
	Uid          string `borm:"uid" db:"uid" json:"uid"`
	SiteId       int    `borm:"site_id" db:"site_id" json:"site_id"`                              //品牌id 0 filbet 1 filplay
	Balance      string `borm:"balance"  db:"balance" json:"balance,omitempty"`                   //余额
	Available    string `borm:"available"  db:"available" json:"available,omitempty"`             //可用余额
	Withdrawable string `borm:"withdrawable"  db:"withdrawable" json:"withdrawable,omitempty"`    //可提现余额
	PriBalance   string `borm:"pri_balance"  db:"pri_balance" json:"pri_balance,omitempty"`       //隐私钱包余额
	TotalBalance string `borm:"total_balance"  db:"total_balance" json:"total_balance,omitempty"` //总余额
	CreatedAt    int64  `borm:"created_at"  db:"created_at" json:"created_at,omitempty"`          //创建时间
	UpdatedAt    int64  `borm:"updated_at"  db:"updated_at" json:"updated_at,omitempty"`          //创建时间
}

type SiteBalance struct {
	Uid          string          `json:"uid"`
	SiteId       string          `json:"site_id"`       //品牌id 0 filbet 1 filplay
	Balance      decimal.Decimal `json:"balance"`       //余额
	Available    decimal.Decimal `json:"available"`     //可用余额
	Withdrawable decimal.Decimal `json:"withdrawable"`  //可提现余额
	PriBalance   decimal.Decimal `json:"pri_balance"`   //隐私钱包余额
	TotalBalance decimal.Decimal `json:"total_balance"` //总余额
}

// GetMemberWalletInDoris 仅支持查询doris siteId 传空字符串查询所有
func GetMemberWalletInDoris(db *sql.DB, uid, siteId string) (SiteBalance, error) {

	var (
		sws SiteWallet
		rsp SiteBalance
	)

	conds := []any{
		b.Eq("uid", uid),
	}

	if siteId != "" {
		conds = append(conds, b.Eq("site_id", siteId))
	}

	fields := []string{
		"uid",
		"SUM(balance) AS balance",
		"SUM(pri_balance) AS pri_balance",
		"SUM(total_balance) AS total_balance",
	}

	_, err := b.Table(db, "fb_members_balance").Fields(fields...).Where(conds...).Select(&sws)
	if err != nil {
		return rsp, err
	}

	if sws.Uid == "" {
		return rsp, nil
	}

	rsp.Uid = uid
	rsp.SiteId = siteId
	rsp.Balance, _ = decimal.NewFromString(sws.Balance)
	rsp.PriBalance, _ = decimal.NewFromString(sws.PriBalance)
	rsp.TotalBalance, _ = decimal.NewFromString(sws.TotalBalance)

	return rsp, nil
}

// GetMemberSiteWalletInDoris 仅支持查询doris siteId 传空字符串查询所有
func GetMemberSiteWalletInDoris(db *sql.DB, uid string) (map[int]SiteBalance, error) {

	var (
		sws []SiteWallet
		rsp map[int]SiteBalance
	)

	conds := []any{
		b.Eq("uid", uid),
	}

	fields := []string{
		"uid",
		"balance",
		"pri_balance",
		"total_balance",
		"site_id",
	}

	_, err := b.Table(db, "fb_members_balance").Fields(fields...).
		Where(conds...).Select(&sws)
	if err != nil {
		return rsp, err
	}

	if len(sws) == 0 {
		return rsp, nil
	}

	rsp = make(map[int]SiteBalance, len(sws))
	for _, sw := range sws {
		mb := SiteBalance{
			Uid:    uid,
			SiteId: fmt.Sprintf("%d", sw.SiteId),
		}
		mb.Balance, _ = decimal.NewFromString(sw.Balance)
		mb.PriBalance, _ = decimal.NewFromString(sw.PriBalance)
		mb.TotalBalance, _ = decimal.NewFromString(sw.TotalBalance)
		rsp[sw.SiteId] = mb
	}

	return rsp, nil
}

// GetMemberSiteWalletMap 仅支持查询doris siteId 传空字符串查询所有
func GetMemberSiteWalletMap(db *sql.DB, siteId string, uid ...string) (map[string]SiteBalance, error) {

	var (
		sws []SiteWallet
		rsp map[string]SiteBalance
	)

	conds := []any{
		b.In("uid", uid),
	}

	if siteId != "" {
		conds = append(conds, b.Eq("site_id", siteId))
	}

	fields := []string{
		"uid",
		"SUM(balance) AS balance",
		"SUM(pri_balance) AS pri_balance",
		"SUM(total_balance) AS total_balance",
	}

	_, err := b.Table(db, "fb_members_balance").Fields(fields...).Where(conds...).GroupBy("uid").Select(&sws)
	if err != nil {
		return rsp, err
	}

	if len(sws) == 0 {
		return rsp, nil
	}

	rsp = make(map[string]SiteBalance, len(sws))
	for _, sw := range sws {
		curBalance, _ := decimal.NewFromString(sw.Balance)
		curPriBalance, _ := decimal.NewFromString(sw.PriBalance)
		curTotalBalance, _ := decimal.NewFromString(sw.TotalBalance)
		rsp[sw.Uid] = SiteBalance{
			Uid:          sw.Uid,
			SiteId:       siteId,
			Balance:      curBalance,
			PriBalance:   curPriBalance,
			TotalBalance: curTotalBalance,
		}
	}

	return rsp, nil
}
