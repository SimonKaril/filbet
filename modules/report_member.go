package modules

// ReportMember 会员报表
type ReportMember struct {
	ID             string `json:"id" borm:"id"`
	Day            int64  `json:"day" borm:"day"` // 日期
	Uid            string `json:"uid" borm:"uid"`
	Phone          string `json:"phone" borm:"phone"`                       // 手机号
	Username       string `json:"username" borm:"username"`                 // 用户名
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount"` // 投注额
	SettleAmount   string `json:"settle_amount" borm:"settle_amount"`       // 派彩额
	Ggr            string `json:"ggr" borm:"ggr"`                           // GGR
	DepositAmount  string `json:"deposit_amount" borm:"deposit_amount"`     // 存款额
	WithdrawAmount string `json:"withdraw_amount" borm:"withdraw_amount"`   // 提款额
	Balance        string `json:"balance,omitempty" borm:"balance"`         // 余额
	Bonus          string `json:"bonus,omitempty" borm:"bonus"`             // 礼金
	AdjustAdd      string `json:"adjust_add,omitempty" borm:"adjust_add"`   // 上分
	AdjustSub      string `json:"adjust_sub,omitempty" borm:"adjust_sub"`   // 下分
	CreatedAt      int64  `json:"created_at" borm:"created_at"`
}

// ReportMemberTotal 会员总报表
type ReportMemberTotal struct {
	Uid            string `json:"uid" borm:"uid"`
	Phone          string `json:"phone" borm:"phone"`                       // 手机号
	Username       string `json:"username" borm:"username"`                 // 用户名
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount"` // 投注额
	SettleAmount   string `json:"settle_amount" borm:"settle_amount"`       // 派彩额
	Ggr            string `json:"ggr" borm:"ggr"`                           // GGR
	DepositAmount  string `json:"deposit_amount" borm:"deposit_amount"`     // 存款额
	WithdrawAmount string `json:"withdraw_amount" borm:"withdraw_amount"`   // 提款额
	CreatedAt      int64  `json:"created_at" borm:"created_at"`
}
