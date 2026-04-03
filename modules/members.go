package modules

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
	"lukechampine.com/frand"
)

const (
	PhilippinesCountryCode = "63"
	// 会员状态
	MemberBasicState = 0 // 基本状态
	MemberRiskState  = 1 // 风控
)

type Member struct {
	Uid              string      `borm:"uid" db:"uid" json:"uid"`
	Username         string      `borm:"username" db:"username" json:"username"`                            //用户名
	Email            string      `borm:"email" db:"email"  json:"email"`                                    //邮箱地址
	EmailCheckState  uint8       `borm:"email_check_state" db:"email_check_state" json:"email_check_state"` // 邮箱是否验证1=已验证,2=未验证
	CountryCode      string      `borm:"country_code" db:"country_code"  json:"country_code"`               //国家区号
	Phone            string      `borm:"phone" db:"phone" json:"phone"`                                     //手机号码
	PhoneCheckState  uint8       `borm:"phone_check_state" db:"phone_check_state" json:"phone_check_state"` // 手机号是否验证1=已验证,2=未验证
	Avatar           string      `borm:"avatar" db:"avatar" json:"avatar"`                                  //头像
	Gender           string      `borm:"gender" db:"gender"  json:"gender"`                                 //性别
	Password         string      `borm:"password" db:"password"  json:"password"`                           //密码
	OauthSecrets     string      `borm:"oauth_secrets" db:"oauth_secrets"  json:"oauth_secrets"`            //授权密码密码
	ReferralCode     string      `borm:"referral_code" db:"referral_code"  json:"referral_code"`            //推荐码
	Tags             string      `borm:"tags" db:"tags" json:"tags"`                                        //标签
	Vip              int64       `borm:"vip" db:"vip"  json:"vip"`                                          //vip等级
	Xp               string      `borm:"xp" db:"xp"  json:"xp"`                                             //xp
	ParentUid        string      `borm:"parent_uid" db:"parent_uid"  json:"parent_uid"`                     //父级代理id
	ParentName       string      `borm:"parent_name" db:"parent_name"  json:"parent_name"`                  //父级代理名
	Tester           int64       `borm:"tester" db:"tester" json:"tester"`                                  //1 正式账号 2 模拟账号 3代理
	DeviceNumber     string      `borm:"device_number" db:"device_number" json:"device_number,"`            //设备号
	State            int         `borm:"state" db:"state" json:"state"`                                     //会员状态，1=正常 2=停用 3=删除
	Note             string      `borm:"note" db:"note" json:"note"`                                        //账号备注
	CreatedAt        int64       `borm:"created_at" db:"created_at" json:"created_at"`                      //创建时间
	CreatedIp        string      `borm:"created_ip" db:"created_ip" json:"created_ip"`                      //创建ip
	RegIp            string      `borm:"reg_ip" db:"reg_ip" json:"reg_ip"`                                  //注册IP
	RegDevice        int64       `borm:"reg_device" db:"reg_device" json:"reg_device"`                      //注册设备
	RegDeviceNo      string      `borm:"reg_device_no" db:"reg_device_no" json:"reg_device_no"`             //注册设备号
	LastLoginIp      string      `borm:"last_login_ip" db:"last_login_ip" json:"last_login_ip"`             //最后登录ip
	LastLoginAt      int64       `borm:"last_login_at" db:"last_login_at" json:"last_login_at"`             //最后登录时间
	LastLoginDevice  int64       `borm:"last_login_device" db:"last_login_device" json:"last_login_device"` //最后登录设备                                                    //会员积分
	NickName         string      `borm:"nick_name" db:"nick_name" json:"nick_name"`                         // 昵称
	UpdatedAt        int64       `json:"updated_at" db:"updated_at" borm:"updated_at"`                      // 最后更新时间
	ThirdParty       string      `json:"third_party" db:"third_party" borm:"third_party"`                   // 第3方登陆标识
	RealUsername     string      `json:"real_username" db:"real_username" borm:"real_username"`             // 真实姓名
	Birthday         string      `json:"birthday" db:"birthday" borm:"birthday"`                            // 生日
	WithdrawTotal    string      `json:"withdraw_total" db:"withdraw_total" borm:"withdraw_total"`          // 提现总额
	WithdrawCount    int64       `json:"withdraw_count" db:"withdraw_count" borm:"withdraw_count"`          // 提现次数
	DepositTotal     string      `json:"deposit_total" db:"deposit_total" borm:"deposit_total"`             // 存款总额
	DepositCount     int64       `json:"deposit_count" db:"deposit_count" borm:"deposit_count"`             // 存款次数
	FirstDeposit     int64       `json:"first_deposit" db:"first_deposit" borm:"first_deposit"`             // 是否首冲
	SecondDeposit    int64       `json:"second_deposit" db:"second_deposit" borm:"second_deposit"`          // 是否2冲
	ThirdDeposit     int64       `json:"third_deposit" db:"third_deposit" borm:"third_deposit"`             // 是否3冲
	Source           string      `json:"source" db:"source" borm:"source"`                                  // 会员来源
	Balance          string      `json:"balance"  db:"balance" borm:"balance"`                              // balance
	KycStatus        int64       `json:"kyc_status" db:"kyc_status" borm:"kyc_status"`                      // kyc_status
	Sid              int64       `json:"sid" db:"sid" borm:"sid"`                                           // 店铺id
	Domain           string      `json:"domain"  db:"domain" borm:"domain"`                                 // 域名
	AdId             string      `json:"ad_id" db:"ad_id" borm:"ad_id"`                                     // 广告ID
	AdcId            string      `json:"adc_id" db:"adc_id" borm:"adc_id"`                                  // 广告三方客户ID
	TokensBalance    string      `json:"tokens_balance" db:"tokens_balance" borm:"tokens_balance"`          // 代币余额
	ReferrerId       string      `json:"referrer_id" db:"referrer_id" borm:"referrer_id"`                   // 推荐人ID
	ChannelId        string      `json:"channel_id" db:"channel_id" borm:"channel_id"`                      // 渠道ID
	ParentInviteCode string      `json:"invite_code,omitempty"`                                             // 上级邀请码
	ChannelPromoId   string      `json:"channel_promo_id" db:"channel_promo_id" borm:"channel_promo_id"`    // 新渠道ID
	MemberExtra      MemberExtra `json:"member_extra,omitempty"`
	MemberState      MemberState `json:"member_state,omitempty"`
	SiteId           int64       `json:"site_id" borm:"site_id" db:"site_id"`
	BlockState       int64       `json:"block_state" db:"block_state" borm:"block_state"`    // kyc_status
	BannedState      int64       `json:"banned_state" db:"banned_state" borm:"banned_state"` // kyc_status
	Nationality      string      `json:"nationality" db:"nationality" borm:"nationality"`
	KycRealName      string      `json:"kyc_real_name" db:"kyc_real_name" borm:"kyc_real_name"`
	RiskLevel        int         `borm:"risk_level" db:"risk_level" json:"risk_level"` // 风控等级
	RiskTag          string      `borm:"risk_tag" db:"risk_tag" json:"risk_tag"`       // 风控标签
}

