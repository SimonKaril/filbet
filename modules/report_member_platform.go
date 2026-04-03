package modules

// ReportMemberPlatform 会员厂商场馆游戏报表
type ReportMemberPlatform struct {
	Id           string `json:"id,omitempty" borm:"id"`   // id
	Day          int64  `json:"day,omitempty" borm:"day"` // 日期
	Uid          string `json:"uid,omitempty" borm:"uid"`
	Username     string `json:"username,omitempty" borm:"username"`       //用户名
	ParentUid    string `json:"parent_uid,omitempty" borm:"parent_uid"`   //父级代理id
	ParentName   string `json:"parent_name,omitempty" borm:"parent_name"` //父级代理名
	VenueId      string `json:"venue_id,omitempty" borm:"venue_id"`       //厂商ID
	VenueName    string `json:"venue_name,omitempty" borm:"venue_name"`
	GameClass    string `json:"game_class,omitempty" borm:"game_class"`       //游戏分类
	Bets         int64  `json:"bets,omitempty" borm:"bets"`                   // 注单数
	BetPeople    int64  `json:"bet_people,omitempty" borm:"bet_people"`       // 投注人数
	BetAmount    string `json:"bet_amount,omitempty" borm:"bet_amount"`       // 有效投注额
	SettleAmount string `json:"settle_amount,omitempty" borm:"settle_amount"` // 派彩额
	Ggr          string `json:"ggr,omitempty" borm:"ggr"`                     // GGR
	CreatedAt    int64  `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt    int64  `json:"updated_at,omitempty" borm:"updated_at"`
}
