package modules

import "time"

// PromoFlipCard 返水翻牌
type PromoFlipCard struct {
	ID              string    `json:"id"  db:"id" borm:"id"`
	Uid             string    `json:"uid"  db:"uid" borm:"uid"`                                       // 用户id
	Pid             string    `json:"pid"  db:"pid" borm:"pid"`                                       // 活动id
	Pname           string    `json:"pname" db:"pname"  borm:"pname"`                                 // 活动名称
	ParentName      string    `json:"parent_name" db:"parent_name" borm:"parent_name"`                // 活动名称
	ParentUid       string    `json:"parent_uid" db:"parent_uid" borm:"parent_uid"`                   // 活动名称
	Phone           string    `json:"phone" db:"phone" borm:"phone"`                                  // 手机号
	Username        string    `json:"username" db:"username" borm:"username"`                         // 会员账号
	Rebate          string    `json:"rebate" db:"rebate" borm:"rebate"`                               // 当期返水
	TotalRebate     string    `json:"total_rebate" db:"total_rebate" borm:"total_rebate"`             // 累计返水
	FirstRound      int64     `json:"first_round" db:"first_round" borm:"first_round"`                // 一轮结果 1黑桃2红心3梅花4方块5Joker
	SecondRound     int64     `json:"second_round" db:"second_round" borm:"second_round"`             // 二轮结果 1黑桃2红心3梅花4方块5Joker
	ThreeRound      int64     `json:"three_round" db:"three_round" borm:"three_round"`                // 三轮结果 1黑桃2红心3梅花4方块5Joker
	FourRound       int64     `json:"four_round" db:"four_round" borm:"four_round"`                   // 四轮结果 1黑桃2红心3梅花4方块5Joker
	FiveRound       int64     `json:"five_round" db:"five_round" borm:"five_round"`                   // 五轮结果 1黑桃2红心3梅花4方块5Joker
	CreatedAt       int64     `json:"created_at" db:"created_at" borm:"created_at"`                   // 订单生成时间
	ReceiveAt       int64     `json:"receive_at" db:"receive_at" borm:"receive_at"`                   // 领取时间
	ReviewAt        int64     `json:"review_at"  db:"review_at" borm:"review_at"`                     // 审核时间
	Multiple        string    `json:"multiple" db:"multiple" borm:"multiple"`                         // 最终倍数
	PlayerSelection string    `json:"player_selection" db:"player_selection" borm:"player_selection"` // 用户选择json
	Bonus           string    `json:"bonus" db:"bonus" borm:"bonus"`                                  // 实际发放礼金
	Ymd             int64     `json:"ymd" db:"ymd" borm:"ymd"`                                        // 日期
	State           int64     `json:"state" db:"state" borm:"state"`                                  // 状态1待领取2领取3失败
	Conf            string    `json:"conf" db:"conf" borm:"conf"`                                     // conf
	BonusOrderId    string    `json:"bonus_order_id" db:"bonus_order_id" borm:"bonus_order_id"`       // bonus_order_id
	CreatedTime     time.Time `json:"created_time" db:"created_time" borm:"created_time"`             // bonus_order_id
}