type Online_t struct {
	IP        string `json:"ip"`         // 登录ID
	UID       string `json:"uid"`        // 用户ID
	Device    int    `json:"device"`     // 设备类型
	Store     string `json:"store"`      // 门店
	Username  string `json:"username"`   // 会员名称
	Expire    int64  `json:"expire"`     // 过期时间
	LoginTime int64  `json:"login_time"` // 登录时间
}

type MemberState struct {
	ProhibitLogin    bool `json:"prohibit_login"`    // true禁止登录
	ProhibitDeposit  bool `json:"prohibit_deposit"`  // true禁止充值
	ProhibitWithdraw bool `json:"prohibit_withdraw"` // true禁止提现
	ProhibitGame     bool `json:"prohibit_game"`     // true禁止进入游戏
	ProhibitBonus    bool `json:"prohibit_bonus"`    // true禁止发放/领取礼金
	Test             bool `json:"test"`              // true非测试账户
	IsComplianceOpen bool `json:"compliance_open"`   // 合规开关
	WhiteList        bool `json:"whitelist"`         // true域名在白名单内
}

var ctx = context.Background()

func MemberFlushOne(db *sql.DB, red *redis.ClusterClient, uid string) error {

	var m Member
	uidInt, err1 := strconv.ParseInt(uid, 10, 64)
	if err1 != nil {
		return err1
	}
	t := b.Table(db, GetTableName(TableMembers))
	n, err := t.Where(b.Eq("uid", uidInt)).Select(&m)
	if err != nil {
		//fmt.Println(err.Error())
		return err
	}
	if n == 0 {
		return errors.New("user not exist")
	}
	//查询扩展信息
	_, err = b.Table(db, "fb_members_extra").Where(b.Eq("uid", uidInt)).Select(&m.MemberExtra)
	if err != nil {
		fmt.Println("MemberFlushOneExtraFindERR", uid, err)
		return err
	}

	key := RedisKeyMap["会员缓存"]["prefix"] + m.Uid
	payload, _ := cbor.Marshal(m)
	pipe := red.Pipeline()

	// 保存信息
	pipe.HSet(ctx, "mh:phone", m.Phone, m.Uid)
	pipe.HSet(ctx, "mh:email", m.Email, m.Uid)
	pipe.HSet(ctx, "mh:username", m.Username, m.Uid)

	//防止出现big keys
	pipe.BFAdd(ctx, "ms:username", m.Username)
	pipe.BFAdd(ctx, "ms:email", m.Email)
	pipe.BFAdd(ctx, "ms:phone", m.Phone)

	pipe.HSet(ctx, "mk:phone:"+GetSlot(m.Phone), m.Phone, m.Uid)
	pipe.HSet(ctx, "mk:email"+GetSlot(m.Email), m.Email, m.Uid)
	pipe.HSet(ctx, "mk:username"+GetSlot(m.Username), m.Username, m.Uid)

	pipe.Set(ctx, key, payload, 0)
	pipe.Exec(ctx)
	return nil
}

