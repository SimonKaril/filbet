package modules

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type UserRotateDetail struct {
	State     int64  `json:"state"`      // 0未赠送，1已赠送
	UnusedNum int64  `json:"unused_num"` // 赠送次数
	RotateId  string `json:"rotateId"`   // 赠送记录ID
	BetAmount string `json:"bet_amount"` // 赠送投注金额
}

type GameListDetail struct {
	Name         string `json:"name"`
	PlatformName string `json:"platform_name"`
	BetAmount    string `json:"bet_amount"`
}

type UserRotateBillFd struct {
	Db           *sql.DB              `json:"db"`
	Red          *redis.ClusterClient `json:"red"`
	Uid          string               `json:"uid"`
	BillNoHash   string               `json:"bill_no_hash"`
	GameId       string               `json:"game_id"`
	PlatformName string               `json:"platform_name"`
	NetAmount    string               `json:"net_amount"`
	RotateId     string               `json:"rotate_id"`
	M            Member               `json:"member"`
}

var TurntableGameList = map[string]GameListDetail{
	"17453879174946": {Name: "jili", BetAmount: "1"}, // Super Ace
	"20250901303542": {Name: "jili", BetAmount: "1"}, // Super Ace 2
	"17453879254297": {Name: "jili", BetAmount: "1"}, // Super Ace Joker
	"17453878613662": {Name: "jili", BetAmount: "1"}, // Fortune Gems 2
	"17453879180503": {Name: "jili", BetAmount: "1"}, // Golden Empire
	"17453879164351": {Name: "jili", BetAmount: "1"}, // Fortune Gems
	"17453878929602": {Name: "jili", BetAmount: "1"}, // Super Ace Deluxe
	"17453878619132": {Name: "jili", BetAmount: "1"}, // Fortune Gems 3
	"17453879185857": {Name: "jili", BetAmount: "1"}, // Money Coming
	"17453879153126": {Name: "jili", BetAmount: "1"}, // Boxing King

}

var DepositGameList = map[string]GameListDetail{
	"17453879174946": {Name: "Super Ace", PlatformName: "jili", BetAmount: "0.5"},        // Super Ace
	"20250901303542": {Name: "Super Ace 2", PlatformName: "jili", BetAmount: "0.5"},      // Super Ace 2
	"17453879254297": {Name: "Super Ace Joker", PlatformName: "jili", BetAmount: "0.5"},  // Super Ace Joker
	"17453878613662": {Name: "Fortune Gems 2", PlatformName: "jili", BetAmount: "0.5"},   // Fortune Gems 2
	"17453879164351": {Name: "Fortune Gems", PlatformName: "jili", BetAmount: "0.5"},     // Fortune Gems
	"17453878929602": {Name: "Super Ace Deluxe", PlatformName: "jili", BetAmount: "0.5"}, // Super Ace Deluxe
	"17453878619132": {Name: "Fortune Gems 3", PlatformName: "jili", BetAmount: "0.5"},   // Fortune Gems 3
	"17453879153126": {Name: "Boxing King", PlatformName: "jili", BetAmount: "0.5"},      // Boxing King
	"17453878763546": {Name: "Lucky Jaguar", PlatformName: "jili", BetAmount: "0.5"},     // Boxing King
	"17453879202180": {Name: "Charge Buffalo", PlatformName: "jili", BetAmount: "0.5"},   // Boxing King
	"17453878822180": {Name: "Money Pot", PlatformName: "jili", BetAmount: "0.5"},        // Boxing King
	"17453879191363": {Name: "Mega Ace", PlatformName: "jili", BetAmount: "0.5"},         // Boxing King
	"17453879001813": {Name: "Wild Ace", PlatformName: "jili", BetAmount: "0.5"},         // Boxing King
}

