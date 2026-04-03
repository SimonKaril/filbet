package modules

import (
	"database/sql"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
)

// OtpSmsRecordDb otp_sms表
type OtpSmsRecordDb struct {
	ID          string `json:"id" borm:"id"`
	CountryCode string `json:"country_code" borm:"country_code"` // 国家区号
	Phone       string `json:"phone" borm:"phone"`               // 手机号
	Code        string `json:"code" borm:"code"`                 // code
	Reason      string `json:"reason" borm:"reason"`             // reason
	State       int64  `json:"state" borm:"state"`               // 会员状态，0=正常 1=停用
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`
	ExpireAt    int64  `json:"expire_at" borm:"expire_at"`
	ConsumedAt  int64  `json:"consumed_at" borm:"consumed_at"`
	ChannelName string `json:"channel_name" borm:"channel_name"`
}

type SendSmsOtpCmdFd struct {
	CountryCode string `json:"country_code"`
	Phone       string `json:"phone" `
	Reason      string `json:"reason"`
	Content     string `json:"content"`
	HashCode    string `json:"hash_code"`
}

const (
	Sms360          = "1" // 360短信
	SmsHams         = "2" // hams 短信
	SmsHamsV2       = "3" // hams 短信
	Laaffic         = "5" // hams 短信
	expiredDuration = 300 * time.Second
)

type handler func(fctx *fasthttp.RequestCtx) ([]byte, error)

var smsMap map[string]handler

// FbSms
type SmsDb struct {
	Id     string `json:"id" borm:"id"`
	Name   string `json:"name" borm:"name"`
	Config string `json:"config" borm:"config"`
	State  int8   `json:"state" borm:"state"`   // 1:开启 2:关闭
	Sorted int64  `json:"sorted" borm:"sorted"` // 排序
}

func SmsRedis(id string, red *redis.ClusterClient) (SmsDb, error) {

	var data SmsDb

	key := fmt.Sprintf("sms:%s", id)
	temp, err := red.Get(ctx, key).Bytes()
	if err != nil {
		return data, err
	}
	err = cbor.Unmarshal(temp, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func SmsSend(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, id string, args SendSmsOtpCmdFd) (OtpSmsRecordDb, error) {

	var (
		po = OtpSmsRecordDb{
			Phone:       args.Phone,
			CountryCode: args.CountryCode,
			Reason:      args.Reason,
			CreatedAt:   fctx.Time().UnixMilli(),
			UpdatedAt:   fctx.Time().UnixMilli(),
		}
	)

	record, err := SmsRedis(id, red)
	if err != nil {
		return po, fmt.Errorf("sms config [%s] not found in redis: %w", id, err)
	}
	if record.State != 1 {
		return po, fmt.Errorf("sms channel [%s] is disabled", id)
	}
	code := generateCode()
	if len(args.Content) > 0 {
		code = args.Content
	}

	key := fmt.Sprintf("%s_send", id)
	fn, ok := smsMap[key]
	if !ok {
		return po, fmt.Errorf("sms handler for id [%s] not found", id)
	}
	fctx.SetUserValue("code", code)
	fctx.SetUserValue("sms", record)
	fctx.SetUserValue("phone", args.Phone)
	fctx.SetUserValue("country_code", args.CountryCode)
	msg, err1 := fn(fctx)
	if err1 != nil {
		fmt.Println("SmsSend 发送失败 err ", err1, " msg ", string(msg))
		return po, err1
	}
	// 储存短信OTP记录
	po.ExpireAt = fctx.Time().Add(expiredDuration).UnixMilli()
	po.Code = code
	po.ID = helper.GenId()
	po.ChannelName = record.Name
	_, err = b.Table(db, "fb_otp_sms_record").Insert(&po)
	if err != nil {
		fmt.Println("handleSend err:", err, " po ", po)
	}
	return po, err

}

func SmsSendV2(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, id string, args SendSmsOtpCmdFd) (OtpSmsRecordDb, error) {

	var (
		po = OtpSmsRecordDb{
			Phone:       args.Phone,
			CountryCode: args.CountryCode,
			Reason:      args.Reason,
			CreatedAt:   fctx.Time().UnixMilli(),
			UpdatedAt:   fctx.Time().UnixMilli(),
		}
	)

	record, err := SmsRedis(id, red)
	if err != nil {
		return po, fmt.Errorf("sms config [%s] not found in redis: %w", id, err)
	}
	if record.State != 1 {
		return po, fmt.Errorf("sms channel [%s] is disabled", id)
	}
	code := generateCode()
	if len(args.Content) > 0 {
		code = args.Content
	}

	key := fmt.Sprintf("%s_sendV2", id)
	fn, ok := smsMap[key]
	if !ok {
		return po, fmt.Errorf("sms handler for id [%s] not found", id)
	}
	fctx.SetUserValue("code", code)
	fctx.SetUserValue("sms", record)
	fctx.SetUserValue("phone", args.Phone)
	fctx.SetUserValue("country_code", args.CountryCode)
	fctx.SetUserValue("args", args)

	msg, err1 := fn(fctx)
	if err1 != nil {
		fmt.Println("SmsSend 发送失败 err ", err1, " msg ", string(msg))
		return po, err1
	}
	// 储存短信OTP记录
	po.ExpireAt = fctx.Time().Add(expiredDuration).UnixMilli()
	po.Code = code
	po.ID = helper.GenId()
	po.ChannelName = record.Name
	_, err = b.Table(db, "fb_otp_sms_record").Insert(&po)
	if err != nil {
		fmt.Println("handleSend err:", err, " po ", po)
	}
	return po, err

}

func generateCode() string {
	// 創建一個新的隨機數生成器
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// 生成一個 0 到 999999 之間的隨機數
	num := r.Intn(1000000)
	// 將數字格式化為六位數的字符串，不足六位時用零填充
	return fmt.Sprintf("%06d", num)
}

func SmsInit() {

	m360Act := new(m360)
	hamsAct := new(hams)
	hamsV2Act := new(hamsV2)
	laafficAct := new(laaffic)

	smsMap = map[string]handler{
		"1_send":   m360Act.Send,
		"2_send":   hamsAct.Send,
		"3_send":   hamsV2Act.Send,
		"3_sendV2": hamsV2Act.SendV2,
		"1_sendV2": m360Act.SendV2,
		"5_sendV2": laafficAct.SendV2,
	}
}

func OtpHandleGetByID(fctx *fasthttp.RequestCtx, db *sql.DB, id string) (OtpSmsRecordDb, error) {

	var smsRecord OtpSmsRecordDb

	t := b.Table(db, "fb_otp_sms_record")
	idInt, _ := strconv.Atoi(id)
	_, err := t.Where(b.Eq("id", idInt)).Select(&smsRecord)
	if err != nil {
		return smsRecord, err
	}

	if len(smsRecord.ID) <= 0 {
		return smsRecord, fmt.Errorf("invalid code")
	}

	if smsRecord.State == 1 {
		return smsRecord, fmt.Errorf("invalid code")
	}

	now := fctx.Time().Unix()
	if smsRecord.ExpireAt < now {
		return smsRecord, fmt.Errorf("verification code has expired")
	}

	return smsRecord, nil
}