func MemberExists(red *redis.ClusterClient, flag, value string) bool {

	return red.HExists(ctx, "m:"+flag, value).Val()
}

func MemberInsert(db *sql.DB, red *redis.ClusterClient, fctx *fasthttp.RequestCtx,
	m Member, mtCfg ManticoreCfg, isRootUser bool) (Member, error) {
	var (
		err           error
		inviteReg     bool
		parent        Member
		data          []AgencyDomain
		t             = b.Table(db, GetTableName(TableMembers))
		ip            = FetchRealIpFromRequest(fctx)
		deviceID      = string(fctx.Request.Header.Peek("X-Device-Id"))
		clientVersion = string(fctx.Request.Header.Peek("X-Device-Version"))
		deviceFlag    = string(fctx.Request.Header.Peek("d"))
		uid           string
		adId          = string(fctx.Request.Header.Peek("ad-id"))      // 广告ID
		adcId         = string(fctx.Request.Header.Peek("adc-id"))     // 广告三方客户ID
		gadId         = string(fctx.Request.Header.Peek("gad-id"))     // 广告ID(全站埋点)
		gadcId        = string(fctx.Request.Header.Peek("gadc-id"))    // 广告三方客户ID(全站埋点)
		reId          = string(fctx.Request.Header.Peek("re-id"))      // 推荐人ID
		chId          = string(fctx.Request.Header.Peek("ch-id"))      // 渠道ID
		maRId         = string(fctx.Request.Header.Peek("ma-rid"))     // MA的registration_id
		fbp           = string(fctx.Request.Header.Peek("fbp"))        // facebook的fbp参数
		fbc           = string(fctx.Request.Header.Peek("fbc"))        // facebook的fbc参数
		ch2Id         = string(fctx.Request.Header.Peek("ch2id"))      // 新渠道ID
		ch2cid        = string(fctx.Request.Header.Peek("ch2cid"))     // 推广渠道广告客户ID
		ttclid        = string(fctx.Request.Header.Peek("ttclid"))     // tk 跟踪id
		ttp           = string(fctx.Request.Header.Peek("ttp"))        // tk cookie ID
		utm           = string(fctx.Request.Header.Peek("utm"))        //
		gclid         = string(fctx.Request.Header.Peek("gclid"))      // Google
		gbraid        = string(fctx.Request.Header.Peek("gbraid"))     // Google
		wbraid        = string(fctx.Request.Header.Peek("wbraid"))     // Google
		userAgent     = string(fctx.Request.Header.Peek("user-agent")) // Google
		//origin        = string(fctx.Request.Header.Peek("origin"))     // 域名
		domainNew = string(fctx.Request.Header.Peek("domain"))    // 域名
		visitorId = string(fctx.Request.Header.Peek("visitorid")) // 域名
	)

	ts := fctx.Time().UnixMilli()

	if adId == "" {
		adId = "0"
	}
	m.AdId = adId
	m.AdcId = adcId

	if gadId == "" {
		gadId = "0"
	}

	if reId == "" {
		reId = "0"
	}
	m.ReferrerId = reId

	if chId == "" {
		chId = "0"
	}
	m.ChannelId = chId

	if ch2Id == "" {
		ch2Id = "0"
	}
	m.ChannelPromoId = ch2Id

	m.CreatedAt = ts
	m.UpdatedAt = ts
	m.Tester = 1
	m.RegIp = ip
	m.CreatedIp = ip
	m.WithdrawTotal = "0"
	m.DepositTotal = "0"
	m.LastLoginAt = ts
	m.DeviceNumber = clientVersion
	m.RegDeviceNo = deviceID
	m.Xp = "0"
	m.Balance = "0"
	m.TokensBalance = "0"

	if len(m.AdId) <= 0 {
		m.AdId = "0"
	}
	//m.Domain = DomainGetByReq(fctx)
	m.RegDevice, _ = strconv.ParseInt(deviceFlag, 10, 64)
	m.LastLoginDevice = m.RegDevice
	if len(m.Source) <= 0 {
		m.Source = "default"
	}
	if len(m.Phone) > 0 {
		_, err := t.Fields("uid").Where(b.Eq("phone", m.Phone), b.Eq("country_code", m.CountryCode)).Limit(1).Select(&uid)
		if err != nil {
			fmt.Println("handleCreateUser phone err ", err)
			return m, fmt.Errorf("phone error ")
		}
		if len(uid) > 0 {
			return m, fmt.Errorf("phone number  %s already exists", m.Phone)
		}
		m.PhoneCheckState = 1
	}
	if len(m.Email) > 0 {
		_, err := t.Fields("uid").Where(b.Eq("email", m.Email)).Limit(1).Select(&uid)
		if err != nil {
			fmt.Println("handleCreateUser email err ", err)
			return m, fmt.Errorf("email error ")
		}
		if len(uid) > 0 {
			return m, fmt.Errorf("email %s already exists", m.Email)
		}
		m.EmailCheckState = 1
	}
	if len(m.Username) > 0 {
		_, err := t.Fields("uid").Where(b.Eq("username", m.Username)).Limit(1).Select(&uid)
		if err != nil {
			fmt.Println("handleCreateUser username err ", err)
			return m, fmt.Errorf(" select username err")
		}
		if len(uid) > 0 {
			return m, fmt.Errorf("username %s already exists", m.Username)
		}
	} else {
		var username string
		m.Username = "filbet_" + helper.RandomKey(6)
		_, _ = t.Fields("uid").Where(b.Eq("username", m.Username)).Limit(1).Select(&username)
		// TODO 随机出来查询一次是否存在
		if len(username) > 0 {
			m.Username = "filbet_" + helper.RandomKey(6)
		}
	}

	if len(m.Avatar) <= 0 {
		num := frand.New().Intn(9)
		if num <= 0 || num > 8 {
			num = 8
		}
		m.Avatar = fmt.Sprintf("/avatars/%d.webp", num)
	}

	m.Uid = helper.GenId()
	if !CkSwitchWithTimeCfg(red, "agency_sys_switch") {
		//代理总开关关闭，禁止代理注册下级
		fmt.Println("HIT_AGENCY_SYS_SWITCH_CLOSED", m.Uid)
		m.ParentInviteCode = ""
	}

	if !isRootUser {
		if m.ParentInviteCode != "" {
			parent = MemberByInviteCodeWithCache(fctx, db, red, m.ParentInviteCode)
			if parent.Uid == "" {
				return m, errors.New("Invalid invitation code")
			}
			m.ParentUid = parent.Uid
			m.ParentName = parent.Username
			m.ReferrerId = parent.Uid
			inviteReg = true
		}
	}

	// 匹配域名
	if domainNew != "" {
		domainNew = strings.TrimPrefix(domainNew, "https://")
		domainNew = strings.TrimPrefix(domainNew, "http://")
		domain := ""
		subDomain := ""
		origins := strings.Split(domainNew, ".")
		if len(origins) > 2 {
			subDomain = origins[0]
			domain = origins[1] + "." + origins[2]
		} else {
			domain = domainNew
		}
		domains := []string{domain, subDomain}
		fmt.Println("fb_agency_domain -- ", domains, origins)
		_, err = b.Table(db, "fb_agency_domain").Debug().Where(b.In("domain", domains), b.Eq("state", 1)).Select(&data)
		if err != nil {
			fmt.Println("代理域名 -- err", err)
		}
		if len(data) > 0 {
			for _, v := range data {
				if v.Domain == domain {
					m.ParentUid = v.Uid
					m.ParentName = v.Username
					m.ReferrerId = v.Uid
					inviteReg = true
					break
				}
				if v.Domain == subDomain {
					m.ParentUid = v.Uid
					m.ParentName = v.Username
					m.ReferrerId = v.Uid
					inviteReg = true
				}
			}
		}
	}

	if m.ParentUid == "" {
		m.ParentUid = "1"
	}

	if m.Password != "" {
		pwd, err := helper.BcryptEncrypt(m.Password)
		if err != nil {
			return m, err
		}
		m.Password = pwd
	}

	//inviteCode := MemberGenInviteCode(m.Uid, red)
	err = b.Transaction(db, func(tx *sql.Tx) error {

		t := b.Table(tx, GetTableName(TableMembers))
		_, err1 := t.Insert(&m)
		if err1 != nil {
			return err1
		}

		tmb := b.Table(tx, "fb_members_balance")
		mb := MemberBalanceSave{
			Uid:          m.Uid,
			Balance:      "0",
			PriBalance:   "0",
			Available:    "0",
			Withdrawable: "0",
			CreatedAt:    ts,
		}
		//同步创建会员钱包
		_, err2 := tmb.Insert(&mb)
		if err2 != nil {
			return err2
		}

		err3 := MemberTreeInsert(tx, m.Uid, m.ParentUid)
		if err3 != nil {
			return err3
		}

		//写入member扩展表信息
		tme := b.Table(tx, "fb_members_extra")
		mbExtra := MemberExtra{
			Uid:                 m.Uid,
			DisabledAt:          0,
			DepositMultipleType: 0,
			DepositMultiple:     "0",
		}
		_, err4 := tme.Insert(&mbExtra)
		if err4 != nil {
			return err4
		}

		//写入kyc信息
		_, err5 := InsertKyc(tx, m)
		if err5 != nil {
			return err5
		}

		//记录会员邀请码
		//err5 := MemberInviteCodeInsertByTx(tx, m, inviteCode, fctx.Time())
		//if err5 != nil {
		//	return err5
		//}

		mbp := b.Table(tx, "fb_members_buried_point")
		mbBp := MembersBuriedPoint{
			Uid:       m.Uid,
			AdcId:     adcId,
			AdId:      adId,
			GAdId:     gadId,
			GAdcId:    gadcId,
			MaRId:     maRId,
			Fbp:       fbp,
			Fbc:       fbc,
			Ch2Id:     ch2Id,
			Ch2cId:    ch2cid,
			Ttclid:    ttclid,
			Ttp:       ttp,
			Utm:       utm,
			Gclid:     gclid,
			Gbraid:    gbraid,
			Wbraid:    wbraid,
			UserAgent: userAgent,
			Ip:        ip,
			VisitorId: visitorId,
		}
		_, err6 := mbp.Insert(&mbBp)
		if err6 != nil {
			return err6
		}

		return nil
	})

	if err != nil {
		fmt.Println("MemberInsert err ", err)
		return m, fmt.Errorf(" Insert member err ")
	}

	if inviteReg && mtCfg.Db != nil {
		err = SendMessageToMember(mtCfg.Db, MessagePayload{
			Title:        "New  Member Notification",
			Content:      "User " + m.Username + " is now your member.",
			MessageType:  3,
			IsPopup:      1,
			RecUid:       m.ParentUid,
			RecUsername:  m.ParentName,
			RecUserPhone: parent.Phone,
			CreatedAt:    fctx.Time().UnixMilli(),
			Prefix:       mtCfg.Prefix,
			MantiMaster:  mtCfg.MasterName,
		})
		if err != nil {
			fmt.Println("SendMessageERR", m.Uid, m.ParentUid, err)
		}
	}

	err = MemberFlushOne(db, red, m.Uid)
	if err != nil {
		fmt.Println("MemberInsertGenCacheERR", m.Uid, err)
	}

	//将邀请码存储到redis
	//SaveInviteCodeToCache(red, inviteCode, m.Uid)

	return m, nil
}

