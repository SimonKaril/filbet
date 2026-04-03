package modules

// ReportVenue 厂商业绩报表
type ReportVenue struct {
	ID           string `json:"id" borm:"id"`
	Day          int64  `json:"day" borm:"day"`                       //数据日期
	VenueId      string `json:"venue_id" borm:"venue_id"`             //厂商id
	VenueName    string `json:"venue_name" borm:"venue_name"`         //厂商名称
	Active       int    `json:"active" borm:"active"`                 //活跃人数(有效)
	Bets         int    `json:"bets" borm:"bets"`                     //总注单数
	BetAmount    string `json:"bet_amount" borm:"bet_amount"`         //有效投注额(有效)
	AvgBetAmount string `json:"avg_bet_amount" borm:"avg_bet_amount"` //笔均注单额(有效)
	Ggr          string `json:"ggr" borm:"ggr"`                       //GGR指标
	Rate         string `json:"rate" borm:"rate"`                     //杀率
	CreatedAt    int64  `json:"created_at" borm:"created_at"`         //创建时间
	PlatformId   string `json:"platform_id" borm:"platform_id"`       //平台id
	PlatformName string `json:"platform_name" borm:"platform_name"`   //平台名称
	PayableFee   string `json:"payable_fee" borm:"payable_fee"`       //应付费用
	SettleAmount string `json:"settle_amount" borm:"settle_amount"`
}
