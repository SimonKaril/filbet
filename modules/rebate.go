package modules

import (
	"database/sql"
	b "github.com/levi380/contrib/borm"
)

type Rebate struct {
	ID              string `borm:"id" json:"id,omitempty"`
	RebateSettingId string `borm:"rebate_setting_id" json:"rebate_setting_id,omitempty"`
	BillNoHash      uint64 `json:"bill_no_hash" borm:"bill_no_hash,omitempty" db:"bill_no_hash"` //注单号hash
	Uid             string `borm:"uid" json:"uid,omitempty"`
	Username        string `borm:"username" json:"username,omitempty"`        //用户名
	ParentUid       string `borm:"parent_uid"  json:"parent_uid,omitempty"`   //父级代理id
	ParentName      string `borm:"parent_name"  json:"parent_name,omitempty"` //父级代理名
	Amount          string `borm:"amount"  json:"amount,omitempty"`           //金额
	Ratio           string `borm:"ratio"  json:"ratio,omitempty"`             //比例
	State           int    `borm:"state"  json:"state,omitempty"`             //状态 1 待领取 2已领取
	CreatedAt       int64  `json:"created_at,omitempty" borm:"created_at"`    // 创建时间
	UpdatedAt       int64  `json:"updated_at,omitempty" borm:"updated_at"`    // 修改时间
}

type RebateSetting struct {
	ID          string `borm:"id" json:"id,omitempty"`
	Name        string `borm:"name" json:"name,omitempty"`
	GameClass   int    `borm:"game_class" json:"game_class,omitempty"`
	Ratio       string `borm:"ratio"  json:"ratio,omitempty"`
	State       int    `borm:"state"  json:"state,omitempty"`
	CreatedAt   int64  `json:"created_at,omitempty" borm:"created_at"` // 创建时间
	CreateName  string `json:"create_name,omitempty" borm:"create_name"`
	CreatedUid  string `json:"created_uid,omitempty" borm:"created_uid"`
	UpdatedAt   int64  `json:"updated_at,omitempty" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid,omitempty" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name,omitempty" borm:"updated_name"` // 修改人
}

func RebateSettingFind(db *sql.DB, gt int) (RebateSetting, error) {

	var data RebateSetting

	conds := []any{
		b.Eq("game_class", gt),
		b.Eq("state", 1),
	}

	_, err := b.Table(db, "fb_rebate_setting").Where(conds...).Limit(1).Select(&data)

	return data, err
}
