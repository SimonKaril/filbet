package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"github.com/spaolacci/murmur3"
	"github.com/valyala/fasthttp"
	"time"
)

type MemberInviteCode struct {
	Uid        string `json:"uid" borm:"uid"`
	Username   string `json:"username" borm:"username"`       //用户名
	Phone      string `json:"phone" borm:"phone"`             //手机号码
	ParentUid  string `json:"parent_uid" borm:"parent_uid"`   //父级代理id
	ParentName string `json:"parent_name" borm:"parent_name"` //父级代理名
	InviteCode string `json:"invite_code" borm:"invite_code"` // 邀请码
	Status     int    `json:"status" borm:"status"`           //状态 1 启用 2 禁用
	ExpiredAt  int64  `json:"expired_at" borm:"expired_at"`   //过期时间
	CreatedAt  int64  `json:"created_at" borm:"created_at"`   //创建时间
}

func MemberRecInviteCodeGetWithCache(db *sql.DB, rdb *redis.ClusterClient,
	uid string) (string, error) {

	var err error

	key := "mlast:invite_code:" + uid
	code := rdb.Get(ctx, key).Val()
	if code == "" {
		code, err = memberRecInviteCodeFind(db, uid)
		if err != nil {
			return code, err
		}
		if code != "" {
			rdb.Set(ctx, key, code, 24*time.Hour)
		}
	}

	return code, nil
}

// MemberInviteCodeInsertByTx 邀请码写入
func MemberInviteCodeInsertByTx(tx *sql.Tx, mem Member, inviteCode string, tm time.Time) error {

	data := MemberInviteCode{
		Uid:        mem.Uid,
		Username:   mem.Username,
		Phone:      mem.Phone,
		ParentUid:  mem.ParentUid,
		ParentName: mem.ParentName,
		InviteCode: inviteCode,
		Status:     1,
		ExpiredAt:  0,
		CreatedAt:  tm.UnixMilli(),
	}

	t := b.Table(tx, "fb_members_invite_code")
	_, err := t.Insert(&data)

	return err
}

// MemberByInviteCodeWithCache 根据邀请码获取会员信息
func MemberByInviteCodeWithCache(fctx *fasthttp.RequestCtx, db *sql.DB,
	red *redis.ClusterClient, code string) Member {

	var mem Member
	uid := red.Get(ctx, "m:invite_code:"+code).Val()
	if uid != "" {
		mem = MemberFindWithCache(fctx, db, red, uid)
		return mem
	} else {
		data, err := memberInviteCodeFind(db, code)
		if err != nil {
			fmt.Println("ParentGetByInviteCodeWithCacheSelectCodeERR", code, err)
			return mem
		}
		uid = data.Uid
		if uid != "" {
			mem = MemberFindWithCache(fctx, db, red, uid)
			SaveInviteCodeToCache(red, code, uid)
			return mem
		}
	}

	return mem
}

func SaveInviteCodeToCache(rdb *redis.ClusterClient, code, uid string) {

	codeKey := "m:invite_code:" + code
	memLastKey := "mlast:invite_code:" + uid
	rdb.Set(ctx, codeKey, uid, 24*time.Hour)
	rdb.Set(ctx, memLastKey, code, 24*time.Hour)
}

func MemberGenInviteCode(uid string, red *redis.ClusterClient) string {

	if uid == "" {
		return ""
	}

	for i := 0; i < 1000; i++ {
		r := Hash6Fixed(uid, i)
		if r == "" {
			continue
		}
		ok := red.BFExists(ctx, "invite_code", r).Val()
		if !ok {
			red.BFAdd(ctx, "invite_code", r)
			return r
		}
	}

	return ""
}

func Hash6Fixed(val string, seed int) string {

	fmt.Println("Hash6Fixed", val, seed)
	h32 := murmur3.New32WithSeed(uint32(seed))
	h32.Write([]byte(val))
	value := h32.Sum32()
	ret := fmt.Sprintf("%x", value)

	if len(ret) < 6 {
		return ""
	}

	return ret[:6]
}

func memberInviteCodeFind(db *sql.DB, code string) (MemberInviteCode, error) {

	var data MemberInviteCode
	conds := []any{
		b.Eq("invite_code", code),
		b.Eq("status", 1),
	}

	t := b.Table(db, "fb_members_invite_code").Debug()
	_, err := t.Where(conds...).Limit(1).Select(&data)

	return data, err
}

func memberRecInviteCodeFind(db *sql.DB, uid string) (string, error) {

	var code string
	conds := []any{
		b.Eq("uid", uid),
		b.Eq("status", 1),
	}

	_, err := b.Table(db, "fb_members_invite_code").Debug().
		Fields("invite_code").Where(conds...).OrderBy("created_at desc").
		Limit(1).Select(&code)

	return code, err
}
