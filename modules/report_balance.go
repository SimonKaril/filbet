package modules

type ReportBalance struct {
	Id           string `borm:"id" json:"id"`                       //id
	Day          int64  `borm:"day" json:"day"`                     //统计日期 yyyy-mm-dd
	Balance      string `borm:"balance" json:"balance"`             //会员总余额
	LastBalance  string `borm:"last_balance" json:"last_balance"`   //昨日总余额
	Difference   string `borm:"difference" json:"difference"`       //总存提差
	Bets         string `borm:"bets" json:"bets"`                   //总投注
	SettleAmount string `borm:"settle_amount" json:"settle_amount"` //总派彩
	Bonus        string `borm:"bonus" json:"bonus"`                 //总礼金发放
	AdjustAdd    string `borm:"adjust_add" json:"adjust_add"`       //总上分
	AdjustSub    string `borm:"adjust_sub" json:"adjust_sub"`       //总下分
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
}
