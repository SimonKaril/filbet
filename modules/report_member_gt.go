package modules

// ReportMemberGt 会员游戏分类日报表
type ReportMemberGt struct {
	ID             string `json:"id" borm:"id"`
	Day            int64  `json:"day" borm:"day"` // 日期
	Gt             int    `json:"gt"  borm:"gt"`  //游戏类型
	Uid            string `json:"uid" borm:"uid"`
	Phone          string `json:"phone" borm:"phone"`                       // 手机号
	Username       string `json:"username" borm:"username"`                 // 用户名
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount"` // 投注额
	SettleAmount   string `json:"settle_amount" borm:"settle_amount"`       // 派彩额
	Ggr            string `json:"ggr" borm:"ggr"`                           // GGR
	CreatedAt      int64  `json:"created_at" borm:"created_at"`
}

// ReportMemberGtTotal 会员游戏分类总报表
type ReportMemberGtTotal struct {
	Uid            string `json:"uid" borm:"uid"`
	Gt             int    `json:"gt"  borm:"gt"`                            //游戏类型
	Phone          string `json:"phone" borm:"phone"`                       // 手机号
	Username       string `json:"username" borm:"username"`                 // 用户名
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount"` // 投注额
	SettleAmount   string `json:"settle_amount" borm:"settle_amount"`       // 派彩额
	Ggr            string `json:"ggr" borm:"ggr"`                           // GGR
	CreatedAt      int64  `json:"created_at" borm:"created_at"`
}
