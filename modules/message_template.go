package modules

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"strings"
	"time"
)

type MessageTemplate struct {
	Id          string `json:"id" borm:"id"`
	Ty          string `json:"ty" borm:"ty"`               // 类型
	Scene       string `json:"scene" borm:"scene"`         // 消息用途场景
	Title       string `json:"title" borm:"title"`         // 标题
	Content     string `json:"content" borm:"content"`     // 文本
	ImageUrl    string `json:"image_url" borm:"image_url"` // 图片URL
	IsPopup     int64  `json:"is_popup" borm:"is_popup"`   // 是否启用弹窗：0=不弹窗，1=弹窗
	Status      int64  `json:"status" borm:"status"`       // 模板启用状态：0=停用 1=启用
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName string `json:"updated_name" borm:"updated_name"`
}

type MessageTemplateTy = string

type TriggerMessageEventInfo struct {
	MsgTmpType MessageTemplateTy `json:"msg_tmp_type"`
	UserIds    []string          `json:"user_ids"`
	Params     []string          `json:"params"`
}

type MessageTemplateCache struct {
	Status bool                       `json:"status"`
	Data   map[string]MessageTemplate `json:"data"`
}

const MessageTemplTopic = "message_tmpl_topic"

const (
	TyRegisterSuccess             MessageTemplateTy = "register_success"              // 开户成功（注册成功） V
	TyFirstDepositSuccess         MessageTemplateTy = "first_deposit_success"         // 首存 V
	TyDailyFirstLogin             MessageTemplateTy = "daily_first_login"             // 每天首次登录 V
	TyBonusCreditReceived         MessageTemplateTy = "bonus_credit_received"         // 彩金奖励到账 V
	TyVipLevelUpgrade             MessageTemplateTy = "vip_level_upgrade"             // vip升级 V
	TyWithdrawalSuccess           MessageTemplateTy = "withdrawal_success"            // 提现成功V
	TyInactiveAccountReminder     MessageTemplateTy = "inactive_account_reminder"     // 长时间未登录 V
	TySuspiciousLoginAlert        MessageTemplateTy = "suspicious_login_alert"        // 异常登录安全提醒 V
	TyWithdrawalPasswordReset     MessageTemplateTy = "withdrawal_password_reset"     // 重置钱包密码提醒
	TyBirthdayBonus               MessageTemplateTy = "birthday_bonus"                // 生日礼金 V
	TyFriendInvitationSuccess     MessageTemplateTy = "friend_invitation_success"     // 邀请好友
	TyAffiliateCommissionCredited MessageTemplateTy = "affiliate_commission_credited" // 代理佣金到账
	TyLuckyWheelEvent             MessageTemplateTy = "lucky_wheel_event"             // 大转盘活动
	TyRedPacketRainEvent          MessageTemplateTy = "red_packet_rain_event"         // 红包雨
	TyDailyAccumulatedDeposit     MessageTemplateTy = "daily_accumulated_deposit"     // 每日累计存款
	TyFilcoinsRedemption          MessageTemplateTy = "filcoins_redemption"           // 积分兑换 V
	TyDownloadAppGetP50           MessageTemplateTy = "download_app_get_p50"          // 下载app送50p
	TyChristmasEventComing        MessageTemplateTy = "christmas_event_coming"        // 圣诞节活动
	TySlotsRankingBonus           MessageTemplateTy = "slots_ranking_bonus"           // 老虎机排行前100 V
	TyDepositPlus5Percent         MessageTemplateTy = "deposit_plus_5_percent"        // 存送5%
	TyMysteryBoxBonus             MessageTemplateTy = "mystery_box_bonus"             // 盲盒 V
	TyKycStatusApproved           MessageTemplateTy = "kyc_status_approved"           // kyc状态通过 V
	TyKycStatusRejected           MessageTemplateTy = "kyc_status_rejected"           // kyc状态拒绝 V
	TyKycStatusFrozen             MessageTemplateTy = "kyc_status_frozen"             // kyc状态冻结 V
)

