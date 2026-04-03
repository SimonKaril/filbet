package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"html"
)

// Message 站内信记录（对应 Manticore 表 messages）
type Message struct {
	Id               string `borm:"id"`                // 主键ID
	Title            string `borm:"title"`             // 标题
	BodyText         string `borm:"body_text"`         // 正文内容
	TargetUsers      string `borm:"target_users"`      // 目标VIP等级
	ImageUrl         string `borm:"image_url"`         // 图片URL
	TotalSendCount   int64  `borm:"total_send_count"`  // 总发送人数
	ReadCount        int64  `borm:"read_count"`        // 已阅读人数
	SendStatus       int64  `borm:"send_status"`       // 发送状态：0待发送 1已发送 2已取消
	Status           int64  `borm:"status"`            // 状态：0正常，1撤回
	TriggerPerson    string `borm:"trigger_person"`    // 触发人
	TriggerTime      int64  `borm:"trigger_time"`      // 触发时间
	EndTime          int64  `borm:"end_time"`          // 结束时间
	Maintainer       string `borm:"maintainer"`        // 维护人
	MessageType      string `borm:"message_type"`      // 消息类型：1全部用户 2VIP用户 3指定用户
	IsPopup          int64  `borm:"is_popup"`          // 是否启用弹窗：0=不弹窗，1=弹窗
	RecipientUid     string `borm:"recipient_uid"`     // 收件人UID（可为空，0表示无收件人） // TODO: 可以删除
	RecipientAccount string `borm:"recipient_account"` // 收件人账号 // TODO: 可以删除
	IsBatch          int64  `borm:"is_batch"`          // 是否为批量发送0批量发送，1单条发送
	CreatedAt        int64  `borm:"created_at"`        // 创建时间
	UpdatedAt        int64  `borm:"updated_at"`        // 更新时间
	TextId           string `borm:"text_id"`           // Text类型ID
}

// MessageReads 站内信记录（对应 Manticore 表 messages MessageId对应Message ID）
type MessageReads struct {
	Id         string `borm:"id"`          // 主键ID
	MessageId  string `borm:"message_id"`  // 消息ID
	Uid        string `borm:"uid"`         // 用户id
	Username   string `borm:"username"`    // 用户名
	Phone      string `borm:"phone"`       // 手机号
	ReadStatus int64  `borm:"read_status"` // 消息查看状态，0未读，1已读
	ReadTime   int64  `borm:"read_time"`   // 阅读时间
	CreatedAt  int64  `borm:"created_at"`  // 创建时间
}

type MessageNotifyPayload struct {
	Uid     string `json:"uid"`
	Title   string `json:"title"`   // 标题
	Content string `json:"content"` // 正文内容
}

type MessagePayload struct {
	Title        string // 标题
	Content      string // 正文内容
	MessageType  int64
	IsPopup      int64  // 是否启用弹窗：0=不弹窗，1=弹窗
	RecUid       string // 收件人UID（可为空，0表示无收件人）
	RecUsername  string // 收件人账号
	RecUserPhone string // 收件人手机号
	CreatedAt    int64  //创建时间
	Prefix       string
	MantiMaster  string
	//Qmt         *mqtt.Client
}

// SendMessageToMember 给指定会员发站内信
func SendMessageToMember(db *sql.DB, payload MessagePayload) error {

	id := helper.GenId()
	bodyText := html.EscapeString(payload.Content)
	msg := Message{
		Id:               id,
		Title:            payload.Title,
		BodyText:         bodyText,
		TotalSendCount:   1,
		ReadCount:        0, // 初始化为0
		SendStatus:       1, // 新客户端站内信专用
		Status:           0, // 0:正常
		TriggerPerson:    "0",
		EndTime:          0,
		Maintainer:       "0",
		IsBatch:          0,
		MessageType:      fmt.Sprintf("%d", payload.MessageType),
		IsPopup:          payload.IsPopup,
		RecipientUid:     payload.RecUid,
		RecipientAccount: payload.RecUsername,
		CreatedAt:        payload.CreatedAt,
		TriggerTime:      payload.CreatedAt,
		UpdatedAt:        0,
		TextId:           id,
	}

	tabName := fmt.Sprintf("%s:rt_%s_messages", payload.MantiMaster, payload.Prefix)
	_, err := b.Table(db, tabName).Debug().InsertAndGetID(&msg)
	if err != nil {
		fmt.Printf("SendMessageToMemberInsertMsgERR %+v %v \n", msg, err)
		return err
	}

	if payload.RecUid != "" {
		reads := MessageReads{
			MessageId:  id,
			Uid:        payload.RecUid,
			Username:   payload.RecUsername,
			Phone:      payload.RecUserPhone,
			ReadStatus: 0,
			ReadTime:   0,
			CreatedAt:  payload.CreatedAt,
		}
		readsTable := fmt.Sprintf("%s:rt_%s_message_reads", payload.MantiMaster, payload.Prefix)
		_, err = b.Table(db, readsTable).Debug().InsertSQL(&reads)
		if err != nil {
			fmt.Printf("SendMessageToMemberInsertReadERR %+v %v \n", reads, err)
			return err
		}
	}

	return nil
}