// https://qsgpn7a1512s.sg.larksuite.com/wiki/D57uwij94iehkWktSChl5mUdg7g
// GetUserRotateNum 查询用户旋转次数
func GetUserRotateNum(db *sql.DB, red *redis.ClusterClient, uid string, gameId string) (resp UserRotateDetail, err error) {

	lock := fmt.Sprintf("rotate:n:%s", uid)
	isLocked, err := red.SetNX(ctx, lock, "1", time.Second*10).Result()
	defer func(t time.Time) {
		fmt.Println("GetUserRotateNum-data took:", time.Since(t), " uid ", uid, " lock ", lock, " err ", err, " gameId ", gameId, " isLocked ", isLocked, " resp ", resp)
	}(time.Now())
	if err != nil || !isLocked {
		fmt.Println("GetUserRotateNum 并发操作 ", uid, " gameId ", gameId)
		return
	}

	defer func() {
		if err != nil {
			red.Del(ctx, lock).Err()
		}
	}()

	uidInt, _ := strconv.ParseInt(uid, 10, 64)
	// kyc通过送免费旋转
	resp, err = RotateKycCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// 电销名单
	resp, err = rotateTelemarketingCall(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// 每日充值+投注
	resp, err = rotateDailyDepositCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// 大转盘
	resp, err = turntableRotateCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}

	// 存款阶梯
	resp, err = depositRotateCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}

	// Fortune Gems 注册-KYC送20次免费旋转
	resp, err = rotateRegKycCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// Super Ace 首存送免费旋转
	resp, err = rotateFirstDepositCallExt(db, red, uidInt, gameId)
	if len(resp.RotateId) > 0 {
		return
	}

	return
}

type UserRotateNum struct {
	Db         *sql.DB              `json:"db"`
	Red        *redis.ClusterClient `json:"red"`
	Uid        string               `json:"uid"`
	GameId     string               `json:"game_id"`
	PlatformId string               `json:"platform_id"`
	ExpireTime time.Time            `json:"expire_time"`
}

func GetUserRotateNumV2(param UserRotateNum) (resp UserRotateDetail, err error) {

	lock := fmt.Sprintf("rotate:n:%s", param.Uid)
	isLocked, err := param.Red.SetNX(ctx, lock, "1", time.Second*10).Result()
	defer func(t time.Time) {
		fmt.Println("GetUserRotateNum-data took:", time.Since(t), " uid ", param.Uid, " lock ", lock, " err ", err, " gameId ", param.GameId, " isLocked ", isLocked, " resp ", resp)
	}(time.Now())
	if err != nil || !isLocked {
		fmt.Println("GetUserRotateNum 并发操作 ", param.Uid, " gameId ", param.GameId)
		return
	}

	defer func() {
		if err != nil {
			param.Red.Del(ctx, lock).Err()
		}
	}()

	uidInt, _ := strconv.ParseInt(param.Uid, 10, 64)
	// 电销名单
	resp, err = rotateTelemarketingCall(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// 每日充值+投注
	resp, err = rotateDailyDepositCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// 大转盘
	resp, err = turntableRotateCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}

	// 存款阶梯
	resp, err = depositRotateCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}

	// Fortune Gems 注册-KYC送20次免费旋转
	resp, err = rotateRegKycCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}
	// Super Ace 首存送免费旋转
	resp, err = rotateFirstDepositCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}

	// kyc通过送免费旋转
	resp, err = RotateKycCallExt(param.Db, param.Red, uidInt, param.GameId)
	if len(resp.RotateId) > 0 {
		return
	}
	return
}

