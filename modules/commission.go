package modules

type Commission struct {
	ID                  string `borm:"id" json:"id"`
	SettleBeginDate     int    `borm:"settle_begin_date" json:"settle_begin_date"`
	SettleEndDate       int    `borm:"settle_end_date" json:"settle_end_date"`
	Uid                 string `borm:"uid" json:"uid"`
	Username            string `borm:"username" json:"username"`                    //用户名
	Phone               string `json:"phone" borm:"phone"`                          //手机号
	ParentUid           string `borm:"parent_uid"  json:"parent_uid"`               //父级代理id
	ParentName          string `borm:"parent_name"  json:"parent_name"`             //父级代理名
	LastRemainingTaxGgr string `borm:"last_remaining_tax_ggr"  json:"last_tax_ggr"` //上月 tax ggr结余
	LastRemainingProfit string `borm:"last_remaining_profit"  json:"last_profit"`   // 上月净盈利结余
	RemainingTaxGgr     string `borm:"remaining_tax_ggr"  json:"remaining_tax_ggr"` //当月tax ggr结余
	RemainingProfit     string `borm:"remaining_profit"  json:"remaining_profit"`   //当月净盈利结余
	Ggr                 string `borm:"ggr"  json:"ggr"`
	TaxGgr              string `borm:"tax_ggr"  json:"tax_ggr"`
	Profit              string `borm:"profit"  json:"profit"`
	Active              int    `borm:"active"  json:"active"`
	Rebate              string `borm:"rebate"  json:"rebate"`
	State               int    `borm:"state"  json:"state"` // 状态 0 1 佣金当月不达标 2 待审核 3 审核通过 4审核拒绝
	Tax                 string `borm:"tax"  json:"tax"`
	VenueFee            string `borm:"venue_fee"  json:"venue_fee"`
	Bonus               string `borm:"bonus"  json:"bonus"`
	Adjust              string `borm:"adjust"  json:"adjust"`
	Amount              string `borm:"amount"  json:"amount"` //应发金额
	Percent             string `borm:"percent"  json:"percent"`
	Desc                string `borm:"desc"  json:"desc"`
	CreatedAt           int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt           int64  `json:"updated_at" borm:"updated_at"` // 修改时间
	AuditAt             int64  `json:"audit_at" borm:"audit_at"`     // 审核时间
	AuditId             int64  `json:"audit_id" borm:"audit_id"`     // 修改时间
	AuditName           string `json:"audit_name" borm:"audit_name"`
	SettingDetail       string `json:"setting_detail" borm:"setting_detail"`
	SettleType          int    `json:"settle_type" borm:"settle_type"`      // 结算周期 1 周结 2 月结
	AccType             int    `json:"acc_type" borm:"acc_type"`            //累计类型 1 净盈利累计 2 净盈利不累计
	ActualAmount        string `borm:"actual_amount"  json:"actual_amount"` //实发金额
	AdjustReason        string `borm:"adjust_reason"  json:"adjust_reason"` //校正原因
	RejectType          int    `borm:"reject_type"  json:"reject_type"`     //拒绝类型 1 活跃用户不达标 2 GGR不达标 3 疑似作弊行为 4 其他
}

type CommissionDetail struct {
	ID              string `borm:"id" json:"id"`
	CommissionId    string `borm:"commission_id" json:"commission_id"`
	SettleBeginDate int    `borm:"settle_begin_date" json:"settle_begin_date"`
	SettleEndDate   int    `borm:"settle_end_date" json:"settle_end_date"`
	Uid             string `borm:"uid" json:"uid"`
	Username        string `borm:"username" json:"username"`        //用户名
	Phone           string `json:"phone" borm:"phone"`              //手机号
	ParentUid       string `borm:"parent_uid"  json:"parent_uid"`   //父级代理id
	ParentName      string `borm:"parent_name"  json:"parent_name"` //父级代理名
	GameClass       string `borm:"game_class"  json:"game_class"`   //游戏分类
	VenueId         string `borm:"venue_id"  json:"venue_id"`       //场馆id
	LastGgr         string `borm:"last_ggr"  json:"last_ggr"`       //上月ggr
	CurGgr          string `borm:"cur_ggr"  json:"cur_ggr"`         //当月ggr
	ResultGgr       string `borm:"result_ggr"  json:"result_ggr"`   //当月ggr
	Fee             string `borm:"fee"  json:"fee"`
	Percent         string `borm:"percent"  json:"percent"`
	Ty              int    `borm:"ty"  json:"ty"`                // 类型 1 pagcor税 2 场馆费用
	CreatedAt       int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"` // 修改时间
}

type CommissionMemberActive struct {
	ID              string `borm:"id" json:"id"`
	CommissionId    string `borm:"commission_id" json:"commission_id"`
	SettleBeginDate int    `borm:"settle_begin_date" json:"settle_begin_date"`
	SettleEndDate   int    `borm:"settle_end_date" json:"settle_end_date"`
	Uid             string `borm:"uid" json:"uid"`
	Username        string `borm:"username" json:"username"`        //用户名
	Phone           string `json:"phone" borm:"phone"`              //手机号
	ParentUid       string `borm:"parent_uid"  json:"parent_uid"`   //父级代理id
	ParentName      string `borm:"parent_name"  json:"parent_name"` //父级代理名
	CreatedAt       int64  `json:"created_at" borm:"created_at"`    // 创建时间
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`    // 修改时间
}

type CommissionSetting struct {
	ID          string `borm:"id" json:"id"`
	Level       int    `borm:"level" json:"level"`
	Ggr         int    `borm:"ggr"  json:"ggr"`
	Active      int    `borm:"active"  json:"active"`
	Percent     string `borm:"percent"  json:"percent"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"` // 创建时间
	CreatedName string `json:"created_name" borm:"created_name"`
	CreatedUid  string `json:"created_uid" borm:"created_uid"`
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	Status      int    `json:"status" borm:"status"`             // 状态
	SettleType  int    `json:"settle_type" borm:"settle_type"`   // 结算周期 1 按月 2 按周
}

type CommissionActiveCond struct {
	Bet     int `json:"bet"`
	Deposit int `json:"deposit"`
}

type CommissionSettingDetails struct {
	ActiveCond CommissionActiveCond `json:"active_cond"`
}
