package modules

type ReportProfitDB struct {
	ID                 string `json:"id" borm:"id"`
	Day                int64  `json:"day" borm:"day"`
	Logged             int64  `json:"logged" borm:"logged"`
	KYC                int64  `json:"kyc" borm:"kyc"`
	Active             int64  `json:"active" borm:"active"`
	DepositPeople      int64  `json:"deposit_people" borm:"deposit_people"`
	DepositAmount      string `json:"deposit_amount" borm:"deposit_amount"`
	Deposits           int64  `json:"deposits" borm:"deposits"`
	DepositSucceed     int64  `json:"deposit_succeed" borm:"deposit_succeed"`
	DepositSuccessRate string `json:"deposit_success_rate" borm:"deposit_success_rate"`
	DepositAvg         string `json:"deposit_avg" borm:"deposit_avg"`
	DepositFee         string `json:"deposit_fee" borm:"deposit_fee"`
	WithdrawPeople     int64  `json:"withdraw_people" borm:"withdraw_people"`
	Withdraws          int64  `json:"withdraws" borm:"withdraws"`
	WithdrawAmount     string `json:"withdraw_amount" borm:"withdraw_amount"`
	WithdrawAmountAvg  string `json:"withdraw_amount_avg" borm:"withdraw_amount_avg"`
	WithdrawRemark     string `json:"withdraw_remark" borm:"withdraw_remark"`
	DWDiff             string `json:"dw_diff" borm:"dw_diff"`
	Bets               int64  `json:"bets" borm:"bets"`
	BetsPeople         int64  `json:"bets_people" borm:"bets_people"`
	ValidBetAmount     string `json:"valid_bet_amount" borm:"valid_bet_amount"`
	SettleAmount       string `json:"settle_amount" borm:"settle_amount"`
	BetAvg             string `json:"bet_avg" borm:"bet_avg"`
	GGR                string `json:"ggr" borm:"ggr"`
	Rate               string `json:"rate" borm:"rate"`
	BonusDue           string `json:"bonus_due" borm:"bonus_due"`
	BonusReceived      string `json:"bonus_received" borm:"bonus_received"`
	Commission         string `json:"commission" borm:"commission"`
	ReportType         int    `json:"report_type" borm:"report_type"`
	CreatedAt          int64  `json:"created_at" borm:"created_at"`
	Balance            string `json:"balance" borm:"balance"`
	SiteId             int64  `json:"site_id" borm:"site_id"`
}