// CancelUserRotateNumCall 取消用户旋转次数状态
func CancelUserRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateId string) (err error) {

	var rotateIdInt int64
	rotateIdArr := strings.Split(rebateId, "_")
	if len(rotateIdArr) > 1 {
		rotateIdInt, _ = strconv.ParseInt(rotateIdArr[1], 10, 64)
		rotationType, _ := strconv.ParseInt(rotateIdArr[0], 10, 64)
		// TODO 后面新增免费旋转活动根据带入id前缀判断
		switch rotationType {
		case PromoRotationKyc: // kyc通过送免费旋转-
			_, err = cancelRotateKycCall(db, red, uid, gameId, rotateIdInt)
		case PromoRotationTelemarketingBonus: // 电销
			_, err = cancelTelemarketingRotateNumCall(db, red, uid, gameId, rotateIdInt)
		case PromoRotationDepositAndBetBonus: // 每日存款+投注
			_, err = cancelDailyRotateNumCall(db, red, uid, gameId, rotateIdInt)
		case PromoRotationRegKycBonus: // 注册kyc
			_, err = cancelKycRegRotateNumCall(db, red, uid, gameId, rotateIdInt)
		case PromoRotationFDepositBonus: // 首存
			_, err = cancelFirstDepositRotateNumCall(db, red, uid, gameId, rotateIdInt)
		case PromoRotationDepositFirstBonus: // 首存阶梯奖励
		case PromoRotationDepositRestoreBonus: // 复存阶梯奖励
		case PromoRotationDepositDailyBonus: // 多次存阶梯奖励

		default:
			err = cancelTruncateRotateNumCall(db, red, uid, gameId, rotateIdInt)

		}
		return
	}

	// TODO 兼容老版本
	rotateIdInt, _ = strconv.ParseInt(rebateId, 10, 64)
	var (
		ok bool
	)

	ok, err = cancelTelemarketingRotateNumCall(db, red, uid, gameId, rotateIdInt)
	if ok {
		return
	}

	ok, err = cancelDailyRotateNumCall(db, red, uid, gameId, rotateIdInt)
	if ok {
		return
	}

	ok, err = cancelKycRegRotateNumCall(db, red, uid, gameId, rotateIdInt)
	if ok {
		return
	}
	ok, err = cancelFirstDepositRotateNumCall(db, red, uid, gameId, rotateIdInt)
	if ok {
		return
	}

	return
}

// DecUserRotateNumCall 扣减用户旋转次数
func DecUserRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, billNoHash string, gameId string, netAmount string, rotateId string, remain int64) (err error) {

	netAmountFloat, _ := decimal.NewFromString(netAmount)
	if len(rotateId) <= 0 {
		fmt.Println("DecUserRotateNumCall-err len(rotateId) <=0 uid ", uid, " billNoHash ", billNoHash, " gameId ", gameId, " netAmount ", netAmount, " rotateId ", rotateId, " remain ", remain)
		return
	}

	fmt.Println("DecUserRotateNumCall-datas uid ", uid, " billNoHash ", billNoHash, " gameId ", gameId, " netAmount ", netAmount, " rotateId ", rotateId, " remain ", remain)
	lock := fmt.Sprintf("rotate:dec:%s", billNoHash)
	isLocked, err := red.SetNX(ctx, lock, "1", time.Hour*24).Result()
	defer func(t time.Time) {
		if err != nil {
			fmt.Println("DecUserRotateNumCall-err err1 ", err, " uid ", uid, " billNoHash ", billNoHash, " rotateId ", rotateId, " remain ", remain)
		}
		fmt.Println("DecUserRotateNumCall-data uid took: ", time.Since(t), " uid ", uid, " lock ", lock, " err ", err, " isLocked ", isLocked, " billNoHash ", billNoHash)
	}(time.Now())
	if err != nil || !isLocked {
		fmt.Println("DecUserRotateNumCall 并发操作 ", uid, " gameId ", gameId)
		return
	}

	var (
		rotateIdInt int64
		ok          bool
	)

	uidInt, _ := strconv.ParseInt(uid, 10, 64)
	rotateIdArr := strings.Split(rotateId, "_")
	if len(rotateIdArr) > 1 {
		rotateIdInt, _ = strconv.ParseInt(rotateIdArr[1], 10, 64)
		rotationType, _ := strconv.ParseInt(rotateIdArr[0], 10, 64)
		switch rotationType {
		case PromoRotationKyc: // kyc通过送免费旋转
			_, err = rotateKycDecNumCallExt(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat, billNoHash)
		case PromoRotationTelemarketingBonus: // 电销
			_, err = decRotateTelemarketingCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
		case PromoRotationDepositAndBetBonus: // 每日存款+投注
			_, err = rotateDecNumCallExt(db, red, uidInt, netAmountFloat, gameId, rotateIdInt, remain)
		case PromoRotationRegKycBonus: // 注册kyc
			_, err = decRotateRegKycCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
		case PromoRotationFDepositBonus: // 首存
			_, err = decRotateFirstDepositCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
		case PromoRotationDepositFirstBonus, PromoRotationDepositRestoreBonus, PromoRotationDepositDailyBonus: // 存款阶梯
			err = depositRotateDecNumCallExt(db, red, uidInt, netAmountFloat, gameId, rotateIdInt, remain)
		default:
			err = turnTableRotateDecNumCallExt(db, red, uidInt, netAmountFloat, gameId, rotateIdInt, remain)
		}
		return
	}

	// TODO 兼容老版本
	rotateIdInt, _ = strconv.ParseInt(rotateId, 10, 64)

	// 电销扣减
	ok, err = decRotateTelemarketingCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
	if ok {
		return
	}
	// Super Ace Deluxe / Super Ace Joker /Fortune Gems 2 Fortune Gems 3
	ok, err = rotateDecNumCallExt(db, red, uidInt, netAmountFloat, gameId, rotateIdInt, remain)
	if ok {
		return
	}
	// Fortune Gems 注册-KYC送20次免费旋转
	ok, err = decRotateRegKycCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
	if ok {
		return
	}
	// Super Ace 首存送免费旋转
	ok, err = decRotateFirstDepositCall(db, red, uidInt, gameId, rotateIdInt, remain, netAmountFloat)
	if ok {
		return
	}

	return
}

