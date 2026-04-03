package modules

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
)

var (
	ErrTurnoverConcurrent   = errors.New("turnover concurrent update conflict")
	ErrTurnoverInsufficient = errors.New("turnover insufficient")
)

// MembersTurnoverDb 会员流水记录表
type MembersTurnoverDb struct {
	ID          string `json:"id" borm:"id" db:"id"`
	Uid         string `json:"uid" borm:"uid" db:"uid"`                            // 用户ID
	Username    string `json:"username" borm:"username" db:"username"`             // 用户名
	Phone       string `json:"phone" borm:"phone" db:"phone"`                      // 手机号
	ParentUid   string `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`       // 上级UID
	ParentName  string `json:"parent_name" borm:"parent_name" db:"parent_name"`    // 上级用户名
	Ty          int64  `json:"ty" borm:"ty" db:"ty"`                               // 流水类型 1后台上分 2活动彩金
	Pid         string `json:"pid" borm:"pid" db:"pid"`                            // 活动ID(仅活动彩金使用)
	Pname       string `json:"pname" borm:"pname" db:"pname"`                      // 活动名(仅活动彩金使用)
	Bonus       string `json:"bonus" borm:"bonus" db:"bonus"`                      // 奖金金额
	Locked      string `json:"locked" borm:"locked" db:"locked"`                   // 锁定奖金金额
	Multiple    string `json:"multiple" borm:"multiple" db:"multiple"`             // 打码倍数
	Turnover    string `json:"turnover" borm:"turnover" db:"turnover"`             // 流水金额
	Finished    string `json:"finished" borm:"finished" db:"finished"`             // 已完成流水金额
	State       int64  `json:"state" borm:"state" db:"state"`                      // 状态 1:未完成 2:已完成
	Plats       string `json:"plats" borm:"plats" db:"plats"`                      // 计算流水场馆列表
	CreatedAt   int64  `json:"created_at" borm:"created_at" db:"created_at"`       // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`       // 更新时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid" db:"updated_uid"`    // 更新人id
	UpdatedName string `json:"updated_name" borm:"updated_name" db:"updated_name"` // 更新人名
	Remark      string `json:"remark" borm:"remark" db:"remark"`                   // 备注
	BillNo      string `json:"bill_no" borm:"bill_no" db:"bill_no"`                // bill_no
	CreatedName string `json:"created_name" borm:"created_name" db:"created_name"` // 创建人
}

// 计算流水场馆列表
type TurnoverPlat struct {
	VenueId   string   `json:"venue_id"`   // 场馆id
	Name      string   `json:"name"`       // 场馆名
	GameCodes []string `json:"game_codes"` // 场馆下的游戏编号
}

type TurnoverArg struct {
	Tx          *sql.Tx
	BillNo      string
	Pid         string
	PName       string
	Amount      decimal.Decimal
	Locked      decimal.Decimal
	Multiple    decimal.Decimal
	Turnover    decimal.Decimal
	Finished    decimal.Decimal
	Plats       string
	Ty          int64 // 流水类型 1后台上分 2活动彩金 3x 4风控调整
	CreatedName string
	UpdatedName string
	Remark      string
	NowMs       int64
}

type BlockData struct {
	Uid    string `json:"uid" borm:"uid" db:"uid"`
	Locked string `json:"locked" borm:"sum(locked) AS locked" db:"sum(locked) AS locked"`
}

