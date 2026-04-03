package modules

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/lucacasonato/mqtt"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// PromoDepositTiered 首存阶梯活动
type PromoDepositTiered struct {
	ID                    string `json:"id" db:"id" borm:"id"`
	Uid                   string `json:"uid" db:"uid" borm:"uid"`                                                             // 用户ID
	Username              string `json:"username" db:"username" borm:"username"`                                              // 用户名
	Phone                 string `json:"phone" db:"phone" borm:"phone"`                                                       // 手机号
	ParentUid             string `json:"parent_uid" db:"parent_uid" borm:"parent_uid"`                                        // 上级UID
	ParentName            string `json:"parent_name" db:"parent_name" borm:"parent_name"`                                     // 上级用户名
	Name                  string `json:"name" db:"name" borm:"name"`                                                          // 活动名称
	Pid                   string `json:"pid" db:"pid" borm:"pid"`                                                             // 活动ID
	Bonus                 string `json:"bonus" db:"bonus" borm:"bonus"`                                                       // 奖金金额
	BetAmount             string `json:"bet_amount" db:"bet_amount" borm:"bet_amount"`                                        // 投注金额
	NetAmount             string `json:"net_amount" db:"net_amount" borm:"net_amount"`                                        // 旋转盈利金额
	State                 int64  `json:"state" db:"state" borm:"state"`                                                       // 状态 1:未领取 2:已领取 3:已过期 4:待审核
	BonusRate             string `json:"bonus_rate" db:"bonus_rate" borm:"bonus_rate"`                                        // 奖金比例
	DepositAmountMultiple string `json:"deposit_amount_multiple" db:"deposit_amount_multiple" borm:"deposit_amount_multiple"` // 存款倍数
	CreatedAt             int64  `json:"created_at" db:"created_at" borm:"created_at"`                                        // 创建时间
	UpdatedAt             int64  `json:"updated_at" db:"updated_at" borm:"updated_at"`                                        // 更新时间
	ReceivedAt            int64  `json:"received_at" db:"received_at" borm:"received_at"`                                     // 领取时间
	ReviewAt              int64  `json:"review_at" db:"review_at" borm:"review_at"`                                           // 审核时间
	Multiple              string `json:"multiple" db:"multiple" borm:"multiple"`
	Number                int64  `json:"number" db:"number" borm:"number"`                         // 旋转次数
	UnusedNum             int64  `json:"unused_num" db:"unused_num" borm:"unused_num"`             // 未使用次数
	DepositAmount         string `json:"deposit_amount" db:"deposit_amount" borm:"deposit_amount"` // 存款金额
	DepositNum            int64  `json:"deposit_num" db:"deposit_num" borm:"deposit_num"`
	GameId                string `json:"game_id" db:"game_id" borm:"game_id"`                         // 游戏ID
	Gear                  int64  `json:"gear" db:"gear" borm:"gear"`                                  // 阶梯
	Ty                    int64  `json:"ty" db:"ty" borm:"ty"`                                        // 存款金额
	BonusOrderId          string `json:"bonus_order_id" db:"bonus_order_id" borm:"bonus_order_id"`    // 存款金额
	MultipleAmount        string `json:"multiple_amount" db:"multiple_amount" borm:"multiple_amount"` // 存款金额
	Ymd                   int    `json:"ymd" db:"ymd" borm:"ymd"`
	RotationState         int    `json:"rotation_state" db:"rotation_state" borm:"rotation_state"`
}