// UserRotateBillCall 免费旋转账单
func UserRotateBillCall(param UserRotateBillFd) (code int, err error) {

	var (
		promoBonus PromoBonusDb
		bonusDec   decimal.Decimal
	)

	if param.Db == nil || param.Red == nil {
		fmt.Println("UserRotateBillCall-err param.Db == nil || param.Red == nil ", param)
		return 1000, fmt.Errorf("param.Db == nil || param.Red == nil %+v", param)
	}

	netAmountFloat, _ := decimal.NewFromString(param.NetAmount)
	if len(param.RotateId) <= 0 || len(param.BillNoHash) <= 0 {
		fmt.Println("UserRotateBillCall-err len(rotateId) <=0 param ", param)
		return 1000, fmt.Errorf("rotationId or BillNoHash empty %+v", param)
	}

	if netAmountFloat.LessThanOrEqual(decimal.NewFromInt(0)) {
		fmt.Println("UserRotateBillCall-err len(rotateId) <=0 param ", param)
		return 1000, fmt.Errorf("rotationId or BillNoHash empty %+v", param)
	}

	fmt.Println("UserRotateBillCall-data param ", param)
	lock := fmt.Sprintf("rotate:bill:%s:%s", param.BillNoHash, param.RotateId)
	isLocked, err := param.Red.SetNX(ctx, lock, "1", time.Hour*24).Result()
	defer func(t time.Time) {
		fmt.Println("UserRotateBillCall-data took:", time.Since(t), " param ", param)
	}(time.Now())
	if err != nil {
		fmt.Println("UserRotateBillCall redis lock err ", err, " param ", param)
		return 1000, err
	}

	if !isLocked {
		fmt.Println("UserRotateBillCall 并发操作 parma ", param)
		return 2000, fmt.Errorf("lock err")
	}

	uidInt, _ := strconv.ParseInt(param.Uid, 10, 64)
	rotateIdArr := strings.Split(param.RotateId, "_")
	if len(rotateIdArr) > 1 {
		rotationType, _ := strconv.ParseInt(rotateIdArr[0], 10, 64)
		rotateIdInt, _ := strconv.ParseInt(rotateIdArr[1], 10, 64)
		switch rotationType {
		case PromoRotationKyc: // kyc通过送免费旋转
			promoBonus, err = rotationKycAddBonus(param, uidInt, rotateIdInt, rotationType)
		case PromoRotationTelemarketingBonus: // 电销
			promoBonus, err = rotationTelemarketingAddBonus(param, uidInt, rotateIdInt, rotationType)
		case PromoRotationDepositAndBetBonus: // 每日存款+投注
			promoBonus, err = rotationDailyDepositAddBonus(param, uidInt, rotateIdInt, rotationType)
		case PromoRotationTurntableBonus: // 大转盘
			promoBonus, err = rotationTurntableAddBonus(param, uidInt, rotateIdInt, rotationType)
		case PromoRotationRegKycBonus: // 注册kyc
		case PromoRotationFDepositBonus: // 首存
		case PromoRotationDepositFirstBonus, PromoRotationDepositRestoreBonus, PromoRotationDepositDailyBonus: // 首存阶梯奖励
			promoBonus, err = rotationDepositAddBonus(param, uidInt, rotateIdInt, rotationType)
		default:
			return 1000, fmt.Errorf("unknown id")
		}

		if err != nil {
			fmt.Println("UserRotateBillCall err ", err, param)
			return 1000, err
		}

		if len(promoBonus.ID) <= 0 {
			fmt.Println("UserRotateBillCall len(promoBonus.ID) <= 0 ", param)
			return 1000, fmt.Errorf("unknown id")
		}

		bonusDec, err = decimal.NewFromString(promoBonus.Bonus)
		if err != nil {
			fmt.Println("UserRotateBillCall decimal.NewFromString(promoBonus.Bonus) ", err, param)
			return 1000, err
		}

		err = b.Transaction(param.Db, func(tx *sql.Tx) error {
			remark := fmt.Sprintf("Pid:%s, 免费旋转礼金 %s ",
				promoBonus.ActivityId, promoBonus.Bonus)
			transArg := TransactionArg{
				Db:       param.Db,
				Tx:       tx,
				Rdb:      param.Red,
				CashType: TransactionPromoBonus,
				BillNo:   promoBonus.ID,
				Amount:   bonusDec,
				Remark:   remark,
			}
			err1 := TransactionAdd(param.M, transArg)
			if err1 != nil {
				fmt.Println("UserRotateBillCall  TransactionAdd err ", err1)
				return err1
			}
			promoBonus.Remark = fmt.Sprintf(`{"bill_no":%s,"note":"免费旋转奖励"}`, param.BillNoHash)
			promoBonus.ReviewName = "system"
			promoBonus.CreatedName = param.PlatformName
			params := BonusFd{
				Db:       param.Db,
				Red:      param.Red,
				Tx:       tx,
				Turnover: MembersTurnoverDb{},
				Bonus:    promoBonus,
			}
			return BonusWithTurnoverAdd(params)
		})

		if err != nil {
			fmt.Println("UserRotateBillCall Transaction ", err, param)
			return 1000, err
		}

		return
	}

	return
}

