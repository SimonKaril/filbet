package modules

import "time"

type GameRecord struct {
	GamingSite        string    `json:"gaming_site"`
	BillNoHashStr     string    `json:"bill_no_hash_str"`
	Id                string    `json:"id" borm:"id" db:"id"`                                           //我方记录ID
	BillNoHash        uint64    `json:"bill_no_hash" borm:"bill_no_hash" db:"bill_no_hash"`             //三方注单号hash
	BillNo            string    `json:"bill_no" borm:"bill_no" db:"bill_no"`                            //平台唯一注单流水号
	PlatformBillNo    string    `json:"platform_bill_no" borm:"platform_bill_no" db:"platform_bill_no"` //第三方注单流水号
	PlatformId        string    `json:"platform_id" borm:"platform_id" db:"platform_id"`                //接口平台 如 AG MG
	PlatformName      string    `json:"platform_name" borm:"platform_name" db:"platform_name"`          //平台名称
	PlayerName        string    `json:"player_name" borm:"player_name" db:"player_name"`                //玩家各平台账号
	Uid               string    `json:"uid" borm:"uid" db:"uid"`                                        //用户ID
	Prefix            string    `json:"prefix" borm:"prefix" db:"prefix"`                               //站点前缀
	Username          string    `json:"username" borm:"username" db:"username"`                         //玩家账号
	Phone             string    `json:"phone" borm:"phone" db:"phone"`                                  //手机号
	ParentUid         string    `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`                   //上级uid
	ParentName        string    `json:"parent_name" borm:"parent_name" db:"parent_name"`                //上级代理
	GameClass         string    `json:"game_class" borm:"game_class" db:"game_class"`                   //游戏类型
	GameName          string    `json:"game_name" borm:"game_name" db:"game_name"`                      //第三方游戏名称
	GameCode          string    `json:"game_code" borm:"game_code" db:"game_code"`                      //第三方游戏名称编码
	RoundId           string    `json:"round_id" borm:"round_id" db:"round_id"`                         //局号
	BetArea           string    `json:"bet_area" borm:"bet_area" db:"bet_area"`                         //下注区域玩法
	BetAmount         string    `json:"bet_amount" borm:"bet_amount" db:"bet_amount"`                   //投注金额(钱包币种)
	ValidBetAmount    string    `json:"valid_bet_amount" borm:"valid_bet_amount" db:"valid_bet_amount"` //有效投注金额(钱包币种)
	NetAmount         string    `json:"net_amount" borm:"net_amount" db:"net_amount"`                   //玩家输赢金额(钱包币种)
	BetTime           int64     `json:"bet_time" borm:"bet_time" db:"bet_time"`                         //投注时间
	State             int       `json:"state" borm:"state" db:"state"`                                  //结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	Tester            int64     `json:"tester" borm:"tester" db:"tester"`                               //1:正式0:测试
	SettleTime        int64     `json:"settle_time" borm:"settle_time" db:"settle_time"`                //结算时间
	Detail            string    `json:"detail" borm:"detail" db:"detail"`                               //详情
	CreatedAt         int64     `json:"created_at" borm:"created_at" db:"created_at"`                   //创建时间
	UpdatedAt         int64     `json:"updated_at" borm:"updated_at" db:"updated_at"`                   //更新时间
	MongoRecordId     int64     `json:"mongo_record_id"`                                                //兼容老游戏记录id
	PayoutAmount      string    `json:"payout_amount"`                                                  //派彩金额
	ShopId            uint64    `json:"sid" borm:"sid" db:"sid"`                                        //门店id
	Domain            string    `json:"domain" borm:"domain" db:"domain"`                               //门店域名
	Node              int       `json:"node" borm:"node" db:"node"`                                     //游戏线路
	PagcorGameType    string    `json:"pagcor_game_type,omitempty"`                                     //pagcor 游戏分类
	CreatedTime       time.Time `json:"created_time" borm:"created_time"`                               //分区时间戳(等于created_at)
	BetType           int       `json:"bet_type" borm:"bet_type" db:"bet_type"`                         //注单类型 1 普通注单 2 免费旋转 3 jackpot 4 红利
	IsInvalidTurnover bool      `json:"is_invalid_turnover"`                                            //是否无效的流水
	IsJackpot         int       `json:"is_jackpot"`                                                     //是否是jackpot
	WinningResult     string    `json:"winning_result"`                                                 //开奖结果
}

type GameRebate struct {
	Uid            string `json:"uid" borm:"uid" db:"uid"`                                        // 用户ID
	BillNo         string `json:"bill_no" borm:"bill_no" db:"bill_no"`                            // 平台唯一注单流水号
	BetTime        int64  `json:"bet_time" borm:"bet_time" db:"bet_time"`                         // 投注时间
	PlatformId     string `json:"platform_id" borm:"platform_id" db:"platform_id"`                // 接口平台 如 AG MG
	Username       string `json:"username" borm:"username" db:"username"`                         // 玩家账号
	GameClass      string `json:"game_class" borm:"game_class" db:"game_class"`                   // 游戏类型
	GameCode       string `json:"game_code" borm:"game_code" db:"game_code"`                      // 第三方游戏名称编码
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount" db:"valid_bet_amount"` // 有效投注额度
	State          int    `json:"state" borm:"state" db:"state"`                                  // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	SettleTime     int64  `json:"settle_time" borm:"settle_time" db:"settle_time"`                // 结算时间
	Prefix         string `json:"prefix" borm:"prefix" db:"prefix"`                               // 前缀
}

type GameRecordBox struct {
	BillNoHash     uint64 `json:"bill_no_hash" borm:"bill_no_hash" db:"bill_no_hash"`             //三方注单号hash
	BillNo         string `json:"bill_no" borm:"bill_no" db:"bill_no"`                            //平台唯一注单流水号
	PlatformId     string `json:"platform_id" borm:"platform_id" db:"platform_id"`                //接口平台 如 AG MG
	PlatformName   string `json:"platform_name" borm:"platform_name" db:"platform_name"`          //平台名称
	Uid            string `json:"uid" borm:"uid" db:"uid"`                                        //用户ID
	Username       string `json:"username" borm:"username" db:"username"`                         //玩家账号
	Phone          string `json:"phone" borm:"phone" db:"phone"`                                  //手机号
	ParentUid      string `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`                   //上级uid
	ParentName     string `json:"parent_name" borm:"parent_name" db:"parent_name"`                //上级代理
	GameClass      string `json:"game_class" borm:"game_class" db:"game_class"`                   //游戏类型
	GameName       string `json:"game_name" borm:"game_name" db:"game_name"`                      //第三方游戏名称
	GameCode       string `json:"game_code" borm:"game_code" db:"game_code"`                      //第三方游戏名称编码
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount" db:"valid_bet_amount"` //有效投注金额(钱包币种)
	BetTime        int64  `json:"bet_time" borm:"bet_time" db:"bet_time"`                         //投注时间
	State          int    `json:"state" borm:"state" db:"state"`                                  // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
}

type GameRecordDetail struct {
	Win               float64 `json:"win"`                //
	JackpotWin        float64 `json:"jackpot_win"`        //
	JackpotContribute float64 `json:"jackpot_contribute"` //
}

type GameRecordDispatch struct {
	Prefix        string `json:"prefix"`
	VenueTag      string `json:"venue_tag"`
	OrderVenueTag string `json:"order_venue_tag"`
	Node          int    `json:"node"`
	Data          []byte `json:"data"`
}
