package modules

// ReportChannel 渠道日报表统计
type ReportChannel struct {
	Id             string `borm:"id" json:"id"`                             //id
	ChannelID      string `borm:"channel_id" json:"channel_id"`             //渠道ID
	ChannelName    string `borm:"channel_name" json:"channel_name"`         //渠道名称
	Day            int64  `borm:"day" json:"day"`                           //统计日期 yyyy-mm-dd
	Clicks         int64  `borm:"clicks" json:"clicks"`                     //点击次数
	ClickPeople    int64  `borm:"click_people" json:"click_people"`         //点击人数
	Regs           int    `borm:"regs" json:"regs"`                         //新增注册
	FirstDeposit   int    `borm:"first_deposit" json:"first_deposit"`       //新增首存
	Bets           int    `borm:"bets" json:"bets"`                         //活跃人数
	BetOrders      int    `borm:"bet_orders" json:"bet_orders"`             //总注单数
	ValidBetAmount string `borm:"valid_bet_amount" json:"valid_bet_amount"` //总有效投注额
	AvgBetAmount   string `borm:"avg_bet_amount" json:"avg_bet_amount"`     //笔均注单额
	SettleAmount   string `borm:"settle_amount" json:"settle_amount"`       //总派彩
	Ggr            string `borm:"ggr" json:"ggr"`                           //ggr
	GgrRatio       string `borm:"ggr_ratio" json:"ggr_ratio"`               //杀率
	CreatedAt      int64  `json:"created_at" borm:"created_at"`             // 创建时间
}

// ReportChannelDetail 渠道日报表详细统计
type ReportChannelDetail struct {
	Id              string `borm:"id" json:"id"`                               //id
	ChannelID       string `borm:"channel_id" json:"channel_id"`               //渠道ID
	ChannelName     string `borm:"channel_name" json:"channel_name"`           //渠道名称
	Day             int64  `borm:"day" json:"day"`                             //统计日期 yyyy-mm-dd
	Clicks          int64  `borm:"clicks" json:"clicks"`                       //点击次数
	ClickPeople     int64  `borm:"click_people" json:"click_people"`           //点击人数
	Regs            int    `borm:"regs" json:"regs"`                           //新增注册
	FirstDeposit    int    `borm:"first_deposit" json:"first_deposit"`         //新增首存
	Bets            int    `borm:"bets" json:"bets"`                           //活跃人数
	BetOrders       int    `borm:"bet_orders" json:"bet_orders"`               //总注单数
	ValidBetAmount  string `borm:"valid_bet_amount" json:"valid_bet_amount"`   //总有效投注额
	AvgBetAmount    string `borm:"avg_bet_amount" json:"avg_bet_amount"`       //笔均注单额
	SettleAmount    string `borm:"settle_amount" json:"settle_amount"`         //总派彩
	Ggr             string `borm:"ggr" json:"ggr"`                             //ggr
	GgrRatio        string `borm:"ggr_ratio" json:"ggr_ratio"`                 //杀率
	CreatedAt       int64  `json:"created_at" borm:"created_at"`               // 创建时间
	ChannelSource   string `borm:"channel_source" json:"channel_source"`       //渠道类型 channel
	ChannelTy       string `borm:"channel_ty" json:"channel_ty"`               //渠道类型 1来源渠道 2业绩渠道
	ChannelSourceTy string `borm:"channel_source_ty" json:"channel_source_ty"` //渠道来源类型 1referrer_id 2source 3reg_device

}