func rotationTurntableAddBonus(param UserRotateBillFd, uid int64, rotateId int64, promoTy int64) (bonus PromoBonusDb, err error) {

	var (
		data    PromoTurntableRewardRecordDb
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rotateId),
		}
		t = b.Table(param.Db, "fb_promo_turntable_reward_record")
	)

	_, err = t.Where(conds...).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("rotationTurntableAddBonus rotateId ", rotateId, "uid ", uid, " err ", err)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	bonus = PromoBonusDb{
		ID:          SfGenId(),
		Uid:         data.Uid,            // 用户ID
		Username:    data.Username,       // 用户名
		ParentUid:   data.ParentUid,      // 上级UID
		ParentName:  data.ParentName,     // 上级用户名
		ActivityId:  data.Pid,            // 活动ID
		CashType:    promoTy,             // 活动类型：大转盘
		Bonus:       param.NetAmount,     // 奖金金额
		Multiple:    "0",                 // 打码倍数
		CreatedAt:   curTime.UnixMilli(), // 创建时间
		UpdatedAt:   curTime.UnixMilli(), // 创建时间
		ReviewState: 2,                   // 审核状态
		ReviewAt:    curTime.UnixMilli(), // 审核时间
		ReviewUid:   "0",                 // 审核人uid
	}

	return
}

func rotationDepositAddBonus(param UserRotateBillFd, uid int64, rotateId int64, promoTy int64) (bonus PromoBonusDb, err error) {

	var (
		data    PromoTurntableRewardRecordDb
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rotateId),
		}
		t = b.Table(param.Db, "fb_promo_deposit_tiered")
	)

	_, err = t.Where(conds...).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("rotationDepositAddBonus rotateId ", rotateId, "uid ", uid, " err ", err)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	bonus = PromoBonusDb{
		ID:          SfGenId(),
		Uid:         data.Uid,            // 用户ID
		Username:    data.Username,       // 用户名
		ParentUid:   data.ParentUid,      // 上级UID
		ParentName:  data.ParentName,     // 上级用户名
		ActivityId:  data.Pid,            // 活动ID
		CashType:    promoTy,             // 活动类型：大转盘
		Bonus:       param.NetAmount,     // 奖金金额
		Multiple:    "0",                 // 打码倍数
		CreatedAt:   curTime.UnixMilli(), // 创建时间
		UpdatedAt:   curTime.UnixMilli(), // 创建时间
		ReviewState: 2,                   // 审核状态
		ReviewAt:    curTime.UnixMilli(), // 审核时间
		ReviewUid:   "0",                 // 审核人uid
	}

	return
}