func TurnoverAdd(mb Member, arg TurnoverArg) error {

	if arg.Tx == nil {
		return errors.New("tx is nil")
	}

	plats := arg.Plats
	if plats == "" {
		plats = "[]"
	}

	if arg.Locked.IsZero() {
		arg.Locked = arg.Amount
		arg.Locked = arg.Amount.Mul(arg.Multiple)
	}

	if arg.Turnover.IsZero() {
		arg.Turnover = arg.Amount.Mul(arg.Multiple)
	}

	if arg.CreatedName == "" {
		arg.CreatedName = "system"
	}

	turnover := MembersTurnoverDb{
		ID:          helper.GenId(),
		Uid:         mb.Uid,                            // 用户ID
		Username:    mb.Username,                       // 用户名
		Phone:       mb.Phone,                          //手机号
		ParentUid:   mb.ParentUid,                      // 上级UID
		ParentName:  mb.ParentName,                     // 上级用户名
		BillNo:      arg.BillNo,                        // 来源单号
		Pid:         arg.Pid,                           //上分id
		Bonus:       arg.Amount.String(),               // 奖金金额
		Locked:      arg.Locked.Truncate(2).String(),   // 锁定流水
		Multiple:    arg.Multiple.String(),             // 打码倍数
		Turnover:    arg.Turnover.Truncate(2).String(), // 所需流水
		Finished:    arg.Finished.String(),             // 已完成流水
		State:       1,                                 // 状态 1:未完成 2:已完成 3清零
		Plats:       plats,                             // 限定场馆
		CreatedAt:   time.Now().UnixMilli(),            // 创建时间
		Ty:          arg.Ty,                            // 流水类型 1后台上分 2活动彩金
		Pname:       arg.PName,                         // 活动名
		UpdatedUid:  "0",
		UpdatedName: arg.UpdatedName,
		CreatedName: arg.CreatedName,
		Remark:      arg.Remark,
	}

	_, err := b.Table(arg.Tx, "fb_members_turnover").Insert(&turnover)
	return err
}

// TurnoverSubDetail 扣减订单详情
type TurnoverSubDetail struct {
	ID          string          `json:"id"`           // 流水记录ID
	BillNo      string          `json:"bill_no"`      // 关联订单号
	Turnover    decimal.Decimal `json:"turnover"`     // 所需流水
	OldFinished decimal.Decimal `json:"old_finished"` // 扣减前已完成
	NewFinished decimal.Decimal `json:"new_finished"` // 扣减后已完成
	Deducted    decimal.Decimal `json:"deducted"`     // 本次扣减金额
	IsCompleted bool            `json:"is_completed"` // 是否已完成
}

type TurnoverSubResult struct {
	Requested decimal.Decimal
	Deducted  decimal.Decimal
	Remaining decimal.Decimal
	Affected  int
	Completed int
	Details   []TurnoverSubDetail // 扣减订单详情列表
}

