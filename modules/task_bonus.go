package modules

import (
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	"strconv"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// FbTaskBonus 任务领取记录表
type TaskBonus struct {
	ID         string `json:"id" borm:"id"`
	Uid        string `json:"uid" borm:"uid"`                 // 用户ID
	Username   string `json:"username" borm:"username"`       // 用户名
	Phone      string `json:"phone" borm:"phone"`             // phone
	ParentUid  string `json:"parent_uid" borm:"parent_uid"`   // 上级UID
	ParentName string `json:"parent_name" borm:"parent_name"` // 上级用户名
	Pid        string `json:"pid" borm:"pid"`                 // 任务ID
	Name       string `json:"name" borm:"name"`
	Ty         int64  `json:"ty" borm:"ty"`                 // 活动类型
	Bonus      string `json:"bonus" borm:"bonus"`           // 活动奖金金额
	State      int64  `json:"state" borm:"state"`           // 状态 1:已领取 2待领取
	CreatedAt  int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt  int64  `json:"updated_at" borm:"updated_at"` // 更新时间
	ReviewName string `json:"review_name" borm:"review_name"`
	ReviewAt   int64  `json:"review_at" borm:"review_at"`
	ReviewUid  string `json:"review_uid" borm:"review_uid"` // 审核人uid
	Remark     string `json:"remark" borm:"remark"`         // 备注
	Day        int64  `json:"day" borm:"day"`               // day
	ReceiveAt  int64  `json:"receive_at" borm:"receive_at"` // 领取时间
	UniqueId   string `json:"unique_id" borm:"unique_id"`   // unique_id
	VipLevel   string `json:"vip_level" borm:"vip_level"`   // vip_level
	Progress   string `json:"progress" borm:"progress"`     // vip_level
	Image      string `json:"image"`                        // image
	Flag       int64  `json:"flag"`                         // flag
}

type ClaimTaskBonusFd struct {
	Ty  int64  `json:"ty"`
	Pid string `json:"pid"`
}

// TaskNewbieBonusCall 根据用户行为生成奖励记录
func TaskNewbieBonusCall(db *sql.DB, red *redis.ClusterClient, sess Member, param ClaimTaskBonusFd) (err error) {

	if len(sess.Uid) <= 0 {
		fmt.Println("TaskNewbieBonusCall len(sess.Uid) <=0 ty ", param.Ty)
		return nil
	}

	lockPrefix := fmt.Sprintf("task:lock:%s:%d", sess.Uid, param.Ty)
	err = Lock(red, lockPrefix)
	if err != nil {
		fmt.Println("TaskNewbieBonusCall ", err, " 锁失败 ty ", param.Ty, " uid ", sess.Uid, " username ", sess.Username)
		return err
	}
	defer LockRelease(red, lockPrefix)
	var (
		bonusDetail TaskBonus
		task        TaskList
		conf        TaskNewbieBonusConfig
		locFixed    = time.FixedZone("GMT", 8*3600)
		curTime     = time.Now()
		bonusKey    = fmt.Sprintf("vip:task:bonus:%s:%d", sess.Uid, param.Ty)
		times       = time.Date(2025, 1, 1, 0, 0, 0, 0, locFixed).In(time.UTC)
	)
	// 新手默认条件
	if sess.CreatedAt <= 0 {
		m, err := MemberByCache(nil, red, sess.Uid)
		if err != nil || len(m.Uid) <= 0 {
			m, err = MemberFlushOneExt(db, red, sess.Uid)
			if err != nil {
				fmt.Println("TaskNewbieBonusCall get member err ", err, " uid ", sess.Uid, " username ", sess.Username)
				return nil
			}
		}
		if len(m.Uid) > 0 {
			sess = m
		}
	}
	createdAt := time.UnixMilli(sess.CreatedAt)
	if createdAt.Before(times) {
		return nil
	}

	// TODO 优先从缓存里读取
	task, err = TaskCacheOne(red, param.Ty)
	if err != nil || len(task.ID) <= 0 {
		_, err = b.Table(db, "fb_task_list").
			Where(
				b.Eq("ty", param.Ty),
				b.Eq("state", 1),
			).
			Limit(1).
			Select(&task)
		if err != nil {
			fmt.Println("TaskNewbieBonusCall query updated user err", err, " uid ", sess.Uid, " username ", sess.Username)
			return err
		}
	}

	startAt := time.Unix(task.StartAt, 0)
	endAt := time.Unix(task.EndAt, 0)
	if createdAt.After(startAt) {
		startAt = createdAt
	}
	firstDeposit := time.UnixMilli(sess.FirstDeposit)
	if sess.FirstDeposit > 0 && !firstDeposit.IsZero() && time.UnixMilli(sess.FirstDeposit).Before(startAt) {
		fmt.Println("TaskNewbieBonusCall get member 存在历史充值  uid ", sess.Uid, " username ", sess.Username)
		return nil
	}

	if len(task.ID) <= 0 || curTime.Sub(startAt) > time.Hour*24*7 || curTime.After(endAt) || curTime.Before(startAt) {
		return nil
	}

	err = helper.JsonUnmarshal([]byte(task.Config), &conf)
	if err != nil {
		fmt.Println("TaskNewbieBonusCall helper.JsonUnmarshal err ", err, " task.Config ", task.Config, " ty ", param.Ty, " uid ", sess.Uid, " username ", sess.Username)
		return nil
	}

	amount, err := decimal.NewFromString(conf.Bonus)
	if err != nil {
		fmt.Println("TaskNewbieBonusCall decimal.NewFromString err ", err, " conf.Bonus ", conf.Bonus, " ty ", param.Ty, " uid ", sess.Uid, " username ", sess.Username)
		return nil
	}

	bonusContent, err := red.Get(ctx, bonusKey).Result()
	if len(bonusContent) > 0 {
		bonusContentArr := strings.Split(bonusContent, "_")
		bonusDetail.ID = bonusContentArr[0]
		bonusDetail.State, _ = strconv.ParseInt(bonusContentArr[1], 10, 64)
	}

	//if err != nil || len(bonusDetail.ID) <= 0 {
	//	_, err = b.Table(db, "fb_task_bonus").
	//		Fields("id", "state").
	//		Where(
	//			b.Eq("uid", sess.Uid),
	//			b.Eq("ty", param.Ty)).
	//		Limit(1).
	//		Select(&bonusDetail)
	//	if err != nil {
	//		fmt.Println("TaskNewbieBonusCall query updated user err", err, " uid ", sess.Uid, " username ", sess.Username)
	//		return err
	//	}
	//	if len(bonusDetail.ID) > 0 {
	//		err = red.Set(ctx, bonusKey, fmt.Sprintf("%s_%d", bonusDetail.ID, bonusDetail.State), time.Hour*1440).Err()
	//		if err != nil {
	//			fmt.Println("TaskNewbieBonusCall red.Set err", err)
	//			return err
	//		}
	//	}
	//}

	// 已领取过任务
	if len(bonusDetail.ID) > 0 {
		return nil
	}

	bonusDetail = TaskBonus{
		ID:         helper.GenId(),
		Uid:        sess.Uid,
		Username:   sess.Username,
		ParentUid:  sess.ParentUid,
		ParentName: sess.ParentName,
		Phone:      sess.Phone,
		Pid:        task.ID,
		Name:       task.Name,
		Ty:         task.Ty,
		Bonus:      amount.String(),
		State:      2,
		CreatedAt:  curTime.UnixMilli(),
		UpdatedAt:  curTime.UnixMilli(),
		ReviewName: "",
		ReviewAt:   0,
		ReviewUid:  "0",
		Remark:     "",
		UniqueId:   fmt.Sprintf("%d-%s", param.Ty, sess.Uid),
	}
	_, err = b.Table(db, "fb_task_bonus").Insert(&bonusDetail)
	if err != nil {
		fmt.Println("TaskNewbieBonusCall query updated user err", err)
		if strings.Contains(err.Error(), "Duplicate entry") {
			_, err = b.Table(db, "fb_task_bonus").
				Fields("id", "state").
				Where(b.Eq("uid", sess.Uid), b.Eq("ty", param.Ty)).
				Limit(1).
				Select(&bonusDetail)
			if err != nil {
				fmt.Println("TaskNewbieBonusCall query updated user err", err, " uid ", sess.Uid, " username ", sess.Username)
				return err
			}
			if len(bonusDetail.ID) > 0 {
				err = red.Set(ctx, bonusKey, fmt.Sprintf("%s_%d", bonusDetail.ID, bonusDetail.State), time.Hour*1440).Err()
				if err != nil {
					fmt.Println("TaskNewbieBonusCall red.Set err", err)
					return err
				}
			}
		}
		return err
	}
	err = red.Set(ctx, bonusKey, fmt.Sprintf("%s_%d", bonusDetail.ID, bonusDetail.State), time.Hour*1440).Err()
	if err != nil {
		fmt.Println("TaskNewbieBonusCall red.Set err", err)
		return err
	}
	return nil
}

func TaskCacheOne(red *redis.ClusterClient, ty int64) (TaskList, error) {
	data := TaskList{}
	key := fmt.Sprintf("vip:task:%d", ty)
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

func DailyTaskCacheOne(red *redis.ClusterClient, level string, ty int64) (TaskList, error) {
	data := TaskList{}
	key := fmt.Sprintf("vip:daily:%d:%s", ty, level)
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
func TaskBonusCache(red *redis.ClusterClient, uid string, ty int64) (string, error) {
	key := fmt.Sprintf("vip:task:bonus:%s:%d", uid, ty)
	return red.Get(ctx, key).Result()
}

func TaskBonusCacheOne(red *redis.ClusterClient, uid string, ty int64) (string, error) {
	key := fmt.Sprintf("vip:task:bonus:%s:%d", uid, ty)
	temp, err := red.Get(ctx, key).Result()
	if err != nil {
		return temp, err
	}
	return temp, nil
}
