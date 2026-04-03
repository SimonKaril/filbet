package modules

type ReportAgency struct {
	ID                 string `json:"id" borm:"id"`
	Day                int64  `json:"day" borm:"day"`
	Uid                string `json:"uid" borm:"uid"`
	Username           string `json:"username" borm:"username"`       //用户名
	ParentUid          string `json:"parent_uid" borm:"parent_uid"`   //父级代理id
	ParentName         string `json:"parent_name" borm:"parent_name"` //父级代理名
	Phone              string `borm:"phone" json:"phone"`             //手机号码
	Reg                int64  `json:"reg" borm:"reg"`
	Members            int64  `json:"members" borm:"members"`
	Active             int64  `json:"active" borm:"active"`
	DepositPeople      int64  `json:"deposit_people" borm:"deposit_people"`
	DepositAmount      string `json:"deposit_amount" borm:"deposit_amount"`
	FirstDepositPeople int64  `json:"first_deposit_people" borm:"first_deposit_people"`
	FirstDepositAmount string `json:"first_deposit_amount" borm:"first_deposit_amount"`
	WithdrawPeople     int64  `json:"withdraw_people" borm:"withdraw_people"`
	WithdrawAmount     string `json:"withdraw_amount" borm:"withdraw_amount"`
	Bets               int64  `json:"bets" borm:"bets"`
	BetsPeople         int64  `json:"bets_people" borm:"bets_people"`
	ValidBetAmount     string `json:"valid_bet_amount" borm:"valid_bet_amount"`
	BetAmount          string `json:"bet_amount" borm:"bet_amount"`
	SettleAmount       string `json:"settle_amount" borm:"settle_amount"`
	GGR                string `json:"ggr" borm:"ggr"`
	Rate               string `json:"rate" borm:"rate"`
	Bonus              string `json:"bonus" borm:"bonus"`
	Commission         string `json:"commission" borm:"commission"`
	CreatedAt          int64  `json:"created_at" borm:"created_at"`
}