type TargetUser struct {
	Uid      string `json:"uid"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
}

func TriggerMessage(mantiMaster, prefix string, manticore *sql.DB, redis *redis.ClusterClient, ty MessageTemplateTy, userIds []string, params []string) error {

	var (
		targetUsers []TargetUser
	)

	if len(userIds) <= 0 {
		return nil
	}

	fmt.Println("redis, prefix, ty", redis, prefix, ty)
	temp, err := GetMessageTemplate(redis, prefix, ty)
	if err != nil {
		fmt.Printf("triggerMessage, ty:%v, err:%v\n", ty, err)
		return err
	}

	if temp.Status == 0 { // 停用
		fmt.Printf("triggerMessage, ty:%v deactivate\n", ty)
		return nil
	}

	for _, userId := range userIds {
		cache, err := MemberByCache(nil, redis, userId)
		if err != nil {
			fmt.Printf("triggerMessage, err:%v\n", err)
			continue
		}

		targetUsers = append(targetUsers, TargetUser{
			Uid:      cache.Uid,
			Username: cache.Username,
			Phone:    cache.Phone,
		})
	}

	messageType := int64(3)
	isBatch := int64(0)
	if len(targetUsers) > 1 {
		isBatch = 1
	}

	now := time.Now().UnixMilli()
	triggerTime := now
	endTime := now + 86400*30*1000

	var recipientUid string
	var recipientAccount string
	var totalSendCount int64

	if isBatch == 1 {
		recipientUid = ""
		recipientAccount = ""
		totalSendCount = 0
		if len(targetUsers) > 0 {
			totalSendCount = int64(len(targetUsers))
		}
	} else {
		if len(targetUsers) > 0 {
			recipientUid = targetUsers[0].Uid
			recipientAccount = targetUsers[0].Username
			totalSendCount = int64(len(targetUsers))
		}
	}

	id := helper.GenId()
	param1 := ""
	param2 := ""
	if len(params) > 0 {
		param1 = params[0]
		if len(params) > 1 {
			param2 = params[1]
		}
	}

	bodyText := temp.Content
	switch ty {
	case TyRegisterSuccess:
		bodyText = strings.ReplaceAll(bodyText, "{{会员账号}}", param1)
	case TyFirstDepositSuccess:
		bodyText = strings.ReplaceAll(bodyText, "{{首存金额}}", param1)
	case TyDailyFirstLogin:
		bodyText = strings.ReplaceAll(bodyText, "{{会员FirstName}}", param1)
	case TyBonusCreditReceived:
		bodyText = strings.ReplaceAll(bodyText, "{{彩金金额}}", param1)
	case TyVipLevelUpgrade:
		bodyText = strings.ReplaceAll(bodyText, "{{VIP等级}}", param1)
	case TyWithdrawalSuccess:
		bodyText = strings.ReplaceAll(bodyText, "{{提款金额}}", param1)
	case TyInactiveAccountReminder:
		bodyText = strings.ReplaceAll(bodyText, "{{会员FirstName}}", param1)
	case TyBirthdayBonus:
		bodyText = strings.ReplaceAll(bodyText, "{{生日礼金}}", param1)
	case TyAffiliateCommissionCredited:
		bodyText = strings.ReplaceAll(bodyText, "{{佣金金额}}", param1)
	case TyLuckyWheelEvent:
		bodyText = strings.ReplaceAll(bodyText, "{{旋转到账次数}}", param1)
	case TySlotsRankingBonus:
		bodyText = strings.ReplaceAll(bodyText, "{{会员账号}}", param1)
	case TyKycStatusApproved:
		bodyText = strings.ReplaceAll(bodyText, "{{会员账号}}", param1)
	case TyKycStatusRejected:
		bodyText = strings.ReplaceAll(bodyText, "{{会员账号}}", param1)
		bodyText = strings.ReplaceAll(bodyText, "{{拒绝原因}}", param2)
	case TyKycStatusFrozen:
		bodyText = strings.ReplaceAll(bodyText, "{{会员账号}}", param1)
	}

	msg := &Message{
		Id:               id,
		Title:            temp.Title,
		BodyText:         bodyText,
		TargetUsers:      "",
		ImageUrl:         temp.ImageUrl,
		TotalSendCount:   totalSendCount,
		ReadCount:        0,
		SendStatus:       1,
		Status:           0,
		TriggerPerson:    "system",
		TriggerTime:      triggerTime,
		EndTime:          endTime,
		Maintainer:       "system",
		MessageType:      fmt.Sprintf("%d", messageType),
		IsPopup:          temp.IsPopup,
		RecipientUid:     recipientUid,
		RecipientAccount: recipientAccount,
		IsBatch:          isBatch,
		CreatedAt:        now,
		UpdatedAt:        now,
		TextId:           id,
	}
	tableName2 := fmt.Sprintf("%s:rt_%s_messages", mantiMaster, prefix)
	ids, err := b.Table(manticore, tableName2).InsertAndGetID(msg)
	fmt.Printf("triggerMessage: InsertSQL result error=%v\n", err, ids, msg, bodyText)
	if err != nil {
		fmt.Printf("triggerMessage, insert, err:%v\n", err)
		return fmt.Errorf("插入站内信记录失败: %v", err)
	}

	if len(targetUsers) > 0 {
		err = InsertMessageUsers(id, targetUsers, mantiMaster, prefix, manticore)
		if err != nil {
			fmt.Printf("triggerMessage: Failed to insert user association data err=%v\n", err)
		}

		if temp.IsPopup == 1 {
			for _, user := range targetUsers {
				key := fmt.Sprintf("%s:messages:version:user:%v", prefix, user.Uid)
				_ = redis.Incr(context.Background(), key)
			}
		}
	}

	return nil
}

func InsertMessageUsers(messageId string, targetUsers []TargetUser, mantiMaster, prefix string, manticore *sql.DB) error {
	if len(targetUsers) == 0 {
		return nil
	}

	for _, tu := range targetUsers {
		if tu.Uid == "" {
			continue
		}

		userMessage := &MessageReads{
			MessageId:  messageId,              // 站内信ID
			Uid:        tu.Uid,                 // 用户ID
			Username:   tu.Username,            // 用户名
			Phone:      tu.Phone,               // 手机
			ReadStatus: 0,                      // 未读状态
			ReadTime:   0,                      // 阅读时间
			CreatedAt:  time.Now().UnixMilli(), // 创建时间
		}
		readsTable := fmt.Sprintf("%s:rt_%s_message_reads", mantiMaster, prefix)
		_, insertErr := b.Table(manticore, readsTable).Debug().InsertSQL(userMessage)
		if insertErr != nil {
			fmt.Printf("InsertMessageUsersToManticore: Failed to insert user association data userId=%v err=%v\n", tu.Uid, insertErr)
			continue
		}
	}

	fmt.Printf("InsertMessageUsersToManticore: Successfully inserted %d user association data to Manticore\n", len(targetUsers))
	return nil
}

func GetMessageTemplate(redis *redis.ClusterClient, prefix string, ty MessageTemplateTy) (*MessageTemplate, error) {
	key := fmt.Sprintf("%s:message:template:config", prefix)
	fmt.Println(key)
	result, err := redis.Get(context.Background(), key).Result()
	if err != nil {
		return nil, fmt.Errorf("Failed to obtain message template")
	}

	cache := MessageTemplateCache{}
	err = cbor.Unmarshal([]byte(result), &cache)
	if err != nil {
		return nil, err
	}

	if !cache.Status {
		return nil, fmt.Errorf("Message template is currently unavailable")
	}

	data, ok := cache.Data[ty]
	if !ok {
		return nil, fmt.Errorf("Message template is currently unavailable")
	}

	return &data, nil
}

func SendKafkaMessage(data TriggerMessageEventInfo, prefix string, brokers []string) {

	info, _ := helper.JsonMarshal(data)
	ProduceMessage(prefix, TriggerMessageQueue, info, SetKafkaBrokers(brokers))
}
