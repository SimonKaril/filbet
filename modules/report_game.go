package modules

// ReportGame 游戏报表
type ReportGame struct {
	ID                     string `json:"id" borm:"id"`
	Day                    int64  `json:"day" borm:"day"`                                             //数据日期
	Gid                    string `json:"gid" borm:"gid"`                                             //游戏id
	Gname                  string `json:"gname" borm:"gname"`                                         //游戏名称
	Node                   int    `json:"node"  borm:"node"`                                          //游戏线路
	VenueId                string `json:"venue_id" borm:"venue_id"`                                   //厂商id
	VenueName              string `json:"venue_name" borm:"venue_name"`                               //厂商名称
	GameClass              int    `json:"game_class"  borm:"game_class"`                              //游戏分类
	GameClassName          string `json:"game_class_name"  borm:"game_class_name"`                    //游戏分类名
	BetPeople              int    `json:"bet_people" borm:"bet_people"`                               //投注人数
	Bets                   int    `json:"bets" borm:"bets"`                                           //总注单数
	BetAmount              string `json:"bet_amount" borm:"bet_amount"`                               //投注额
	ValidBetAmount         string `json:"valid_bet_amount" borm:"valid_bet_amount"`                   //有效投注额(有效)
	Ggr                    string `json:"ggr" borm:"ggr"`                                             //GGR指标
	Rtp                    string `json:"rtp" borm:"rtp"`                                             //返奖率
	FreespinBetPeople      int    `json:"freespin_bet_people" borm:"freespin_bet_people"`             //免费旋转投注人数
	FreespinBets           int    `json:"freespin_bets" borm:"freespin_bets"`                         //免费旋转总注单数
	FreespinBetAmount      string `json:"freespin_bet_amount" borm:"freespin_bet_amount"`             //免费旋转有效投注额(有效)
	FreespinValidBetAmount string `json:"freespin_valid_bet_amount" borm:"freespin_valid_bet_amount"` //免费旋转有效投注额(有效)
	FreespinGgr            string `json:"freespin_ggr" borm:"freespin_ggr"`                           //免费旋转 GGR指标
	JackpotBetPeople       int    `json:"jackpot_bet_people" borm:"jackpot_bet_people"`               //jackpot投注人数
	JackpotBets            int    `json:"jackpot_bets" borm:"jackpot_bets"`                           //jackpot总注单数
	JackpotBetAmount       string `json:"jackpot_bet_amount" borm:"jackpot_bet_amount"`               //jackpot有效投注额(有效)
	JackpotValidBetAmount  string `json:"jackpot_valid_bet_amount" borm:"jackpot_valid_bet_amount"`   //jackpot有效投注额(有效)
	JackpotGgr             string `json:"jackpot_ggr" borm:"jackpot_ggr"`                             //jackpotGGR指标
	BonusBetPeople         int    `json:"bonus_bet_people" borm:"bonus_bet_people"`                   //bonus投注人数
	BonusBets              int    `json:"bonus_bets" borm:"bonus_bets"`                               //bonus总注单数
	BonusBetAmount         string `json:"bonus_bet_amount" borm:"bonus_bet_amount"`                   //bonus有效投注额(有效)
	BonusValidBetAmount    string `json:"bonus_valid_bet_amount" borm:"bonus_valid_bet_amount"`       //bonus有效投注额(有效)
	BonusGgr               string `json:"bonus_ggr" borm:"bonus_ggr"`                                 //bonus GGR指标
	CreatedAt              int64  `json:"created_at" borm:"created_at"`                               //创建时间
	UpdatedAt              int64  `json:"updated_at" borm:"updated_at"`                               //修改时间
}

type AdjustGameReportPayload struct {
	GId       string `json:"gid"`
	Day       int    `json:"day"`
	VenueTag  string `json:"venue_tag"`
	GameClass int    `json:"game_class"`
	Node      int    `json:"node"`
	Ty        int    `json:"ty"` // 1 游戏较正 2 游戏类型较正 3 厂商较正
}