func TurnoverSub(mb Member, arg TurnoverArg) (TurnoverSubResult, error) {
	var res TurnoverSubResult
	res.Requested = arg.Amount

	if arg.Tx == nil {
		return res, errors.New("tx is nil")
	}
	if mb.Uid == "" {
		return res, errors.New("uid is empty")
	}
	if arg.Amount.LessThanOrEqual(decimal.Zero) {
		return res, nil
	}

	uidInt, err := strconv.ParseInt(mb.Uid, 10, 64)
	if err != nil || uidInt <= 0 {
		return res, fmt.Errorf("invalid uid: %s", mb.Uid)
	}

	nowMs := arg.NowMs
	if nowMs <= 0 {
		nowMs = time.Now().UnixMilli()
	}

	// 取出当前所有“未完成(state=1)”流水单，按最早创建优先扣减
	var rows []MembersTurnoverDb
	_, err = b.Table(arg.Tx, "fb_members_turnover").
		Fields("id", "bill_no", "uid", "turnover", "finished", "locked", "state", "created_at").
		Where(b.Eq("uid", uidInt), b.Eq("state", 1)).
		OrderBy("created_at ASC, id ASC").
		Select(&rows)
	if err != nil {
		return res, err
	}

	// 先计算总可扣减金额，检查是否满足扣减要求
	totalAvailable := decimal.Zero
	for _, r := range rows {
		turnoverDec, parseErr := decimal.NewFromString(r.Turnover)
		if parseErr != nil {
			continue
		}
		finishedStr := r.Finished
		if finishedStr == "" {
			finishedStr = "0"
		}
		finishedDec, _ := decimal.NewFromString(finishedStr)
		remain := turnoverDec.Sub(finishedDec)
		if remain.GreaterThan(decimal.Zero) {
			totalAvailable = totalAvailable.Add(remain)
		}
	}

	// 可扣减金额不足时直接返回错误
	if totalAvailable.LessThan(arg.Amount) {
		res.Remaining = arg.Amount.Sub(totalAvailable)
		return res, ErrTurnoverInsufficient
	}

	// left: 本次还需要扣减的剩余金额（扣减目标是把 finished 往上加）
	left := arg.Amount
	deducted := decimal.Zero
	res.Details = make([]TurnoverSubDetail, 0)

	for _, r := range rows {
		if left.LessThanOrEqual(decimal.Zero) {
			break
		}

		turnoverDec, err := decimal.NewFromString(r.Turnover)
		if err != nil {
			return res, fmt.Errorf("invalid turnover value, id=%s: %w", r.ID, err)
		}

		finishedStr := r.Finished
		if finishedStr == "" {
			finishedStr = "0"
		}
		finishedDec, err := decimal.NewFromString(finishedStr)
		if err != nil {
			return res, fmt.Errorf("invalid finished value, id=%s: %w", r.ID, err)
		}

		lockedStr := r.Locked
		if lockedStr == "" {
			lockedStr = "0"
		}
		lockedDec, err := decimal.NewFromString(lockedStr)
		if err != nil {
			return res, fmt.Errorf("invalid locked value, id=%s: %w", r.ID, err)
		}

		remain := turnoverDec.Sub(finishedDec)
		if remain.LessThanOrEqual(decimal.Zero) {
			continue
		}

		// 本条最多只能扣到 remain；整体最多扣到 left
		use := minDecimal(remain, left)
		newFinished := finishedDec.Add(use)
		isCompleted := newFinished.Cmp(turnoverDec) >= 0

		// 计算新的locked值：按比例减少或直接减少扣减金额
		// locked随finished增加而减少，当完成时locked归零
		newLocked := lockedDec.Sub(use)
		if newLocked.LessThan(decimal.Zero) || isCompleted {
			newLocked = decimal.Zero
		}

		// 更新 finished 和 locked（以及必要时更新 state=2），并写入操作人/时间/备注
		up := b.V{
			"finished":     newFinished.Truncate(2).StringFixed(2),
			"locked":       newLocked.Truncate(2).StringFixed(2),
			"updated_at":   nowMs,
			"updated_uid":  mb.Uid,
			"updated_name": arg.UpdatedName,
		}
		if arg.Remark != "" {
			up["remark"] = arg.Remark
		}
		if isCompleted {
			up["state"] = 2
		}

		// finished 必须等于读取时的旧值，避免并发重复扣减
		affected, err := b.Table(arg.Tx, "fb_members_turnover").
			Where(b.Eq("id", r.ID), b.Eq("state", 1), b.Eq("finished", finishedStr)).
			Update(up)
		if err != nil {
			return res, err
		}
		if affected == 0 {
			return res, ErrTurnoverConcurrent
		}

		// 记录扣减详情
		res.Details = append(res.Details, TurnoverSubDetail{
			ID:          r.ID,
			BillNo:      r.BillNo,
			Turnover:    turnoverDec,
			OldFinished: finishedDec,
			NewFinished: newFinished,
			Deducted:    use,
			IsCompleted: isCompleted,
		})

		res.Affected++
		if isCompleted {
			res.Completed++
		}
		deducted = deducted.Add(use)
		left = left.Sub(use)
	}

	res.Deducted = deducted
	res.Remaining = left

	return res, nil
}

func minDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

func GetMemberTurnoverFromUids(db *sql.DB, uids []int64) (map[string]string, error) {

	var (
		blockData []BlockData
		uidBlock  = make(map[string]string)
	)
	_, err := b.Table(db, "fb_members_turnover").Debug().Where(b.In("uid", uids), b.Eq("state", 1)).GroupBy("uid").Select(&blockData)
	if err != nil {
		fmt.Println("++ member fb_members_turnover err", err)
		return uidBlock, err
	}
	if len(blockData) > 0 {
		for _, v := range blockData {
			uidBlock[v.Uid] = v.Locked
		}
	}

	return uidBlock, nil
}