func UpdateMember(db *sql.DB, red *redis.ClusterClient, fctx *fasthttp.RequestCtx, userId string, record b.V) error {
	fmt.Printf("UpdateMember, userId: %v, record: %v\n", userId, record)
	uidInt, err1 := strconv.ParseInt(userId, 10, 64)
	if err1 != nil {
		return err1
	}
	t := b.Table(db, GetTableName(TableMembers))
	_, err := t.Where(b.Eq("uid", uidInt)).Update(record)
	if err != nil {
		return err
	}
	MemberFlushOne(db, red, userId)
	return nil
}

func MemberToken(fctx *fasthttp.RequestCtx, red *redis.ClusterClient) (Member, error) {

	var mb Member

	value := fctx.UserValue("token")

	uid := string(value.([]byte))
	key := "m:" + uid

	payload, err := red.Get(ctx, key).Bytes()
	if err != nil {
		return mb, errors.New("token")
	}

	err = cbor.Unmarshal(payload, &mb)
	if err != nil {
		fmt.Println("Unmarshal err =", err)
		return mb, errors.New("token")
	}

	return mb, nil
}

func MemberFindOne(db *sql.DB, uid string) (Member, error) {

	uidInt, err1 := strconv.ParseInt(uid, 10, 64)
	if err1 != nil {
		return Member{}, err1
	}

	var mb Member
	t := b.Table(db, GetTableName(TableMembers))
	n, err := t.Where(b.Eq("uid", uidInt)).Limit(1).Select(&mb)
	if err != nil {
		fmt.Println(err.Error())
		return mb, err
	}

	if n == 0 {
		return mb, errors.New("user not exist")
	}

	return mb, nil
}

