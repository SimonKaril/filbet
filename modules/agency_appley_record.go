package modules

import (
	"database/sql"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"time"
)

type AgencyApplyRecord struct {
	ID         string `borm:"id" json:"id,omitempty"`
	Uid        string `borm:"uid" json:"uid,omitempty"`
	Username   string `borm:"username" json:"username,omitempty"`        //用户名
	Phone      string `borm:"phone" json:"phone,omitempty"`              //手机号
	ParentUid  string `borm:"parent_uid"  json:"parent_uid,omitempty"`   //父级代理id
	ParentName string `borm:"parent_name"  json:"parent_name,omitempty"` //父级代理名
	State      int    `borm:"state"  json:"state,omitempty"`             //状态 1待审核 2 审核通过 3审核拒绝
	CreatedAt  int64  `borm:"created_at" json:"created_at,omitempty"`    //创建时间
	UpdatedAt  int64  `borm:"updated_at" json:"updated_at,omitempty"`    // 最后更新时间
	AuditUid   string `borm:"audit_uid" json:"audit_uid,omitempty"`      // 审核人ID
	AuditName  string `borm:"audit_name" json:"audit_name,omitempty"`    // 审核人
	Desc       string `borm:"desc" json:"desc,omitempty"`                // 描述
	Faq        string `borm:"faq" json:"faq,omitempty"`                  // 问答
	FbUsername string `borm:"fb_username" json:"fb_username,omitempty"`  // 问答
	Email      string `borm:"email" json:"email,omitempty"`              // 问答
}

// AgencySetting 代理设置表
type AgencySetting struct {
	Uid                       string                    `borm:"uid" json:"uid,omitempty"`
	Username                  string                    `borm:"username" json:"username,omitempty"`                               //用户名
	ParentUid                 string                    `borm:"parent_uid"  json:"parent_uid,omitempty"`                          //父级代理id
	ParentName                string                    `borm:"parent_name"  json:"parent_name,omitempty"`                        //父级代理名
	SettleType                int                       `json:"settle_type" borm:"settle_type"`                                   //结算周期 1 按周 2 按月
	AccType                   int                       `json:"acc_type" borm:"acc_type"`                                         //累计类型 1 净盈利累计 2 净盈利不累计
	SettleSetAt               int64                     `json:"settle_set_at" borm:"settle_set_at"`                               //结算信息设置时间
	SettleTypeChangeAt        int64                     `json:"settle_type_change_at" borm:"settle_type_change_at"`               //结算类型修改时间
	AccTypeChangeAt           int64                     `json:"acc_type_change_at" borm:"acc_type_change_at"`                     //累计类型修改时间
	SettleChangeEffectiveDate int                       `json:"settle_change_effective_date" borm:"settle_change_effective_date"` //结算修改生效日期
	SettleChangeDetail        string                    `json:"settle_change_detail" borm:"settle_change_detail"`                 //结算信息修改明细
	Tags                      string                    `json:"tags" borm:"tags"`                                                 //标签
	SettleChangeDetailObj     AgencySettingChangeDetail `json:"settle_change_detail_obj"`
	Email                     string                    `json:"email" borm:"email"`             // 邮箱
	FbUsername                string                    `json:"fb_username" borm:"fb_username"` // FB 用户名
	Faq                       string                    `json:"faq" borm:"faq"`                 //问答
}

type AgencySettingChangeDetail struct {
	LastSettleType int `json:"last_settle_type"`
	LastAccType    int `json:"last_acc_type"`
	SetSettleType  int `json:"set_settle_type"`
	SetAccType     int `json:"set_acc_type"`
	SetType        int `json:"set_type"`       // 设置类型 1 修改settle_type 2 修改acc_type 3 都修改
	EffectiveDate  int `json:"effective_date"` // 生效日期
}

func AgencySettingFindWithCache(red *redis.ClusterClient, db *sql.DB, uid string) (AgencySetting, error) {

	setting := agencySettingFindByCache(red, uid)
	if setting.Uid != "" {
		return setting, nil
	}

	setting, err := AgencySettingFind(db, uid, true)
	if err != nil {
		return setting, err
	}

	if setting.Uid == "" {
		return setting, nil
	}

	//构建缓存
	key := AgencySettingCacheKeyGet(uid)
	payload, _ := cbor.Marshal(setting)
	red.Set(ctx, key, payload, 24*time.Hour)

	return setting, nil
}

func AgencySettingCacheKeyGet(uid string) string {
	return "agency:setting:" + uid
}

func agencySettingFindByCache(red *redis.ClusterClient, uid string) AgencySetting {

	var setting AgencySetting

	key := AgencySettingCacheKeyGet(uid)
	payload, _ := red.Get(ctx, key).Bytes()
	if len(payload) <= 0 {
		return setting
	}

	_ = cbor.Unmarshal(payload, &setting)
	return setting
}

func AgencySettingFind(db *sql.DB, uid string, parseDetail bool) (AgencySetting, error) {

	var setting AgencySetting

	_, err := b.Table(db, "fb_agency_setting").Where(b.Eq("uid", uid)).Limit(1).Select(&setting)
	if err != nil || setting.Uid == "" {
		return setting, err
	}

	if parseDetail {
		helper.JsonUnmarshal([]byte(setting.SettleChangeDetail), &setting.SettleChangeDetailObj)
	}

	return setting, err
}

// 获取审核结果
func AgencyGetReviewResult(rdb *redis.ClusterClient, db *sql.DB, uid string) AgencyApplyRecord {
	var recode AgencyApplyRecord
	key := "agency:record:" + uid
	payload, _ := rdb.Get(ctx, key).Bytes()
	if len(payload) <= 0 {
		recode, _ := AgencyRecordSet(rdb, db, uid)
		return recode
	}

	_ = cbor.Unmarshal(payload, &recode)
	return recode
}

// 更新缓存
func AgencyRecordSet(rdb *redis.ClusterClient, db *sql.DB, uid string) (AgencyApplyRecord, error) {

	record, err := agencyRecordFind(db, uid)
	if err != nil {
		return record, err
	}

	//构建缓存
	key := "agency:record:" + uid
	payload, _ := cbor.Marshal(record)
	rdb.Set(ctx, key, payload, 24*time.Hour)

	return record, nil
}

func agencyRecordFind(db *sql.DB, uid string) (AgencyApplyRecord, error) {
	var record AgencyApplyRecord
	_, err := b.Table(db, "fb_agency_apply_record").Where(b.Eq("uid", uid)).OrderBy("created_at desc").Limit(1).Select(&record)
	return record, err
}