type PromoDepositAwardRecord struct {
	ID              string `json:"id" borm:"id"`
	Uid             string `json:"uid" borm:"uid"`                             // 用户ID
	Username        string `json:"username" borm:"username"`                   // 用户名
	Phone           string `json:"phone" borm:"phone"`                         // 手机号
	ParentUid       string `json:"parent_uid" borm:"parent_uid"`               // 上级UID
	ParentName      string `json:"parent_name" borm:"parent_name"`             // 上级用户名
	FirstNum        int64  `json:"first_num" borm:"first_num"`                 // 首次充值阶梯剩余旋转次数
	FirstTotalNum   int64  `json:"first_total_num" borm:"first_total_num"`     // 首次充值阶梯总旋转次数
	RestoreNum      int64  `json:"restore_num" borm:"restore_num"`             // 复存充值阶剩余梯旋转次数
	RestoreTotalNum int64  `json:"restore_total_num" borm:"restore_total_num"` // 首次充值阶梯总旋转次数
	DailyNum        int64  `json:"daily_num" borm:"daily_num"`                 // 每日充值阶梯剩余旋转次数
	DailyTotalNum   int64  `json:"daily_total_num" borm:"daily_total_num"`     // 首次充值阶梯总旋转次数
	TotalNum        int64  `json:"total_num" borm:"total_num"`                 // 历史总旋转次数
	NetAmount       string `json:"net_amount" borm:"net_amount"`               // 奖励金
	Bonus           string `json:"bonus" borm:"bonus"`                         // 礼金
	CreatedAt       int64  `json:"created_at" borm:"created_at"`               // 创建时间
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`               // 更新时间
}

type DepositLadderConf struct {
	Conf             []DepositLadderConfDetail `json:"conf"`
	UserList         []DepositUserList         `json:"user_list"`
	RestoreNum       []int64                   `json:"restore_num"`
	RepeatedlyNum    int64                     `json:"repeatedly_num"`
	AutoCredit       int                       `json:"auto_credit"`
	RewardType       int                       `json:"reward_type"`
	SourceRule       int                       `json:"source_rule"`
	ReviewMethod     int                       `json:"review_method"`
	ActivityRange    int                       `json:"activity_range"`
	DepositChannels  []string                  `json:"deposit_channels"`
	RotateSingleBet  string                    `json:"rotate_single_bet"`
	RotateExpireTime int                       `json:"rotate_expire_time"`
	RotateGame       []string                  `json:"rotate_game"`
	TurnoverLimit    interface{}               `json:"turnover_limit"`
}

type DepositLadderConfDetail struct {
	Gear            int64  `json:"gear"`
	BonusRate       string `json:"bonus_rate"`
	RotateNum       int64  `json:"rotate_num"`
	BonusAmount     string `json:"bonus_amount"`
	BonusMultiple   string `json:"bonus_multiple"`
	DepositAmount   string `json:"deposit_amount"`
	DepositMultiple string `json:"deposit_multiple"`
}

type DepositUserList struct {
	Name string `json:"n"`
	Id   string `json:"id"`
}

type BonusFd struct {
	Db       *sql.DB              `json:"db"`
	Red      *redis.ClusterClient `json:"red"`
	Tx       *sql.Tx              `json:"tx"`
	Turnover MembersTurnoverDb    `json:"turnover"`
	Bonus    PromoBonusDb         `json:"bonus"`
}

// FirstDepositLadderBonusCall 根据用户行为生成奖励记录
func FirstDepositLadderBonusCall(db *sql.DB, red *redis.ClusterClient, mqt *mqtt.Client, memberInfo Member, depositInfo DepositDb, gt int64) (isDone bool, err error) {

	var (
		curTime               = time.Now()
		locs                  = time.FixedZone("GMT", 8*3600)
		promoArr              []PromoListDb
		promo                 PromoListDb
		rotateRecord          PromoDepositAwardRecord
		conf                  DepositLadderConf
		stepConf              DepositLadderConfDetail
		depositNum, bonusType int64
		platsBody             = "[]"
		rotationType          string
		plats                 []string
		paymentPlatformId     string
		uniqueLock            string
		userIds               []string
	)

	if depositInfo.ActivityId != 19 {
		fmt.Println("FirstDepositLadderBonusCall 用户为勾选充值活动 ", depositInfo.Id, "amount", depositInfo.Amount, " ActivityId ", depositInfo.ActivityId, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}
	uidInt, _ := strconv.ParseInt(memberInfo.Uid, 10, 64)
	// depositId, _ := strconv.ParseInt(depositInfo.Id, 10, 64)
	ymd, _ := strconv.Atoi(curTime.In(locs).Format("20060102"))
	depositAmount, _ := decimal.NewFromString(depositInfo.Amount)
	if len(depositInfo.Id) <= 0 || depositAmount.LessThanOrEqual(decimal.NewFromInt(0)) {
		fmt.Println("FirstDepositLadderBonusCall select 无效充值数据 ", depositInfo.Id, "amount", depositInfo.Amount, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}
	conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.In("ty", 19, 20, 21),
	}
	// 从盲盒活动表中，查询当前活动
	_, err = b.Table(db, "fb_promo_list").Where(conds...).OrderBy("ty asc").Select(&promoArr)
	if err != nil {
		fmt.Println("FirstDepositLadderBonusCall  promo err", err)
		return
	}

	depositLock := "deposit:ladder:" + depositInfo.Id
	isLocked, err := red.SetNX(ctx, depositLock, "1", time.Hour*24).Result()
	if err != nil || !isLocked {
		fmt.Println("FirstDepositLadderBonusCall err ", err, " 已存在 Uid ", memberInfo.Uid, " Username ", memberInfo.Username, " depositInfo.Id ", depositInfo.Id)
		return
	}

	for _, pp := range promoArr {
		endAt := time.UnixMilli(int64(pp.EndAt))
		startAt := time.UnixMilli(int64(pp.StartAt))
		if curTime.After(endAt) || curTime.Before(startAt) || pp.State == 2 {
			fmt.Println("FirstDepositLadderBonusCall 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"),
				" Name ", pp.Name,
				" ty ", pp.Ty,
				" uid ", memberInfo.Uid,
				" username ", memberInfo.Username)
			continue
		}
		conf = DepositLadderConf{}
		// 解析配置
		err = helper.JsonUnmarshal([]byte(pp.Config), &conf)
		if err != nil {
			fmt.Println("FirstDepositLadderBonusCall JsonUnmarshal conf err", err.Error(),
				" Name ", pp.Name,
				" ty ", pp.Ty,
				" uid ", memberInfo.Uid,
				" username ", memberInfo.Username,
				"config ", pp.Config)
			return
		}

		if len(conf.Conf) <= 0 {
			fmt.Println("FirstDepositLadderBonusCall 配置阶梯无效 ", depositInfo.Id,
				"amount", depositInfo.Amount,
				" uid ", memberInfo.Uid, " username ", memberInfo.Username,
				" conf ", promo.Config)
			continue
		}

		switch pp.Ty {
		case 19: // 首存活动
			if memberInfo.FirstDeposit > 0 || gt != 1 {
				continue
			}
			depositNum++
			promo = pp
			rotationType = "first"
			bonusType = PromoDepositFirstBonus
			uniqueLock = fmt.Sprintf("d:%s:19:%d", memberInfo.Uid, depositNum)
		case 20: // 复存活动
			var (
				num, maxNum int64
			)
			for _, v := range conf.RestoreNum {
				if v > maxNum {
					maxNum = v
				}
			}
			if memberInfo.DepositCount >= maxNum {
				fmt.Println("FirstDepositLadderBonusCall 复存数超出上限  username ", memberInfo.Username, " uid ", memberInfo.Uid, " memberInfo.DepositCount ", memberInfo.DepositCount, " maxNum ", maxNum)
				continue
			}
			_, err = b.Table(db, "fb_deposits").Fields("count(*) num").Where(b.Eq("uid", uidInt), b.Eq("status", "COMPLETED"), b.Eq("save_ty", 1), b.Neq("payment_channel_id", 2000)).Select(&num)
			if err != nil {
				fmt.Println("FirstDepositLadderBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
				continue
			}

			for _, v := range conf.RestoreNum {
				if num == v {
					promo = pp
					depositNum = num
					rotationType = "restore"
					bonusType = PromoDepositRestoreBonus
					uniqueLock = fmt.Sprintf("d:%s:20:%d", memberInfo.Uid, depositNum)
					break
				}
			}

		case 21: // 每日多次活动
			var num int64
			_, err = b.Table(db, "fb_promo_deposit_tiered").Fields("count(*) num").Where(
				b.Eq("uid", uidInt),
				b.Eq("ty", 21),
				b.Eq("ymd", ymd),
			).Select(&num)
			if err != nil {
				fmt.Println("FirstDepositLadderBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
				continue
			}
			depositNum = num + 1
			if depositNum <= conf.RepeatedlyNum {
				promo = pp
				rotationType = "daily"
				bonusType = PromoDepositDailyBonus
				uniqueLock = fmt.Sprintf("d:%s:21:%d:%d", memberInfo.Uid, ymd, depositNum)
			}

		}

		if len(promo.Id) > 0 {
			break
		}
	}

	// 没有活动，直接返回
	if len(promo.Id) <= 0 {
		fmt.Println("FirstDepositLadderBonusCall len(data.Id) <= 0 不达标 ", depositInfo.Id, "amount", depositInfo.Amount, " uid ", memberInfo.Uid, " username ", memberInfo.Username, " DepositCount ", memberInfo.DepositCount)
		return
	}

	for _, v := range conf.DepositChannels {
		if v == depositInfo.PaymentPlatformId {
			paymentPlatformId = v
		}
	}

	if len(paymentPlatformId) <= 0 {
		fmt.Println("FirstDepositLadderBonusCall paymentChannelId is empty ", conf.DepositChannels, " PaymentPlatformId ", depositInfo.PaymentPlatformId, " Name ", promo.Name, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	// 是否指定用户
	if len(conf.UserList) > 0 && conf.ActivityRange == 1 {
		var isAllow bool
		for _, v := range conf.UserList {
			userIds = append(userIds, v.Id)
			if v.Id == memberInfo.Uid {
				isAllow = true
			}
		}
		if !isAllow {
			fmt.Println("FirstDepositLadderBonusCall 不在名单内 ", conf.UserList, " Name ", promo.Name, " username ", memberInfo.Username, " uid ", memberInfo.Uid, " userIds ", userIds)
			return
		}
	}

	// userlist
	for _, v := range conf.Conf {
		bonusAmount, _ := decimal.NewFromString(v.DepositAmount)
		if !bonusAmount.IsPositive() {
			break
		}
		if depositAmount.GreaterThanOrEqual(bonusAmount) {
			stepConf = v
		}

	}

	if stepConf.Gear <= 0 {
		fmt.Println("FirstDepositLadderBonusCall 阶梯不达标 ", depositInfo.Id, "amount", depositInfo.Amount, " uid ", memberInfo.Uid, " username ", memberInfo.Username, "conf ", conf.Conf)
		return
	}

	bonusMultiple, _ := decimal.NewFromString(stepConf.BonusMultiple)
	depositMultiple, _ := decimal.NewFromString(stepConf.DepositMultiple)
	bonus, _ := decimal.NewFromString(stepConf.BonusAmount)
	bonusRate, _ := decimal.NewFromString(stepConf.BonusRate)

	if conf.RewardType == 0 {
		bonus = depositAmount.Mul(bonusRate).Div(decimal.NewFromFloat(100))
	}

	_, err = b.Table(db, "fb_promo_deposit_award_record").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateRecord)
	if err != nil {
		fmt.Println("FirstDepositLadderBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

	if len(rotateRecord.Uid) <= 0 {
		_, err = b.Table(db, "fb_promo_deposit_award_record").Insert(&PromoDepositAwardRecord{
			ID:        helper.GenId(),
			Uid:       memberInfo.Uid,
			Username:  memberInfo.Username,
			Phone:     memberInfo.Phone,
			Bonus:     "0",
			NetAmount: "0",
			CreatedAt: curTime.UnixMilli(),
		})
		if err != nil {
			fmt.Println("FirstDepositLadderBonusCall fb_promo_deposit_award_record err ", err, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		}
	}

	if len(stepConf.BonusMultiple) <= 0 {
		stepConf.BonusMultiple = "0"
	}

	if len(stepConf.BonusRate) <= 0 {
		stepConf.BonusRate = "0"
	}

	if len(stepConf.DepositMultiple) <= 0 {
		stepConf.DepositMultiple = "0"
	}

	data := PromoDepositTiered{
		ID:                    depositInfo.Id,
		Uid:                   memberInfo.Uid,
		Username:              memberInfo.Username,
		Phone:                 memberInfo.Phone,
		ParentUid:             memberInfo.ParentUid,
		ParentName:            memberInfo.ParentName,
		Pid:                   promo.Id,
		Bonus:                 bonus.String(),
		BetAmount:             "0",
		NetAmount:             "0",
		State:                 2,
		BonusRate:             stepConf.BonusRate,
		CreatedAt:             curTime.UnixMilli(),
		UpdatedAt:             curTime.UnixMilli(),
		ReceivedAt:            curTime.UnixMilli(),
		ReviewAt:              curTime.UnixMilli(),
		Multiple:              stepConf.BonusMultiple,
		Number:                stepConf.RotateNum,
		UnusedNum:             stepConf.RotateNum,
		DepositAmount:         depositAmount.String(),
		GameId:                "0",
		Gear:                  stepConf.Gear,
		Name:                  promo.Name,
		DepositAmountMultiple: stepConf.DepositMultiple,
		DepositNum:            depositNum,
		Ty:                    promo.Ty,
		BonusOrderId:          SfGenId(),
		MultipleAmount:        bonus.Mul(bonusMultiple).Add(depositAmount.Mul(depositMultiple)).StringFixed(2),
		Ymd:                   ymd,
	}

	turnoverLimit, ok := conf.TurnoverLimit.(map[string]interface{})
	if ok {
		for _, v := range turnoverLimit {

			platformId, okk := v.(map[string]interface{})
			if okk && len(platformId) > 0 {
				for kk, vv := range platformId {
					gameList, okk := vv.([]string)
					if okk && len(gameList) > 0 {
						for _, vvv := range gameList {
							plats = append(plats, fmt.Sprintf("%v:%v", kk, vvv))
						}
						continue
					}
					plats = append(plats, fmt.Sprintf("%v:all", kk))
				}
			}
		}

		if len(plats) > 0 {
			platsByte, _ := helper.JsonMarshal(&plats)
			if len(platsByte) > 0 {
				platsBody = string(platsByte)
			}
		}
	}

	if !ok {
		fmt.Println("FirstDepositLadderBonusCall 打码配置为空   Id ", depositInfo.Id, " turnoverLimit ", conf.TurnoverLimit, " ty ", data.Ty, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
	}

	//for k, v := range conf.TurnoverLimit {
	//	if len(v) > 0 {
	//		for _, vv := range v {
	//			plats = append(plats, fmt.Sprintf("%v:%v", k, vv))
	//		}
	//	}
	//	plats = append(plats, fmt.Sprintf("%v:all", k))
	//}
	//platsByte, _ := helper.JsonMarshal(&plats)
	//if len(platsByte) > 0 {
	//	platsBody = string(platsByte)
	//}

	// TODO 唯一判断
	expireTime := time.Hour * 24
	if data.Ty == 19 || data.Ty == 20 {
		expireTime = time.Hour * 24 * 30 * 12
	}
	isLocked, err = red.SetNX(ctx, uniqueLock, data.DepositNum, expireTime).Result()
	if err != nil || !isLocked {
		fmt.Println("FirstDepositLadderBonusCall err ", err, " uniqueLock ", uniqueLock, " Username ", memberInfo.Username, " depositInfo.Id ", depositInfo.Id)
		return
	}

	err = b.Transaction(db, func(tx *sql.Tx) error {
		_, err1 := b.Table(tx, "fb_promo_deposit_tiered").Insert(&data)
		if err1 != nil {
			fmt.Println("FirstDepositLadderBonusCall Claim turnover insert err1 ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err1
		}

		_, err1 = b.Table(tx, "fb_promo_deposit_award_record").Where(b.Eq("uid", uidInt)).Update(b.V{
			rotationType + "_num":       b.U(fmt.Sprintf("%s_num+%d", rotationType, data.Number)),
			rotationType + "_total_num": b.U(fmt.Sprintf("%s_total_num+%d", rotationType, data.Number)),
			"total_num":                 b.U(fmt.Sprintf("total_num+%d", data.Number)),
			"bonus":                     b.U(fmt.Sprintf("bonus+%s", data.Bonus)),
			"updated_at":                data.CreatedAt,
		})

		if err1 != nil {
			fmt.Println("FirstDepositLadderBonusCall fb_promo_deposit_award_record err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err1
		}

		if bonus.GreaterThan(decimal.NewFromFloat(0)) {
			remark := fmt.Sprintf("%s(Pid:%s) 礼金：%s(%s倍),充值:%s(%s倍), 总打码流水%s",
				data.Name, data.Pid, data.Bonus, data.Multiple, data.DepositAmount,
				data.DepositAmountMultiple, data.MultipleAmount)
			transArg := TransactionArg{
				Db:       db,
				Tx:       tx,
				Rdb:      red,
				CashType: TransactionPromoBonus,
				BillNo:   data.ID,
				Amount:   bonus,
				Remark:   remark,
			}
			err1 = TransactionAdd(memberInfo, transArg)
			if err1 != nil {
				fmt.Println("FirstDepositLadderBonusCall  TransactionAdd err ", err1)
				return err1
			}
		}

		remarkJson, _ := helper.JsonMarshal(bonusRemark{
			BetAmount: data.BetAmount,
			Bonus:     fmt.Sprintf("礼金：%s(%s倍),充值:%s(%s倍), 总打码流水%s", data.Bonus, data.Multiple, data.DepositAmount, data.DepositAmountMultiple, data.MultipleAmount),
			BonusRate: "0",
		})
		param := BonusFd{
			Db:  db,
			Red: red,
			Tx:  tx,
			Turnover: MembersTurnoverDb{
				ID:          SfGenId(),
				Uid:         data.Uid,            // 用户ID
				Username:    data.Username,       // 用户名
				Phone:       data.Phone,          //手机号
				ParentUid:   data.ParentUid,      // 上级UID
				ParentName:  data.ParentName,     // 上级用户名
				Pid:         data.Pid,            // 活动ID
				Bonus:       data.Bonus,          // 奖金金额
				Locked:      data.MultipleAmount, // 奖金金额
				Multiple:    data.Multiple,       // 打码倍数
				Turnover:    data.MultipleAmount, // 流水金额
				Finished:    "0",                 // 已完成流水金额
				State:       1,                   // 状态 1:未完成 2:已完成 3清零
				Plats:       platsBody,           // 打码流水计算场馆
				CreatedAt:   curTime.UnixMilli(), // 创建时间
				UpdatedAt:   curTime.UnixMilli(), // 更新时间
				Ty:          2,                   // 流水类型 1后台上分 2活动彩金
				Pname:       promo.Name,          // 活动名
				UpdatedUid:  "0",                 //
				UpdatedName: "",
				BillNo:      data.ID,
				CreatedName: "system",
			},
			Bonus: PromoBonusDb{
				ID:          data.BonusOrderId,   // 关联fb_promo_cq_nine_slot的主键（两个表主键一致）
				Uid:         data.Uid,            // 用户ID
				Username:    data.Username,       // 用户名
				ParentUid:   data.ParentUid,      // 上级UID
				ParentName:  data.ParentName,     // 上级用户名
				ActivityId:  data.Pid,            // 活动ID
				CashType:    bonusType,           // 活动类型：大转盘
				Bonus:       data.Bonus,          // 奖金金额
				Multiple:    data.Multiple,       // 打码倍数
				CreatedAt:   curTime.UnixMilli(), // 创建时间
				UpdatedAt:   curTime.UnixMilli(), // 创建时间
				ReviewState: 2,                   // 审核状态
				ReviewAt:    curTime.UnixMilli(), // 审核时间
				ReviewUid:   "0",                 // 审核人uid
				ReviewName:  "system",            // 审核人名
				Remark:      string(remarkJson),  // 备注
			},
		}

		return BonusWithTurnoverAdd(param)
	})

	if err != nil {
		_ = red.Del(ctx, depositLock).Err()
		_ = red.Del(ctx, uniqueLock).Err()
		fmt.Println("FirstDepositLadderBonusCall Transaction err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return false, err
	}
	isDone = true
	fmt.Println("FirstDepositLadderBonusCall-data  depositId ", depositInfo.Id, " isDone ", isDone, " ty ", data.Ty, " username ", memberInfo.Username, " uid ", memberInfo.Uid, " conf ", stepConf)
	if data.Ty != 19 {
		return isDone, nil
	}
	// 通过uid推送给前端
	pubData := MqttRotatePublishItem{
		Id:        data.ID,
		Ty:        int(data.Ty),
		Num:       data.Number,
		UnusedNum: data.UnusedNum,
		Bonus:     data.Bonus,
	}

	if len(conf.RotateGame) > 0 {
		var (
			list []Game
		)

		_, err1 := b.Table(db, "fb_game_lists").
			Fields("en_name", "img", "code", "game_id", "game_type", "id", "platform_id").
			Where(b.In("id", conf.RotateGame)).
			Limit(200).
			Select(&list)
		if err1 != nil {
			fmt.Println("FirstDepositLadderBonusCall NotifyMember err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		}

		for _, v := range list {
			pubData.List = append(pubData.List, MqttRotateGameItem{
				GameId:     v.Id,
				GameCode:   v.Code,
				Code:       v.Code,
				PlatformId: v.PlatformId,
				Img:        v.Img,
				Name:       v.EnName,
			})
		}
	}

	pubDataByte, _ := helper.JsonMarshal(pubData)
	topicId := "mqtt_rotate_notify_" + memberInfo.Uid
	err1 := mqt.Publish(ctx, topicId, pubDataByte, mqtt.AtLeastOnce)
	if err1 != nil {
		fmt.Println("FirstDepositLadderBonusCall-err err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

	return isDone, nil
}

func BonusWithTurnoverAdd(param BonusFd) (err error) {

	if len(param.Turnover.ID) > 0 {
		if len(param.Turnover.CreatedName) <= 0 {
			param.Turnover.CreatedName = "system"
		}
		_, err = b.Table(param.Tx, "fb_members_turnover").Insert(&param.Turnover)
		if err != nil {
			fmt.Println("BonusAdd  fb_members_turnover insert err ", err, " turnover ", param.Turnover)
			return
		}
	}

	if len(param.Bonus.CreatedName) <= 0 {
		param.Bonus.CreatedName = "system"
	}
	_, err = b.Table(param.Tx, "fb_promo_bonus").Insert(&param.Bonus)
	if err != nil {
		fmt.Println("BonusAdd  fb_promo_bonus insert err ", err, " Bonus ", param.Bonus)
		return
	}
	return
}