func MemberFindByPhone(db *sql.DB, phone string) (Member, error) {

	var m Member

	conds := []interface{}{
		b.Eq("phone", phone),
		b.Eq("country_code", PhilippinesCountryCode),
	}
	_, err := b.Table(db, GetTableName(TableMembers)).Where(conds...).Select(&m)

	return m, err
}

func MemberGetByPhoneWithCache(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, phone string) (Member, error) {

	uid := red.HGet(ctx, "mh:phone", phone).Val()
	if uid != "" {
		return MemberFlushOneExt(db, red, uid)
	}

	mem, err := MemberFindByPhone(db, phone)
	if err != nil {
		return mem, err
	}

	if mem.Uid == "" {
		return mem, nil
	}

	_ = MemberFlushOne(db, red, mem.Uid)

	return mem, nil
}

func MemberByCache(fctx *fasthttp.RequestCtx, red *redis.ClusterClient, uid string) (Member, error) {

	var mb Member

	key := RedisKeyMap["会员缓存"]["prefix"] + uid
	payload, err := red.Get(ctx, key).Bytes()
	if err != nil {
		return mb, errors.New("cache is empty")
	}

	if len(payload) <= 0 {
		fmt.Println("MemberByCache cache is empty key =", key)
		return mb, errors.New("cache is empty")
	}

	err = cbor.Unmarshal(payload, &mb)
	if err != nil {
		fmt.Println("MemberByCache cbor.Unmarshal err =", err)
		return mb, errors.New("cbor.Unmarshal err ")
	}

	return mb, nil
}

