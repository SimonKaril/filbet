package utils

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
)

var (
	BTIReserveStepReserve        = "reserve"
	BTIReserveStepDebit          = "debitreserve"
	BTIReserveStepCancel         = "cancelreserve"
	BTIReserveStepCommit         = "commitreserve"
	BTIReserveStepDebitCustomer  = "debitcustomer"
	BTIReserveStepCreditCustomer = "creditcustomer"
)

// SportsReserveRecord 对应表 fb_sports_reserves（父单 selection 相关字段为空；子单写满）。
type SportsReserveRecord struct {
	BillNoHash      uint64 `json:"bill_no_hash" borm:"bill_no_hash" db:"bill_no_hash"`
	BillNo          string `json:"bill_no" borm:"bill_no" db:"bill_no"`
	PlatformBillNo  string `json:"platform_bill_no" borm:"platform_bill_no" db:"platform_bill_no"`
	PlatformName    string `json:"platform_name" borm:"platform_name" db:"platform_name"`
	PlayerName      string `json:"player_name" borm:"player_name" db:"player_name"`
	Uid             string `json:"uid" borm:"uid" db:"uid"`
	Phone           string `json:"phone" borm:"phone" db:"phone"`
	ReqID           string `json:"req_id" borm:"req_id" db:"req_id"`
	CustID          string `json:"cust_id" borm:"cust_id" db:"cust_id"`
	CustomerID      string `json:"customer_id" borm:"customer_id" db:"customer_id"`
	AgentID         string `json:"agent_id" borm:"agent_id" db:"agent_id"`
	Step            string `json:"step" borm:"step" db:"step"`
	Amount          string `json:"amount" borm:"amount" db:"amount"`
	Balance         string `json:"balance" borm:"balance" db:"balance"`
	TrxID           string `json:"trx_id" borm:"trx_id" db:"trx_id"`
	QReq            string `json:"q_req" borm:"q_req" db:"q_req"`
	XmlReq          string `json:"xml_req" borm:"xml_req" db:"xml_req"`
	CreatedAt       int64  `json:"created_at" borm:"created_at" db:"created_at"`
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`
	SelectionID     string `json:"selection_id" borm:"selection_id" db:"selection_id"`
	SelectionBody   string `json:"selection_body" borm:"selection_body" db:"selection_body"`
	SelectionStatus string `json:"selection_status" borm:"selection_status" db:"selection_status"`
	SelectionSeq    string `json:"selection_seq" borm:"selection_seq" db:"selection_seq"`
}

// SportsReserveLineInput 子单行（由 platform 解析 XML Lines 后传入）。
type SportsReserveLineInput struct {
	SelectionID     string
	SelectionBody   string
	SelectionStatus string
	SelectionSeq    string
	Amount          string
	Step            string
}

const (
	sportsReserveTable = "fb_sports_reserves"

	SportsReserveStepReserve        = "reserve"
	SportsReserveStepDebit          = "debitreserve"
	SportsReserveStepCancel         = "cancelreserve"
	SportsReserveStepCommit         = "commitreserve"
	SportsReserveStepDebitCustomer  = "debitcustomer"
	SportsReserveStepCreditCustomer = "creditcustomer"
)

type SportsReserveProcessSummary struct {
	ReserveRecord *SportsReserveRecord
	DebitTotal    decimal.Decimal
	DebitCount    int64
	HasCancel     bool
	HasCommit     bool
}

func sportsReserveNormalize(record *SportsReserveRecord) {
	record.Uid = strings.TrimSpace(record.Uid)
	record.BillNo = strings.TrimSpace(record.BillNo)
	record.PlatformBillNo = strings.TrimSpace(record.PlatformBillNo)
	record.Step = strings.TrimSpace(strings.ToLower(record.Step))
	record.ReqID = strings.TrimSpace(record.ReqID)
	record.CustID = strings.TrimSpace(record.CustID)
	record.CustomerID = strings.TrimSpace(record.CustomerID)
	record.AgentID = strings.TrimSpace(record.AgentID)
	record.PlatformName = strings.TrimSpace(record.PlatformName)
	record.PlayerName = strings.TrimSpace(record.PlayerName)
	record.Phone = strings.TrimSpace(record.Phone)
	record.TrxID = strings.TrimSpace(record.TrxID)
	record.Amount = strings.TrimSpace(record.Amount)
	record.Balance = strings.TrimSpace(record.Balance)
}

// SportsReserveInsertParent 仅写入一条主单（selection_* 清空）。
func SportsReserveInsertParent(parent SportsReserveRecord) error {
	sportsReserveNormalize(&parent)
	if parent.Step == "" || parent.Uid == "" {
		return errors.New("param error")
	}
	now := time.Now().UnixMilli()
	if parent.CreatedAt <= 0 {
		parent.CreatedAt = now
	}
	if parent.UpdatedAt <= 0 {
		parent.UpdatedAt = parent.CreatedAt
	}

	parent.SelectionID = ""
	parent.SelectionBody = "{}"
	parent.SelectionStatus = ""
	parent.SelectionSeq = ""

	_, err := b.Table(MerchantDB, sportsReserveTable).Debug().Insert(&parent)
	return err
}

// SportsReserveInsertLines 批量写入子单行（每行 selection_* 必填）。
// parent 提供公共字段（uid/step/bill_no 等），子单在此基础上填充 selection 信息。
func SportsReserveInsertLines(parent SportsReserveRecord, lines []SportsReserveLineInput) error {
	sportsReserveNormalize(&parent)
	if parent.Step == "" || parent.Uid == "" {
		return errors.New("param error")
	}
	now := time.Now().UnixMilli()
	if parent.CreatedAt <= 0 {
		parent.CreatedAt = now
	}
	if parent.UpdatedAt <= 0 {
		parent.UpdatedAt = parent.CreatedAt
	}

	for _, ln := range lines {
		selID := strings.TrimSpace(ln.SelectionID)
		if selID == "" {
			continue
		}
		child := parent
		child.SelectionID = selID
		child.SelectionBody = strings.TrimSpace(ln.SelectionBody)
		child.SelectionStatus = strings.TrimSpace(ln.SelectionStatus)
		child.SelectionSeq = strings.TrimSpace(ln.SelectionSeq)
		if strings.TrimSpace(ln.Amount) != "" {
			child.Amount = strings.TrimSpace(ln.Amount)
		}
		if _, err := b.Table(MerchantDB, sportsReserveTable).Debug().Insert(&child); err != nil {
			return err
		}
	}
	return nil
}

// SportsReserveUpdateLines 按 bill_no_hash + selection_id 更新已有子单行的 selection 信息。
// parent 提供公共字段用于计算 bill_no_hash，lines 中的 SelectionID 不能为空。
func SportsReserveUpdateLines(parent SportsReserveRecord, billNoHash uint64, lines []SportsReserveLineInput) error {
	sportsReserveNormalize(&parent)
	if parent.Step == "" || parent.Uid == "" {
		return errors.New("param error")
	}
	now := time.Now().UnixMilli()

	for _, ln := range lines {
		selID := strings.TrimSpace(ln.SelectionID)
		if selID == "" {
			continue
		}

		updates := b.V{
			"selection_body":   strings.TrimSpace(ln.SelectionBody),
			"selection_status": strings.TrimSpace(ln.SelectionStatus),
			"selection_seq":    strings.TrimSpace(ln.SelectionSeq),
			"updated_at":       now,
			"step":             strings.TrimSpace(ln.Step),
		}
		if strings.TrimSpace(ln.Amount) != "" {
			updates["amount"] = strings.TrimSpace(ln.Amount)
		}

		t := b.Table(MerchantDB, sportsReserveTable).Debug()
		if _, err := t.Where(b.Eq("bill_no_hash", billNoHash), b.Eq("selection_id", selID)).Update(updates); err != nil {
			return err
		}
	}
	return nil
}

// 重复判断只是用于（父单）
func SportsReserveExistsByReqId(uid, billNo, platformBillNo, reqID string) (*SportsReserveRecord, error) {
	var record SportsReserveRecord
	rid := strings.TrimSpace(reqID)

	t := b.Table(MerchantDB, sportsReserveTable).Debug()
	n, err := t.Where(
		b.Eq("uid", strings.TrimSpace(uid)),
		b.Or(
			b.Eq("bill_no", strings.TrimSpace(billNo)),
			b.Eq("platform_bill_no", strings.TrimSpace(platformBillNo)),
		),
		b.Or(
			b.Eq("req_id", rid),
			b.Eq("trx_id", rid),
		),
		b.Eq("selection_id", ""),
	).
		OrderBy("created_at desc").
		Limit(1).MasterSelect(&record)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}
	return &record, nil
}

func SportsReserveSumDebitAmount(uid, reserveID string) (decimal.Decimal, error) {
	var totalRaw sql.NullString
	err := MerchantDB.QueryRow(
		"SELECT IFNULL(SUM(CAST(amount AS DECIMAL(20,8))), 0) FROM "+sportsReserveTable+" WHERE uid=? AND bill_no=? AND step=?",
		strings.TrimSpace(uid),
		strings.TrimSpace(reserveID),
		BTIReserveStepDebit,
	).Scan(&totalRaw)
	if err != nil {
		return decimal.Zero, err
	}

	if !totalRaw.Valid || strings.TrimSpace(totalRaw.String) == "" {
		return decimal.Zero, nil
	}

	total, parseErr := decimal.NewFromString(strings.TrimSpace(totalRaw.String))
	if parseErr != nil {
		return decimal.Zero, parseErr
	}
	return total, nil
}

// 查询某一步step是否存在（父单），返回完整记录
func SportsReserveExistsByStep(uid, billNo, step string) (*SportsReserveRecord, error) {
	record := SportsReserveRecord{}

	t := b.Table(MerchantDB, sportsReserveTable).Debug()
	n, err := t.Where(
		b.Eq("uid", strings.TrimSpace(uid)),
		b.Eq("bill_no", strings.TrimSpace(billNo)),
		b.Eq("step", strings.TrimSpace(strings.ToLower(step))),
		b.Eq("selection_id", ""),
	).
		OrderBy("created_at desc").
		Limit(1).MasterSelect(&record)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}
	return &record, nil
}

// 查询某一步step是否存在（父单），返回完整记录
func SportsReserveExistsByStepAndReqId(uid, billNo, step, reqID string) (*SportsReserveRecord, error) {
	record := SportsReserveRecord{}

	t := b.Table(MerchantDB, sportsReserveTable).Debug()
	n, err := t.Where(
		b.Eq("uid", strings.TrimSpace(uid)),
		b.Eq("bill_no", strings.TrimSpace(billNo)),
		b.Eq("step", strings.TrimSpace(strings.ToLower(step))),
		b.Eq("selection_id", ""),
		b.Eq("req_id", strings.TrimSpace(reqID)),
	).
		OrderBy("created_at desc").
		Limit(1).MasterSelect(&record)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}
	return &record, nil
}

func BTIReserveRecordGetProcessSummary(uid, reserveID string) (SportsReserveProcessSummary, error) {
	summary := SportsReserveProcessSummary{
		DebitTotal: decimal.Zero,
	}

	reserveRecord, err := SportsReserveExistsByStep(uid, reserveID, SportsReserveStepReserve)
	if err != nil {
		return summary, err
	}
	summary.ReserveRecord = reserveRecord

	if summary.DebitTotal, err = SportsReserveSumDebitAmount(uid, reserveID); err != nil {
		return summary, err
	}

	var (
		debitCount int64
	)
	err = MerchantDB.QueryRow(
		"SELECT COUNT(1) FROM "+sportsReserveTable+" WHERE uid=? AND bill_no=? AND step=? AND IFNULL(selection_id,'')=''",
		strings.TrimSpace(uid),
		strings.TrimSpace(reserveID),
		SportsReserveStepDebit,
	).Scan(&debitCount)
	if err != nil {
		return summary, err
	}
	summary.DebitCount = debitCount

	hasCancel, err := SportsReserveExistsByStep(uid, reserveID, SportsReserveStepCancel)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return summary, err
	}
	summary.HasCancel = hasCancel != nil

	hasCommit, err := SportsReserveExistsByStep(uid, reserveID, SportsReserveStepCommit)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return summary, err
	}
	summary.HasCommit = hasCommit != nil
	return summary, nil
}

// SportsReserveHasNonOpenedLine 检查某个父单 billNoHash 下是否存在 selection_id != ” 且 selection_status 非 Opened 的子单行。
func SportsReserveHasNonOpenedLine(billNoHash uint64) (bool, error) {
	var h uint64
	t := b.Table(MerchantDB, sportsReserveTable).Debug()
	n, err := t.Fields("bill_no_hash").
		Where(
			b.Eq("bill_no_hash", billNoHash),
			b.Neq("selection_id", ""),
			b.Eq("selection_status", "Opened"),
		).
		Limit(1).
		MasterSelect(&h)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// SportsReserveSumLineAmount 查询某个父单下所有子单，按 step 计算总派彩。
// creditcustomer 的 amount 累加，debitcustomer 的 amount 累减。
func SportsReserveSumCreditCustomerAmount(billNoHash uint64, platformBillNo string) (decimal.Decimal, error) {
	var lines []SportsReserveRecord
	t := b.Table(MerchantDB, sportsReserveTable).Debug()
	_, err := t.Where(
		b.Eq("bill_no_hash", billNoHash),
		b.Eq("platform_bill_no", strings.TrimSpace(platformBillNo)),
		b.Eq("selection_id", ""),
		b.Eq("step", BTIReserveStepCreditCustomer),
	).MasterSelect(&lines)
	if err != nil {
		return decimal.Zero, err
	}

	total := decimal.Zero
	for _, ln := range lines {
		amt, parseErr := decimal.NewFromString(strings.TrimSpace(ln.Amount))
		if parseErr != nil {
			continue
		}
		switch strings.TrimSpace(strings.ToLower(ln.Step)) {
		// case BTIReserveStepDebitCustomer:
		// 	total = total.Sub(amt.Abs())
		case BTIReserveStepCreditCustomer:
			total = total.Add(amt.Abs())
		default:
			total = total.Add(amt.Abs())
		}
	}
	return total, nil
}
