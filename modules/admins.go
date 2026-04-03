package modules

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
	"time"
)

// AdminsDb 后台账户表
type AdminsDb struct {
	ID            string `json:"id" borm:"id"`
	Email         string `json:"email" borm:"email"`                     // 邮箱
	Avatar        string `json:"avatar" borm:"avatar"`                   // 头像
	Nickname      string `json:"nickname" borm:"nickname"`               // 昵称
	LoginPassword string `json:"login_password" borm:"login_password"`   // 密码
	LastLoginIp   string `json:"last_login_ip" borm:"last_login_ip"`     // ip
	LastLoginTime int64  `json:"last_login_time" borm:"last_login_time"` // 登录时间
	Roles         string `json:"roles" borm:"roles"`                     // roles
	Status        int64  `json:"status" borm:"status"`                   // status
	CreatedAt     int64  `json:"created_at" borm:"created_at"`           // 创建时间
	UpdatedAt     int64  `json:"updated_at" borm:"updated_at"`           // 更新时间
	GoogleSecret  string `json:"google_secret" borm:"google_secret"`     // google验证密钥
	BindTime      int64  `json:"bind_time" borm:"bind_time"`             // google绑定成功时间
	PwdEditTime   int64  `json:"pwd_edit_time" borm:"pwd_edit_time"`     // 密码修改时间
	Username      string `json:"username" borm:"username"`               // username
	OperatorName  string `json:"operator_name" borm:"operator_name"`     // operator_name
	CreateName    string `json:"create_name" borm:"create_name"`         // create_name
	GroupId       string `json:"group_id" borm:"group_id"`
	Cmpl          int64  `json:"cmpl" borm:"cmpl"` // cmpl 1 合规后台 2管理后台 3游戏集成后台 4 代理管理后台
	Stores        string `json:"stores" borm:"stores"`
	Sid           int64  `json:"sid" borm:"sid"`
}

func AdminToken(fctx *fasthttp.RequestCtx) (AdminsDb, error) {

	var admin AdminsDb
	bb, ok := fctx.UserValue("token").([]byte)
	if !ok {
		return admin, errors.New("token")
	}

	err := cbor.Unmarshal(bb, &admin)
	return admin, err
	//var admin AdminsDb
	//bb, ok := fctx.UserValue("token").([]byte)
	//if !ok {
	//	return admin, errors.New("token")
	//}
	//
	//t := b.Table(db, "fb_admins")
	//n, err := t.Where(b.Eq("id", string(bb))).Select(&admin)
	//if err != nil {
	//	//fmt.Println(err.Error())
	//	return admin, err
	//}
	//if n == 0 {
	//	return admin, errors.New("token")
	//}
	//
	//return admin, err
}

// GoogleVerify 谷歌验证
func GoogleVerify(fctx *fasthttp.RequestCtx, code int) (AdminsDb, bool, error) {

	sess, err := AdminToken(fctx)
	if err != nil {
		return sess, false, err
	}

	if len(sess.GoogleSecret) <= 0 {
		return sess, false, fmt.Errorf("google secret empty")
	}

	secretCode := helper.TOTP(sess.GoogleSecret, 30)
	if secretCode != code {
		return sess, false, fmt.Errorf("invalid verification code ")
	}

	return sess, true, nil
}

// GoogleVerifyV2 谷歌验证
func GoogleVerifyV2(fctx *fasthttp.RequestCtx, admin AdminsDb, code int) (bool, error) {
	if len(admin.GoogleSecret) <= 0 {
		return false, fmt.Errorf("google secret empty")
	}
	secretCode := helper.TOTP(admin.GoogleSecret, 30)
	if secretCode != code {
		return false, fmt.Errorf("invalid verification code ")
	}
	return true, nil
}

/*
operatorResult [成功｜失败]
manticore meta.Manticore
tblName fmt.Sprintf("%s:rt_%s_admin_operator_log", meta.MantiMaster, meta.Prefix)
operator [登陆｜kyc|账变|上分|下分|投注|充值|提现]
operatorResult [成功|失败]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
*/
func InsertAdminLog(fctx *fasthttp.RequestCtx, manticore *sql.DB, tblName string, m AdminsDb, operator string, operatorResult string, note string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}

	log := AdminOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.ID,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   "",
		Phone:         "",
		OperatorType:  operator,
		Result:        operatorResult,
		Body:          note,
		ClientId:      string(fctx.Request.Header.Peek("client-id")),
		ClientVersion: string(fctx.Request.Header.Peek("client-version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().UnixMicro(),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Cmpl:          m.Cmpl,
	}

	_, err := b.Table(manticore, tblName).InsertSQL(&log)
	if err != nil {
		fmt.Printf("Insertlog %s err : %s\n", tblName, err.Error())
		return
	}
}

/*
operatorResult [成功｜失败]
manticore meta.Manticore
tblName fmt.Sprintf("%s:rt_%s_admin_operator_log", meta.MantiMaster, meta.Prefix)
operator [登陆｜kyc|账变|上分|下分|投注|充值|提现]
operatorResult [成功|失败]
note 错误信息
startTime 接受请求的开始时间统计当前耗时
meta.MantiMaster, meta.Prefix
*/
func InsertAdminLogs(fctx *fasthttp.RequestCtx, manticore *sql.DB, mantiMaster, prefix string, m AdminsDb, operator string, operatorResult string, note string, startTime time.Time) {

	username := m.Username
	if len(username) <= 0 {
		username = m.Email
	}
	tblName := fmt.Sprintf("%s:rt_%s_admin_operator_log", mantiMaster, prefix)
	log := AdminOperatorLogDb{
		Id:            helper.GenId(),
		UserName:      m.Username,
		Uid:           m.ID,
		Ip:            FetchRealIpFromRequest(fctx),
		CountryCode:   "",
		Phone:         "",
		OperatorType:  operator,
		Result:        operatorResult,
		Body:          note,
		ClientId:      string(fctx.Request.Header.Peek("client-id")),
		ClientVersion: string(fctx.Request.Header.Peek("client-version")),
		RegDeviceNo:   string(fctx.Request.Header.Peek("X-Device-Id")),
		State:         1,
		CreatedAt:     fctx.Time().UnixMicro(),
		TimeConsuming: time.Since(startTime).Milliseconds(),
		Cmpl:          m.Cmpl,
	}

	_, err := b.Table(manticore, tblName).InsertSQL(&log)
	if err != nil {
		fmt.Printf("Insertlog %s err : %s\n", tblName, err.Error())
		return
	}
}