func MemberFindWithCache(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, uid string) Member {

	mb, _ := MemberByCache(fctx, red, uid)
	if mb.Uid != "" {
		return mb
	}

	mb, _ = MemberFlushOneExt(db, red, uid)

	return mb
}

func MemberFlushOneExt(db *sql.DB, red *redis.ClusterClient, uid string) (Member, error) {

	var m Member

	uidInt, err1 := strconv.ParseInt(uid, 10, 64)
	if err1 != nil {
		return Member{}, err1
	}

	t := b.Table(db, GetTableName(TableMembers))
	n, err := t.Where(b.Eq("uid", uidInt)).Select(&m)
	if err != nil {
		return m, err
	}
	if n == 0 {
		return m, errors.New("user not exist")
	}

	//查询扩展信息
	_, err = b.Table(db, "fb_members_extra").Where(b.Eq("uid", uidInt)).Select(&m.MemberExtra)
	if err != nil {
		fmt.Println("MemberFlushOneExtFlushExtraERR", uidInt, err)
	}

	key := RedisKeyMap["会员缓存"]["prefix"] + m.Uid
	payload, _ := cbor.Marshal(m)
	pipe := red.Pipeline()

	// 保存信息
	pipe.HSet(ctx, "mh:phone", m.Phone, m.Uid)
	pipe.HSet(ctx, "mh:email", m.Email, m.Uid)
	pipe.HSet(ctx, "mh:username", m.Username, m.Uid)

	//防止出现big keys
	pipe.BFAdd(ctx, "ms:username", m.Username)
	pipe.BFAdd(ctx, "ms:email", m.Email)
	pipe.BFAdd(ctx, "ms:phone", m.Phone)

	pipe.HSet(ctx, "mk:phone:"+GetSlot(m.Phone), m.Phone, m.Uid)
	pipe.HSet(ctx, "mk:email"+GetSlot(m.Email), m.Email, m.Uid)
	pipe.HSet(ctx, "mk:username"+GetSlot(m.Username), m.Username, m.Uid)

	pipe.Set(ctx, key, payload, 0).Err()
	pipe.Exec(ctx)
	return m, nil
}