func rotationDailyDepositAddBonus(param UserRotateBillFd, uid int64, rotateId int64, promoTy int64) (bonus PromoBonusDb, err error) {

	var (
		data    PromoRotateDailyDeposit
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rotateId),
		}
		t = b.Table(param.Db, "fb_promo_rotate_daily_deposit")
	)

	_, err = t.Where(conds...).Limit(1).Select(&data)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("rotationDailyDepositAddBonus ", uid, err)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	bonus = PromoBonusDb{
		ID:          SfGenId(),
		Uid:         data.Uid,            // 用户ID
		Username:    data.Username,       // 用户名
		ParentUid:   data.ParentUid,      // 上级UID
		ParentName:  data.ParentName,     // 上级用户名
		ActivityId:  data.Pid,            // 活动ID
		CashType:    promoTy,             // 活动类型：大转盘
		Bonus:       param.NetAmount,     // 奖金金额
		Multiple:    "0",                 // 打码倍数
		CreatedAt:   curTime.UnixMilli(), // 创建时间
		UpdatedAt:   curTime.UnixMilli(), // 创建时间
		ReviewState: 2,                   // 审核状态
		ReviewAt:    curTime.UnixMilli(), // 审核时间
		ReviewUid:   "0",                 // 审核人uid
	}

	return
}

func rotationTelemarketingAddBonus(param UserRotateBillFd, uid int64, rotateId int64, promoTy int64) (bonus PromoBonusDb, err error) {

	var (
		data    PromoRotateTelemarketing
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rotateId),
		}
		t = b.Table(param.Db, "fb_promo_rotate_telemarketing")
	)

	_, err = t.Where(conds...).Limit(1).Select(&data)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("rotationTelemarketingAddBonus 电销扣减 fb_promo_rotate_telemarketing ", uid, err)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	bonus = PromoBonusDb{
		ID:          SfGenId(),
		Uid:         data.Uid,            // 用户ID
		Username:    data.Username,       // 用户名
		ParentUid:   data.ParentUid,      // 上级UID
		ParentName:  data.ParentName,     // 上级用户名
		ActivityId:  data.Pid,            // 活动ID
		CashType:    promoTy,             // 活动类型：大转盘
		Bonus:       param.NetAmount,     // 奖金金额
		Multiple:    "0",                 // 打码倍数
		CreatedAt:   curTime.UnixMilli(), // 创建时间
		UpdatedAt:   curTime.UnixMilli(), // 创建时间
		ReviewState: 2,                   // 审核状态
		ReviewAt:    curTime.UnixMilli(), // 审核时间
		ReviewUid:   "0",                 // 审核人uid
	}

	return
}

func rotationKycAddBonus(param UserRotateBillFd, uid int64, rotateId int64, promoTy int64) (bonus PromoBonusDb, err error) {

	var (
		data    PromoRotateKyc
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rotateId),
		}
		t = b.Table(param.Db, "fb_promo_rotate_kyc")
	)

	_, err = t.Where(conds...).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("rotationKycAddBonus kyc扣减 fb_promo_rotate_kyc ", uid, err)
		return
	}

	if len(data.Id) <= 0 {
		return
	}

	bonus = PromoBonusDb{
		ID:          SfGenId(),
		Uid:         data.Uid,            // 用户ID
		Username:    data.Username,       // 用户名
		ParentUid:   data.ParentUid,      // 上级UID
		ParentName:  data.ParentName,     // 上级用户名
		ActivityId:  data.Pid,            // 活动ID
		CashType:    promoTy,             // 活动类型：大转盘
		Bonus:       param.NetAmount,     // 奖金金额
		Multiple:    "0",                 // 打码倍数
		CreatedAt:   curTime.UnixMilli(), // 创建时间
		UpdatedAt:   curTime.UnixMilli(), // 创建时间
		ReviewState: 2,                   // 审核状态
		ReviewAt:    curTime.UnixMilli(), // 审核时间
		ReviewUid:   "0",                 // 审核人uid
	}

	return
}
