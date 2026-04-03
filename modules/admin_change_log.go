package modules

import (
	"database/sql"
	"errors"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
)

type OperatorType string

const (
	OperatorTypeDepositMultiple        OperatorType = "deposit_multiple_member"  // 用户充值倍率调整
	OperatorTypeFilbetDepositMultiple  OperatorType = "deposit_multiple_filbet"  // filbet平台配置充值倍率调整
	OperatorTypeFilplayDepositMultiple OperatorType = "deposit_multiple_filplay" // filplay平台配置充值倍率调整
)

type AdminChangeLogDb struct {
	Id            string       `borm:"id" json:"id" db:"id"`                                     // id
	BillNo        string       `borm:"bill_no" json:"bill_no" db:"bill_no"`                      // 单号
	Uid           string       `borm:"uid" json:"uid" db:"uid"`                                  // 前台用户id
	Username      string       `borm:"username" json:"username" db:"username"`                   // 前台用户名
	Phone         string       `borm:"phone" json:"phone" db:"phone"`                            // 前台用户手机号
	OperatorType  OperatorType `borm:"operator_type" json:"operator_type" db:"operator_type"`    // 操作类型
	BeforeContent string       `borm:"before_content" json:"before_content" db:"before_content"` // 修改前内容
	Content       string       `borm:"content" json:"content" db:"content"`                      // 修改内容
	AfterContent  string       `borm:"after_content" json:"after_content" db:"after_content"`    // 修改后内容
	RequestBody   string       `borm:"request_body" json:"request_body" db:"request_body"`       // 请求内容
	Remark        string       `borm:"remark" json:"remark" db:"remark"`                         // 备注
	Device        string       `borm:"device" json:"device" db:"device"`                         // 设备
	OperatorUid   string       `borm:"operator_uid" json:"operator_uid" db:"operator_uid"`       // 执行人ID
	OperatorName  string       `borm:"operator_name" json:"operator_name" db:"operator_name"`    // 执行人
	Ip            string       `borm:"ip" json:"ip" db:"ip"`                                     // ip地址
	CreatedAt     int64        `borm:"created_at" json:"created_at" db:"created_at"`             // 提交时间
	AdminTy       int64        `borm:"admin_ty" json:"admin_ty" db:"admin_ty"`                   // 后台类型
}

const adminChangeLogTable = "fb_admin_change_log"

type AdminChangeLogListFd struct {
	OperatorTypes []OperatorType `json:"operator_types" required:"false"`
	Uid           string         `json:"uid" required:"false"`
	OperatorName  string         `json:"operator_name" required:"false"` // 操作人
	StartTime     int64          `json:"start_time" required:"false"`
	EndTime       int64          `json:"end_time" required:"false"`
	Page          int            `json:"page" required:"false"`
	PageSize      int            `json:"page_size" required:"false"`
}

type AdminChangeLogListResult struct {
	D []AdminChangeLogDb `json:"d"`
	T int64              `json:"t"`
	S int64              `json:"s"`
}

func AdminChangeLogInsert(db *sql.DB, log AdminChangeLogDb) error {
	if db == nil {
		return errors.New("db is nil")
	}
	if log.OperatorType == "" {
		return errors.New("invalid operator type")
	}
	if log.Id == "" {
		log.Id = helper.GenId()
	}
	if log.BillNo == "" {
		log.BillNo = log.Id
	}
	if log.CreatedAt == 0 {
		log.CreatedAt = time.Now().UnixMilli()
	}

	_, err := b.Table(db, adminChangeLogTable).Insert(&log)
	return err
}

func AdminChangeLogList(db *sql.DB, fd AdminChangeLogListFd) (AdminChangeLogListResult, error) {
	res := AdminChangeLogListResult{
		D: []AdminChangeLogDb{},
	}
	if db == nil {
		return res, errors.New("db is nil")
	}

	if fd.Page <= 0 {
		fd.Page = 1
	}
	if fd.PageSize <= 0 || fd.PageSize > 100 {
		fd.PageSize = 20
	}

	var conds []interface{}
	if len(fd.OperatorTypes) > 0 {
		conds = append(conds, b.In("operator_type", fd.OperatorTypes))
	}
	if fd.Uid != "" {
		conds = append(conds, b.Eq("uid", fd.Uid))
	}
	if fd.OperatorName != "" {
		conds = append(conds, b.Eq("operator_name", fd.OperatorName))
	}
	if fd.StartTime > 0 && fd.EndTime > 0 {
		conds = append(conds, b.Between("created_at", fd.StartTime, fd.EndTime))
	} else if fd.StartTime > 0 {
		conds = append(conds, b.Gte("created_at", fd.StartTime))
	} else if fd.EndTime > 0 {
		conds = append(conds, b.Lte("created_at", fd.EndTime))
	}

	var countQuery *b.BormTable
	if len(conds) > 0 {
		countQuery = b.Table(db, adminChangeLogTable).Fields("count(1)").Where(conds...)
	} else {
		countQuery = b.Table(db, adminChangeLogTable).Fields("count(1)")
	}
	_, err := countQuery.Select(&res.T)
	if err != nil {
		return res, err
	}
	if res.T == 0 {
		return res, nil
	}

	offset := (fd.Page - 1) * fd.PageSize
	var listQuery *b.BormTable
	if len(conds) > 0 {
		listQuery = b.Table(db, adminChangeLogTable).Where(conds...).OrderBy("created_at desc").Limit(fd.PageSize, offset)
	} else {
		listQuery = b.Table(db, adminChangeLogTable).OrderBy("created_at desc").Limit(fd.PageSize, offset)
	}
	_, err = listQuery.Select(&res.D)
	if err != nil {
		return res, err
	}

	res.S = int64(len(res.D))
	return res, nil
}