func OnlineCreateDoc(rdb *redis.ClusterClient, doc Online_t) error {

	payload, err := helper.JsonMarshal(doc)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("onlines:%s", doc.UID)
	pipe := rdb.Pipeline()
	pipe.JSONSet(ctx, key, "$", payload)
	pipe.Expire(ctx, key, time.Minute*30)
	_, err = pipe.Exec(ctx)
	return err
}

// CheckMemberOnline 检查会员是否在线
func CheckMemberOnline(rdb *redis.ClusterClient, uid string) bool {
	val := rdb.Exists(ctx, "onlines:"+uid).Val()
	return val == 1
}

// https://alibaba-international.atlassian.net/wiki/spaces/bZaHTt6TIllW/pages/188940440/10-24+KYC+12-8
func FetchMemberState(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, m Member) (res MemberState, err error) {

	var (
		curTime      = time.Now()
		isCompliance = ComplSwitchIsOpened(red)
	)
	if len(m.Uid) <= 0 {
		err = fmt.Errorf("member is empty")
		fmt.Println("MemberStateFetch err member is empty ")
		return
	}

	kycDetail, _ := KycDetail(nil, db, red, m.Uid)
	if len(kycDetail.Uid) > 0 {
		m.KycStatus = int64(kycDetail.KycStatus)
	}

	res.IsComplianceOpen = isCompliance
	res.Test = m.Tester == 2
	createdAt := time.UnixMilli(m.CreatedAt)
	// 冻结状态
	if m.KycStatus != 5 && (curTime.Sub(createdAt) > time.Hour*72) {
		res.ProhibitDeposit = true
		res.ProhibitWithdraw = true
		res.ProhibitGame = true
		res.ProhibitBonus = true
	}

	// 0-Pending，2-Under Review，3-Resubmit Required，5-Approved
	switch m.KycStatus {
	// pending,
	case 0, 1, 3:
		res.ProhibitDeposit = true
		res.ProhibitWithdraw = true
		res.ProhibitGame = true
		res.ProhibitBonus = true
	case 2: // 审核中
		res.ProhibitWithdraw = true
		if isCompliance {
			res.ProhibitDeposit = true
			res.ProhibitGame = true
			res.ProhibitBonus = true
		}
	}

	if fctx != nil {
		host := DomainGetByReq(fctx)
		for _, v := range cfg.WhitelistDomains {
			if strings.Contains(host, v) {
				res.WhiteList = true
				break
			}
		}

		if res.WhiteList {
			res.ProhibitDeposit = false
			res.ProhibitGame = false
			res.ProhibitBonus = false
		}
	}

	if m.State == 1 {
		res.ProhibitWithdraw = true
		res.ProhibitGame = true
		res.ProhibitBonus = true
	}

	if m.BlockState == 1 || m.BannedState == 1 {
		res.ProhibitLogin = true
		res.ProhibitDeposit = true
		res.ProhibitWithdraw = true
		res.ProhibitGame = true
		res.ProhibitBonus = true
	}

	return
}

func ComplSwitchIsOpened(red *redis.ClusterClient) bool {

	power, _ := GetSysConfigByKey(red, "front_switch")
	if power != "1" {
		return false
	}

	openTime, _ := GetSysConfigByKey(red, "expected_deadline")
	if openTime == "" {
		return true
	}

	rangeStr := strings.Split(openTime, ",")
	if len(rangeStr) != 2 {
		return true
	}
	start, err := strconv.ParseInt(rangeStr[0], 10, 64)
	if err != nil {
		fmt.Println("ComplSwitchOpenTimeParseERR1", rangeStr, err)
		return true
	}
	end, err := strconv.ParseInt(rangeStr[1], 10, 64)
	if err != nil {
		fmt.Println("ComplSwitchOpenTimeParseERR2", rangeStr, err)
		return true
	}

	now := time.Now().UnixMilli()
	if now >= start && now <= end {
		return true
	}

	return false
}
