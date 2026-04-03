package modules

import (
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/lucacasonato/mqtt"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// PromoListDb 活动表
type PromoListDb struct {
	Id             string `borm:"id" json:"id"`
	Name           string `borm:"name" json:"name"`                           // 活动英文名称
	Ty             int64  `borm:"ty" json:"ty"`                               // 活动类型 1轮盘 2推广 3抢红包 4负盈利返现 5自定义 8充值
	Display        int64  `borm:"display" json:"display"`                     // 展示状态 1展示 2不展示 3未开始
	DisplayStartAt uint64 `json:"display_start_at" borm:"display_start_at" `  // 展示时间开始
	DisplayEndAt   uint64 `json:"display_end_at" borm:"display_end_at" `      // 展示时间结束
	State          int64  `borm:"state" json:"state"`                         // 状态 1开启 2关闭 3未开启
	Config         string `borm:"config" json:"config"`                       // 活动配置
	IsDelete       int64  `json:"is_delete" borm:"is_delete"`                 // 删除 1是2否
	StartAt        uint64 `json:"start_at" borm:"start_at"`                   // 开始时间
	EndAt          uint64 `borm:"end_at" json:"end_at"`                       // 结束时间
	ClientType     string `borm:"client_type" json:"client_type"`             // 领取入口 24web 25，26，27h5(多选json切片)
	Multiple       string `borm:"multiple" json:"multiple"`                   // 流水倍数
	Recommend      int64  `borm:"recommend" json:"recommend"`                 // 推荐状态 1推荐 2不推荐
	Automatic      int64  `borm:"automatic" json:"automatic"`                 // 领取方式 1自动 2手动领取
	Sort           int64  `borm:"sort" json:"sort"`                           // 英语排序
	Images         string `borm:"images" json:"images"`                       // 图片(包含背景图和logo)
	Summary        string `borm:"summary" json:"summary"`                     // 简介
	DetailImage    int64  `borm:"detail_image" json:"detail_image"`           // 详情显示图片1:显示2:不显示
	DisplayType    int64  `borm:"display_type" json:"display_type"`           // // 展示方式 1:内置页面 2:跳转外部链接
	CreatedAt      int64  `borm:"created_at" json:"created_at,omitempty"`     // 创建时间
	CreatedUid     int64  `borm:"created_uid" json:"created_uid,omitempty"`   // 创建人uid
	CreatedName    string `borm:"created_name" json:"created_name,omitempty"` // 创建人名
	UpdatedAt      int64  `borm:"updated_at" json:"updated_at,omitempty"`     // 修改时间
	UpdatedUid     int64  `borm:"updated_uid" json:"updated_uid,omitempty"`   // 修改人uid
	UpdatedName    string `borm:"updated_name" json:"updated_name,omitempty"` // 修改人名
}

type BlindBoxDb struct {
	ID         string `borm:"id" json:"id"`
	UID        string `borm:"uid" json:"uid"`
	Username   string `borm:"username" json:"username"`
	Phone      string `borm:"phone" json:"phone"`
	ParentUID  string `borm:"parent_uid" json:"parent_uid"`
	ParentName string `borm:"parent_name" json:"parent_name"`
	PID        string `borm:"pid" json:"pid"`
	Bonus      string `borm:"bonus" json:"bonus"`
	BetAmount  string `borm:"bet_amount" json:"bet_amount"`
	NetAmount  string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State      int    `borm:"state" json:"state"`           // 1:未领取 2:已领取 3:已过期 4.待审核
	CreatedAt  string `borm:"created_at" json:"created_at"`
	BonusRate  string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd        int    `borm:"ymd" json:"ymd"`
	UpdatedAt  string `borm:"updated_at" json:"updated_at"`
}

type Cq9SlotRebateDb struct {
	ID         string `borm:"id" json:"id"`
	UID        string `borm:"uid" json:"uid"`
	Username   string `borm:"username" json:"username"`
	Phone      string `borm:"phone" json:"phone"`
	ParentUID  string `borm:"parent_uid" json:"parent_uid"`
	ParentName string `borm:"parent_name" json:"parent_name"`
	PID        string `borm:"pid" json:"pid"`
	Bonus      string `borm:"bonus" json:"bonus"`
	BetAmount  string `borm:"bet_amount" json:"bet_amount"`
	NetAmount  string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State      int    `borm:"state" json:"state"`           // 1:未领取 2:已领取 3:已过期 4.待审核
	CreatedAt  int64  `borm:"created_at" json:"created_at"`
	BonusRate  string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd        int    `borm:"ymd" json:"ymd"`
	UpdatedAt  int64  `borm:"updated_at" json:"updated_at"`
	ReceivedAt int64  `borm:"received_at" json:"received_at"` // 领取时间
	ReviewAt   int64  `borm:"review_at" json:"review_at"`     // 审核时间
	Multiple   string `borm:"multiple" json:"multiple"`       // multiple
}

type SlotMachineRankingsDb struct {
	ID         string `borm:"id" json:"id"`
	UID        string `borm:"uid" json:"uid"`
	Username   string `borm:"username" json:"username"`
	Phone      string `borm:"phone" json:"phone"`
	ParentUID  string `borm:"parent_uid" json:"parent_uid"`
	ParentName string `borm:"parent_name" json:"parent_name"`
	PID        string `borm:"pid" json:"pid"`
	Bonus      string `borm:"bonus" json:"bonus"`
	BetAmount  string `borm:"bet_amount" json:"bet_amount"`
	NetAmount  string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State      int    `borm:"state" json:"state"`           // 1:未领取 2:已领取 3:已过期 4.待审核
	CreatedAt  int64  `borm:"created_at" json:"created_at"`
	BonusRate  string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd        int    `borm:"ymd" json:"ymd"`
	UpdatedAt  int64  `borm:"updated_at" json:"updated_at"`
	ReceivedAt int64  `borm:"received_at" json:"received_at"` // 领取时间
	ReviewAt   int64  `borm:"review_at" json:"review_at"`     // 审核时间
	Multiple   string `borm:"multiple" json:"multiple"`       // multiple
	Number     int64  `borm:"number" json:"number"`           // number
}

type PromoTpgRebateDb struct {
	ID         string `borm:"id" json:"id"`
	UID        string `borm:"uid" json:"uid"`
	Username   string `borm:"username" json:"username"`
	Phone      string `borm:"phone" json:"phone"`
	ParentUID  string `borm:"parent_uid" json:"parent_uid"`
	ParentName string `borm:"parent_name" json:"parent_name"`
	PID        string `borm:"pid" json:"pid"`
	Bonus      string `borm:"bonus" json:"bonus"`
	BetAmount  string `borm:"bet_amount" json:"bet_amount"`
	NetAmount  string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State      int    `borm:"state" json:"state"`           // 1 待审核 2:已领取 3:已过期 4.已审核&待领取
	CreatedAt  int64  `borm:"created_at" json:"created_at"`
	BonusRate  string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd        int    `borm:"ymd" json:"ymd"`
	UpdatedAt  int64  `borm:"updated_at" json:"updated_at"`
	ReceivedAt int64  `borm:"received_at" json:"received_at"` // 领取时间
	ReviewAt   int64  `borm:"review_at" json:"review_at"`     // 审核时间
	Multiple   string `borm:"multiple" json:"multiple"`       // multiple
}

type PromoDepositAwardDb struct {
	ID            string `borm:"id" json:"id"`
	UID           string `borm:"uid" json:"uid"`
	Username      string `borm:"username" json:"username"`
	Phone         string `borm:"phone" json:"phone"`
	ParentUID     string `borm:"parent_uid" json:"parent_uid"`
	ParentName    string `borm:"parent_name" json:"parent_name"`
	PID           string `borm:"pid" json:"pid"`
	Bonus         string `borm:"bonus" json:"bonus"`
	BetAmount     string `borm:"bet_amount" json:"bet_amount"`
	NetAmount     string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State         int    `borm:"state" json:"state"`           // 1 待审核 2:已领取 3:已过期 4.已审核&待领取
	CreatedAt     int64  `borm:"created_at" json:"created_at"`
	BonusRate     string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd           int    `borm:"ymd" json:"ymd"`
	UpdatedAt     int64  `borm:"updated_at" json:"updated_at"`
	ReceivedAt    int64  `borm:"received_at" json:"received_at"`       // 领取时间
	ReviewAt      int64  `borm:"review_at" json:"review_at"`           // 审核时间
	Multiple      string `borm:"multiple" json:"multiple"`             // multiple
	DepositAmount string `borm:"deposit_amount" json:"deposit_amount"` // deposit_amount

}

type bonusRemark struct {
	BetAmount string `json:"bet_amount"` // 投注金额
	Bonus     string `json:"bonus"`      // 奖金
	BonusRate string `json:"bonus_rate"`
}

// PromoRotateFirstDeposit 首存送免费旋转活动
type PromoRotateFirstDeposit struct {
	ID            string `json:"id" borm:"id"`
	Uid           string `json:"uid" borm:"uid"`                 // 用户ID
	Username      string `json:"username" borm:"username"`       // 用户名
	Phone         string `json:"phone" borm:"phone"`             // 手机号
	ParentUid     string `json:"parent_uid" borm:"parent_uid"`   // 上级UID
	ParentName    string `json:"parent_name" borm:"parent_name"` // 上级用户名
	Pid           string `json:"pid" borm:"pid"`                 // 活动ID
	Bonus         string `json:"bonus" borm:"bonus"`             // 奖金金额
	BetAmount     string `json:"bet_amount" borm:"bet_amount"`   // 投注金额
	NetAmount     string `json:"net_amount" borm:"net_amount"`
	State         int64  `json:"state" borm:"state"`           // 状态 1:未领取 2:已领取 3:已过期 4:待审核
	BonusRate     string `json:"bonus_rate" borm:"bonus_rate"` // 奖金比例(0.001-0.002之间)
	CreatedAt     int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt     int64  `json:"updated_at" borm:"updated_at"` // 更新时间
	Ymd           int64  `json:"ymd" borm:"ymd"`               // 20060102
	ReceivedAt    int64  `json:"received_at" borm:"received_at"`
	ReviewAt      int64  `json:"review_at" borm:"review_at"`
	Multiple      string `json:"multiple" borm:"multiple"`
	Number        int64  `json:"number" borm:"number"`
	UnusedNum     int64  `json:"unused_num" borm:"unused_num"` // 未使用次数
	DepositAmount string `json:"deposit_amount" borm:"deposit_amount"`
	ActivityName  string `json:"activity_name"` // 活动名称
	GameId        string `json:"game_id" borm:"game_id"`
	Gear          int64  `json:"gear" borm:"gear"`
}

type PromoRotateDailyDeposit struct {
	ID            string `json:"id" borm:"id"`
	BatchNo       string `json:"batch_no" borm:"batch_no"`
	Uid           string `json:"uid" borm:"uid"`                 // 用户ID
	Username      string `json:"username" borm:"username"`       // 用户名
	Phone         string `json:"phone" borm:"phone"`             // 手机号
	ParentUid     string `json:"parent_uid" borm:"parent_uid"`   // 上级UID
	ParentName    string `json:"parent_name" borm:"parent_name"` // 上级用户名
	Pid           string `json:"pid" borm:"pid"`                 // 活动ID
	Bonus         string `json:"bonus" borm:"bonus"`             // 奖金金额
	BetAmount     string `json:"bet_amount" borm:"bet_amount"`   // 投注金额
	NetAmount     string `json:"net_amount" borm:"net_amount"`
	State         int64  `json:"state" borm:"state"`           // 状态 1:未领取 2:已领取 3:已过期 4:待审核
	BonusRate     string `json:"bonus_rate" borm:"bonus_rate"` // 奖金比例(0.001-0.002之间)
	CreatedAt     int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt     int64  `json:"updated_at" borm:"updated_at"` // 更新时间
	Ymd           int64  `json:"ymd" borm:"ymd"`               // 20060102
	ReceivedAt    int64  `json:"received_at" borm:"received_at"`
	ReviewAt      int64  `json:"review_at" borm:"review_at"`
	Multiple      string `json:"multiple" borm:"multiple"`
	Number        int64  `json:"number" borm:"number"`
	UnusedNum     int64  `json:"unused_num" borm:"unused_num"` // 未使用次数
	DepositAmount string `json:"deposit_amount" borm:"deposit_amount"`
	DepositNum    int64  `json:"deposit_num" borm:"deposit_num"`
	GameId        string `json:"game_id" borm:"game_id"`
	Gear          int64  `json:"gear" borm:"gear"`
	BonusState    int64  `json:"bonus_state" borm:"bonus_state"`
	ActivityName  string `json:"activity_name"` // 活动名称
}

type PromoRotateKyc struct {
	Id           string `json:"id" borm:"id"`
	Uid          string `json:"uid" borm:"uid"`
	Phone        string `json:"phone" borm:"phone"`
	Username     string `json:"username" borm:"username"`
	ParentUid    string `json:"parent_uid" borm:"parent_uid"`
	ParentName   string `json:"parent_name" borm:"parent_name"`
	Pname        string `json:"pname" borm:"pname"`
	Pid          string `json:"pid" borm:"pid"`
	Bonus        string `json:"bonus" borm:"bonus"`
	BetAmount    string `json:"bet_amount" borm:"bet_amount"`
	NetAmount    string `json:"net_amount" borm:"net_amount"`
	State        int    `json:"state" borm:"state"`
	BonusRate    string `json:"bonus_rate" borm:"bonus_rate"`
	CreatedAt    int64  `json:"created_at" borm:"created_at"`
	RegCreatedAt int64  `json:"reg_created_at" borm:"reg_created_at"`
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`
	Ymd          int64  `json:"ymd" borm:"ymd"`
	ReceivedAt   int64  `json:"received_at" borm:"received_at"`
	ReviewAt     int64  `json:"review_at" borm:"review_at"`
	Multiple     string `json:"multiple" borm:"multiple"`
	Number       int    `json:"number" borm:"number"`
	UnusedNum    int    `json:"unused_num" borm:"unused_num"`
	GameId       string `json:"game_id" borm:"game_id"`
	Popup        int    `json:"popup" borm:"popup"`
	RecodeIds    string `json:"recode_ids"`
}

type PromoRotateTelemarketing struct {
	ID           string `json:"id" db:"id" borm:"id"`
	BatchNo      string `json:"batch_no" db:"batch_no" borm:"batch_no"`
	Uid          string `json:"uid" db:"uid" borm:"uid"`                         // 用户ID
	Username     string `json:"username" db:"username" borm:"username"`          // 用户名
	Phone        string `json:"phone" db:"phone" borm:"phone"`                   // 手机号
	ParentUid    string `json:"parent_uid" db:"parent_uid" borm:"parent_uid"`    // 上级UID
	ParentName   string `json:"parent_name" db:"parent_name" borm:"parent_name"` // 上级用户名
	Pid          string `json:"pid" db:"pid" borm:"pid"`                         // 活动ID
	Bonus        string `json:"bonus" db:"bonus" borm:"bonus"`                   // 奖金金额
	BetAmount    string `json:"bet_amount" db:"bet_amount" borm:"bet_amount"`    // 投注金额
	NetAmount    string `json:"net_amount" db:"net_amount"  borm:"net_amount"`
	State        int64  `json:"state"  db:"state" borm:"state"`               // 状态 1:未领取 2:已领取 3:已过期 4:待审核
	BonusRate    string `json:"bonus_rate" db:"bonus_rate" borm:"bonus_rate"` // 奖金比例(0.001-0.002之间)
	CreatedAt    int64  `json:"created_at" db:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt    int64  `json:"updated_at" db:"updated_at" borm:"updated_at"` // 更新时间
	Ymd          int64  `json:"ymd" db:"ymd" borm:"ymd"`                      // 20060102
	ReceivedAt   int64  `json:"received_at" db:"received_at" borm:"received_at"`
	ReviewAt     int64  `json:"review_at" db:"review_at" borm:"review_at"`
	Multiple     string `json:"multiple" db:"multiple" borm:"multiple"`
	Number       int64  `json:"number" db:"number" borm:"number"`
	UnusedNum    int64  `json:"unused_num" db:"unused_num" borm:"unused_num"` // 未使用次数
	ActivityName string `json:"activity_name"`                                // 活动名称
	GameId       string `json:"game_id" db:"game_id" borm:"game_id"`
}

type PromoRotateRegKyc struct {
	Id           string `json:"id" borm:"id"`                   // id
	Uid          string `json:"uid" borm:"uid"`                 // 用户ID
	Username     string `json:"username" borm:"username"`       // 用户名
	Phone        string `json:"phone" borm:"phone"`             // 手机号
	ParentUid    string `json:"parent_uid" borm:"parent_uid"`   // 上级UID
	ParentName   string `json:"parent_name" borm:"parent_name"` // 上级用户名
	Pid          string `json:"pid" borm:"pid"`                 // 活动ID
	Bonus        string `json:"bonus" borm:"bonus"`             // 奖金金额
	BetAmount    string `json:"bet_amount" borm:"bet_amount"`   // 投注金额
	NetAmount    string `json:"net_amount" borm:"net_amount"`
	State        int64  `json:"state" borm:"state"`                   // 状态 1:未领取 2:已领取 3:已过期 4:待审核
	BonusRate    string `json:"bonus_rate" borm:"bonus_rate"`         // 奖金比例(0.001-0.002之间)
	CreatedAt    int64  `json:"created_at" borm:"created_at"`         // 创建时间
	RegCreatedAt int64  `json:"reg_created_at" borm:"reg_created_at"` // 注册时间
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`         // 更新时间
	Ymd          int64  `json:"ymd" borm:"ymd"`                       // 20060102
	ReceivedAt   int64  `json:"received_at" borm:"received_at"`
	ReviewAt     int64  `json:"review_at" borm:"review_at"`
	Multiple     string `json:"multiple" borm:"multiple"`
	Number       int64  `json:"number" borm:"number"`
	UnusedNum    int64  `json:"unused_num" borm:"unused_num"` // 未使用次数
	ActivityName string `json:"activity_name"`                // 活动名称
	GameId       string `json:"game_id" borm:"game_id"`
}

// PromoRotateRecord 免费旋转剩余总计
type PromoRotateRecord struct {
	Id                    string `json:"id" borm:"id"`                                           // id
	Uid                   string `json:"uid" borm:"uid"`                                         // 用户ID
	Username              string `json:"username" borm:"username"`                               // 用户名
	Phone                 string `json:"phone" borm:"phone"`                                     // 手机号
	ParentUid             string `json:"parent_uid" borm:"parent_uid"`                           // 上级UID
	ParentName            string `json:"parent_name" borm:"parent_name"`                         // 上级用户名
	KycNum                int64  `json:"kyc_num" borm:"kyc_num"`                                 // kyc赠送活动
	FirstDepositNum       int64  `json:"first_deposit_num" borm:"first_deposit_num"`             // 首次充值阶梯活动
	FirstDepositTotalNum  int64  `json:"first_deposit_total_num" borm:"first_deposit_total_num"` // 首次充值阶梯活动
	Num                   int64  `json:"num" borm:"num"`                                         // 每日充值活动
	KycNumTotal           int64  `json:"kyc_num_total" borm:"kyc_num_total"`                     // 总次数
	TotalNum              int64  `json:"total_num" borm:"total_num"`                             // 总次数
	NetAmount             string `json:"net_amount" borm:"net_amount"`                           // net_amount
	TelemarketingNum      int64  `json:"telemarketing_num" borm:"telemarketing_num"`             // 电销次数
	TelemarketingNumTotal int64  `json:"telemarketing_num_total" borm:"telemarketing_num_total"` // 电销总次数
	Bonus                 string `json:"bonus" borm:"bonus"`                                     // bonus
	CreatedAt             int64  `json:"created_at" borm:"created_at"`                           // 创建时间
	UpdatedAt             int64  `json:"updated_at" borm:"updated_at"`                           // 更新时间
	RotateKycNum          int64  `json:"rotate_kyc_num" borm:"rotate_kyc_num"`
	RotateKycNumTotal     int64  `json:"rotate_kyc_num_total" borm:"rotate_kyc_num_total"`
}

type AppSuperLoginAward struct {
	ID         string `borm:"id" json:"id"`
	UID        string `borm:"uid" json:"uid"`
	Username   string `borm:"username" json:"username"`
	Phone      string `borm:"phone" json:"phone"`
	ParentUID  string `borm:"parent_uid" json:"parent_uid"`
	ParentName string `borm:"parent_name" json:"parent_name"`
	PID        string `borm:"pid" json:"pid"`
	Bonus      string `borm:"bonus" json:"bonus"`
	BetAmount  string `borm:"bet_amount" json:"bet_amount"`
	NetAmount  string `borm:"net_amount" json:"net_amount"` // 派彩总额
	State      int    `borm:"state" json:"state"`           // 1:未领取 2:已领取 3:已过期 4.待审核
	CreatedAt  int64  `borm:"created_at" json:"created_at"`
	BonusRate  string `borm:"bonus_rate" json:"bonus_rate"`
	Ymd        int    `borm:"ymd" json:"ymd"`
	UpdatedAt  int64  `borm:"updated_at" json:"updated_at"`
	ReceivedAt int64  `borm:"received_at" json:"received_at"` // 领取时间
	ReviewAt   int64  `borm:"review_at" json:"review_at"`     // 审核时间
	Multiple   string `borm:"multiple" json:"multiple"`       // multiple
}

type MqttPublishItem struct {
	CashType int64  `json:"cash_type"` // 4001:盲盒 4003:vip升级 4004:生日
	Amount   string `json:"amount"`    // 礼金金额
}

type MqttRotatePublishItem struct {
	Id        string               `json:"id"`
	Ty        int                  `json:"ty"`
	Num       int64                `json:"num"`
	UnusedNum int64                `json:"unused_num"`
	Bonus     string               `json:"bonus"`
	List      []MqttRotateGameItem `json:"game_list"`
}

type MqttRotateGameItem struct {
	GameId         string `json:"game_id"`
	GameCode       string `json:"game_code"`
	Code           string `json:"code"`
	PlatformId     string `json:"platform_id"`
	RemainingSpins int64  `json:"remaining_spins"`
	TotalSpins     int64  `json:"total_spins"`
	Img            string `json:"img"`
	Name           string `json:"name"`
}
type PromConfig struct {
	Rule      int           `json:"rule"`
	Intro     int           `json:"intro"`
	JiliNum   int           `json:"jili_num"`
	Received  int           `json:"received"`
	GameList  []GameListKyc `json:"game_list"`
	BetAmount string        `json:"bet_amount"`
	ValidDays int           `json:"valid_days"`
}
type GameListKyc struct {
	Id   string `json:"id"`
	Firm string `json:"firm"`
	Name string `json:"name"`
}

type KycRecord struct {
	Uid      string `json:"uid"`
	RecordId string `json:"record_id"`
}

func ReceiveAppLoginSuperBonus(clientVersion string, mqt *mqtt.Client, db *sql.DB, red *redis.ClusterClient,
	memberInfo Member, onlineStatus bool) error {
	var (
		bonusAmount      = decimal.NewFromFloat(50)
		curTime          = time.Now().In(time.FixedZone("GMT", 8*3600))
		appAward         AppSuperLoginAward
		curTimeUnixMilli = time.Now().UnixMilli()
		err2             = fmt.Errorf("ReceiveAppLoginSuperBonus failed")
		promo            PromoListDb
	)

	fmt.Println("ReceiveAppLoginSuperBonus deviceFlag ", memberInfo.DeviceNumber, " clientVersion ", clientVersion, " KycStatus ", memberInfo.KycStatus, " username ", memberInfo.Username, " uid ", memberInfo.Uid, " onlineStatus ", onlineStatus)
	if len(clientVersion) <= 0 || memberInfo.KycStatus != 5 || len(memberInfo.Uid) <= 0 {
		return err2
	}

	clientVersionInt, _ := strconv.ParseInt(strings.ReplaceAll(clientVersion, ".", ""), 10, 64)
	if clientVersionInt < 108 {
		fmt.Println("ReceiveAppLoginSuperBonus deviceFlag ", memberInfo.DeviceNumber, " clientVersion ", clientVersion, " clientVersionInt ", clientVersionInt, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err2
	}

	conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.Eq("ty", 14),
	}
	// 从盲盒活动表中，查询当前活动
	_, errr := b.Table(db, "fb_promo_list").Where(conds...).Limit(1).Select(&promo)
	if errr != nil {
		fmt.Println("ReceiveAppLoginSuperBonus  promo err", errr)
		return fmt.Errorf("The event has ended")
	}

	// 没有活动，直接返回
	if len(promo.Id) <= 0 {
		log.Printf("ReceiveAppLoginSuperBonus len(data.Id) <= 0 ")
		return fmt.Errorf("The event has ended")
	}

	endAt := time.UnixMilli(int64(promo.EndAt))
	startAt := time.UnixMilli(int64(promo.StartAt))
	if time.Now().After(endAt) || time.Now().Before(startAt) {
		fmt.Println("ReceiveAppLoginSuperBonus 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"))
		return fmt.Errorf("The event has ended")
	}

	_, err := b.Table(db, "fb_promo_super_app_login_award").Fields("id").Where(b.Eq("uid", memberInfo.Uid)).Select(&appAward)
	if err != nil {
		fmt.Println("ReceiveAppLoginSuperBonus select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err
	}
	if len(appAward.ID) > 0 {
		fmt.Println("ReceiveAppLoginSuperBonus 奖励已领取  username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err2
	}
	ymd, _ := strconv.Atoi(curTime.Format("20060102"))
	data := AppSuperLoginAward{
		ID:         helper.GenId(),
		UID:        memberInfo.Uid,
		Username:   memberInfo.Username,
		Phone:      memberInfo.Phone,
		ParentUID:  memberInfo.ParentUid,
		ParentName: memberInfo.ParentName,
		PID:        "15",
		Bonus:      bonusAmount.String(),
		BetAmount:  "0",
		NetAmount:  "0",
		State:      2,
		CreatedAt:  curTimeUnixMilli,
		BonusRate:  "0",
		Ymd:        ymd,
		ReviewAt:   curTimeUnixMilli,
		ReceivedAt: curTimeUnixMilli,
		Multiple:   "10",
	}
	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_super_app_login_award").Insert(&data)
		if err != nil {
			fmt.Println("ReceiveAppLoginSuperBonus Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		remark := fmt.Sprintf("app版本>=1.0.8首次登录(Pid:%s)奖励:%s", data.ID, bonusAmount.String())
		transArg := TransactionArg{
			Db:       db,
			Tx:       tx,
			Rdb:      red,
			CashType: TransactionPromoBonus,
			BillNo:   data.ID,
			Amount:   bonusAmount,
			Remark:   remark,
		}
		err = TransactionAdd(memberInfo, transArg)
		if err != nil {
			fmt.Println("ReceiveAppLoginSuperBonus Claim TransactionAdd err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		multiple, err := decimal.NewFromString(data.Multiple)
		if err != nil {
			fmt.Println("ReceiveAppLoginSuperBonus multiple err ", err, " Multiple ", data.Multiple)
			return err
		}

		turnoverAmount := bonusAmount.Mul(multiple)
		turnover := MembersTurnoverDb{
			ID:          helper.GenId(),
			Uid:         data.UID,                      // 用户ID
			Username:    data.Username,                 // 用户名
			Phone:       data.Phone,                    //手机号
			ParentUid:   data.ParentUID,                // 上级UID
			ParentName:  data.ParentName,               // 上级用户名
			BillNo:      data.ID,                       // 活动ID
			Pid:         data.PID,                      // 活动ID
			Bonus:       bonusAmount.StringFixed(2),    // 奖金金额
			Locked:      turnoverAmount.StringFixed(2), // 奖金金额
			Multiple:    data.Multiple,                 // 打码倍数
			Turnover:    turnoverAmount.StringFixed(2), // 流水金额
			Finished:    "0",                           // 已完成流水金额
			State:       1,                             // 状态 1:未完成 2:已完成 3清零
			Plats:       "[]",                          // 打码流水计算场馆
			CreatedAt:   data.CreatedAt,                // 创建时间
			UpdatedAt:   data.CreatedAt,                // 更新时间
			Ty:          2,                             // 流水类型 1后台上分 2活动彩金
			Pname:       "",                            // 活动名
			UpdatedUid:  "0",                           //
			UpdatedName: "",
			CreatedName: "system",
		}
		_, err = b.Table(tx, "fb_members_turnover").Insert(&turnover)
		if err != nil {
			fmt.Println("ReceiveAppLoginSuperBonus Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		remarkJson, _ := helper.JsonMarshal(bonusRemark{
			BetAmount: data.BetAmount,
			Bonus:     data.Bonus,
			BonusRate: data.BonusRate,
		})

		_, err = b.Table(tx, "fb_promo_bonus").Insert(&PromoBonusDb{
			ID:          data.ID,            // 关联fb_promo_cq_nine_slot的主键（两个表主键一致）
			Uid:         data.UID,           // 用户ID
			Username:    data.Username,      // 用户名
			ParentUid:   data.ParentUID,     // 上级UID
			ParentName:  data.ParentName,    // 上级用户名
			ActivityId:  data.PID,           // 活动ID
			CashType:    4011,               // 活动类型：
			Bonus:       data.Bonus,         // 奖金金额
			Multiple:    data.Multiple,      // 打码倍数
			CreatedAt:   data.CreatedAt,     // 创建时间
			UpdatedAt:   data.CreatedAt,     // 创建时间
			ReviewState: 2,                  // 审核状态
			ReviewAt:    data.CreatedAt,     // 审核时间
			ReviewUid:   "0",                // 审核人uid
			ReviewName:  "system",           // 审核人名
			Remark:      string(remarkJson), // 备注
		})
		// 需要判断err
		if err != nil {
			fmt.Println("ReceiveAppLoginSuperBonus Claim promo bonus update err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		return nil
	})

	if err1 != nil {
		fmt.Println("ReceiveAppLoginSuperBonus Transaction err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err1
	}

	//if !onlineStatus {
	//	// 检查在线状态
	//	isOnline, err := red.Exists(ctx, "onlines:"+memberInfo.Uid).Result()
	//	if err != nil {
	//		log.Println("ConsumeBonusMq CheckMemberOnline err:", err)
	//	}
	//	onlineStatus = isOnline == 1
	//}
	//
	//if onlineStatus {
	//	// 通过uid推送给前端。前端需要两个参数：金钱、类型
	//	pubData := MqttPublishItem{
	//		CashType: 4011,
	//		Amount:   data.Bonus,
	//	}
	//	// 可以屏蔽错误，构建byte数据，供mqtt使用
	//	pubDataByte, _ := helper.JsonMarshal(pubData)
	//	topicId := "mqtt_bonus_notify_" + memberInfo.Uid
	//	err1 := mqt.Publish(ctx, topicId, pubDataByte, mqtt.AtLeastOnce)
	//	fmt.Println("ReceiveAppLoginSuperBonus NotifyMember err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	//}

	return nil
}

func ReceiveDepositBonus(db *sql.DB, red *redis.ClusterClient, memberInfo Member, depositInfo DepositDb) {
	var (
		curTime      = time.Now()
		depositAward PromoDepositAwardDb
		locFixed     = time.FixedZone("GMT", 8*3600)
		promo        PromoListDb
	)

	// 未接受充值返现直接return
	if depositInfo.ActivityId != 9 {
		fmt.Println("ReceiveDepositBonus 未接受充值返现 ", memberInfo.Uid, " Username ", memberInfo.Username, " id ", depositInfo.Id, " pid ", depositInfo.ActivityId)
		return
	}
	depositAmount, _ := decimal.NewFromString(depositInfo.Amount)
	if len(depositInfo.Id) <= 0 || !depositAmount.IsPositive() {
		fmt.Println("receiveDepositBonus select 无效充值数据 ", depositInfo.Id, "amount", depositInfo.Amount, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}

	bonusAmount := decimal.NewFromFloat(math.Min(2500, depositAmount.Mul(decimal.NewFromFloat(0.05)).InexactFloat64()))
	if !bonusAmount.IsPositive() {
		fmt.Println("receiveDepositBonus 礼金为空  bonus", depositAmount.InexactFloat64(), " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}

	conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.Eq("ty", 8),
	}
	// 从盲盒活动表中，查询当前活动
	_, err2 := b.Table(db, "fb_promo_list").Where(conds...).Limit(1).Select(&promo)
	if err2 != nil {
		fmt.Println("receiveDepositBonus  promo err", err2)
		return
	}

	// 没有活动，直接返回
	if len(promo.Id) <= 0 {
		log.Printf("receiveDepositBonus len(data.Id) <= 0 ")
		return
	}

	endAt := time.UnixMilli(int64(promo.EndAt))
	startAt := time.UnixMilli(int64(promo.StartAt))
	if time.Now().After(endAt) || time.Now().Before(startAt) {
		fmt.Println("receiveDepositBonus 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"))
		return
	}

	_, err := b.Table(db, "fb_promo_deposit_award").Fields("id").Where(b.Eq("id", depositInfo.Id)).Select(&depositAward)
	if err != nil {
		fmt.Println("receiveDepositBonus select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	if len(depositAward.ID) > 0 {
		fmt.Println("receiveDepositBonus 奖励已领取  username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	ymd, _ := strconv.Atoi(curTime.In(locFixed).Format("20060102"))
	data := PromoDepositAwardDb{
		ID:            depositInfo.Id,
		UID:           memberInfo.Uid,
		Username:      memberInfo.Username,
		Phone:         memberInfo.Phone,
		ParentUID:     memberInfo.ParentUid,
		ParentName:    memberInfo.ParentName,
		PID:           fmt.Sprintf("%d", depositInfo.ActivityId),
		Bonus:         bonusAmount.StringFixed(2),
		BetAmount:     "0",
		NetAmount:     "0",
		State:         2,
		CreatedAt:     curTime.UnixMilli(),
		BonusRate:     "0.05",
		DepositAmount: depositInfo.Amount,
		Ymd:           ymd,
		ReviewAt:      curTime.UnixMilli(),
		ReceivedAt:    curTime.UnixMilli(),
		Multiple:      "21",
	}

	depositLock := "r:u:" + depositInfo.Id
	isLocked, err := red.SetNX(ctx, depositLock, "1", time.Hour*24).Result()
	if err != nil || !isLocked {
		fmt.Println("receiveDepositBonus 已存在 Uid ", memberInfo.Uid, " Username ", memberInfo.Username, " depositInfo.Id ", depositInfo.Id)
		return
	}

	lockKey := fmt.Sprintf("r:%d:%s:%s", ymd, memberInfo.Uid, strings.ToLower(depositInfo.ChannelName))
	nums := red.Incr(ctx, lockKey).Val()
	if nums > 3 {
		fmt.Println("receiveDepositBonus-num 超出限制 nums:", nums, " lockKey ", lockKey, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_deposit_award").Insert(&data)
		if err != nil {
			fmt.Println("receiveDepositBonus Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		remark := fmt.Sprintf("单笔充值奖励(Pid:%s)奖励:%s", data.ID, bonusAmount.String())
		transArg := TransactionArg{
			Db:       db,
			Tx:       tx,
			Rdb:      red,
			CashType: TransactionPromoBonus,
			BillNo:   data.ID,
			Amount:   bonusAmount,
			Remark:   remark,
		}
		err = TransactionAdd(memberInfo, transArg)
		if err != nil {
			fmt.Println("receiveDepositBonus Claim TransactionAdd err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		multiple, err := decimal.NewFromString(data.Multiple)
		if err != nil {
			fmt.Println("receiveDepositBonus multiple err ", err, " Multiple ", data.Multiple)
			return err
		}

		turnoverAmount := bonusAmount.Mul(multiple)
		turnover := MembersTurnoverDb{
			ID:          helper.GenId(),
			Uid:         data.UID,                      // 用户ID
			Username:    data.Username,                 // 用户名
			Phone:       data.Phone,                    //手机号
			ParentUid:   data.ParentUID,                // 上级UID
			ParentName:  data.ParentName,               // 上级用户名
			BillNo:      data.ID,                       // 活动ID
			Pid:         data.PID,                      // 活动ID
			Bonus:       bonusAmount.StringFixed(2),    // 奖金金额
			Locked:      turnoverAmount.StringFixed(2), // 奖金金额
			Multiple:    data.Multiple,                 // 打码倍数
			Turnover:    turnoverAmount.StringFixed(2), // 流水金额
			Finished:    "0",                           // 已完成流水金额
			State:       1,                             // 状态 1:未完成 2:已完成 3清零
			Plats:       "[]",                          // 打码流水计算场馆
			CreatedAt:   data.CreatedAt,                // 创建时间
			UpdatedAt:   data.CreatedAt,                // 更新时间
			Ty:          2,                             // 流水类型 1后台上分 2活动彩金
			Pname:       "",                            // 活动名
			UpdatedUid:  "0",                           //
			UpdatedName: "",
			CreatedName: "system",
		}
		_, err = b.Table(tx, "fb_members_turnover").Insert(&turnover)
		if err != nil {
			fmt.Println("receiveDepositBonus Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		remarkJson, _ := helper.JsonMarshal(bonusRemark{
			BetAmount: data.BetAmount,
			Bonus:     data.Bonus,
			BonusRate: data.BonusRate,
		})

		_, err = b.Table(tx, "fb_promo_bonus").Insert(&PromoBonusDb{
			ID:          data.ID,            // 关联fb_promo_cq_nine_slot的主键（两个表主键一致）
			Uid:         data.UID,           // 用户ID
			Username:    data.Username,      // 用户名
			ParentUid:   data.ParentUID,     // 上级UID
			ParentName:  data.ParentName,    // 上级用户名
			ActivityId:  data.PID,           // 活动ID
			CashType:    PromoBonusDeposit,  // 活动类型：cq9
			Bonus:       data.Bonus,         // 奖金金额
			Multiple:    data.Multiple,      // 打码倍数
			CreatedAt:   data.CreatedAt,     // 创建时间
			UpdatedAt:   data.CreatedAt,     // 创建时间
			ReviewState: 2,                  // 审核状态
			ReviewAt:    data.CreatedAt,     // 审核时间
			ReviewUid:   "0",                // 审核人uid
			ReviewName:  "system",           // 审核人名
			Remark:      string(remarkJson), // 备注
		})
		// 需要判断err
		if err != nil {
			fmt.Println("receiveDepositBonus Claim promo bonus update err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		return nil
	})

	if err1 != nil {
		_ = red.Del(ctx, depositLock).Err()
		_ = red.Decr(ctx, lockKey).Err()
		fmt.Println("receiveDepositBonus Transaction err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

}

// RotateFirstDepositBonusCall 根据用户行为生成奖励记录
func RotateFirstDepositBonusCall(db *sql.DB, red *redis.ClusterClient, mqt *mqtt.Client, memberInfo Member, depositInfo DepositDb) (isDone bool, err error) {

	var (
		curTime      = time.Now()
		depositAward PromoRotateFirstDeposit
		locFixed     = time.FixedZone("GMT", 8*3600)
		promo        PromoListDb
		rotateRecord PromoRotateRecord
	)
	uidInt, _ := strconv.ParseInt(memberInfo.Uid, 10, 64)
	depositAmount, _ := decimal.NewFromString(depositInfo.Amount)
	if len(depositInfo.Id) <= 0 || depositAmount.LessThan(decimal.NewFromInt(500)) {
		fmt.Println("RotateFirstDepositBonusCall select 无效充值数据 ", depositInfo.Id, "amount", depositInfo.Amount, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return
	}

	// 未接受充值送免费旋转return
	if depositInfo.ActivityId != 12 {
		fmt.Println("RotateFirstDepositBonusCall 未接受充值送免费旋转 ", memberInfo.Uid, " Username ", memberInfo.Username, " id ", depositInfo.Id, " pid ", depositInfo.ActivityId)
		return
	}

	_, err = b.Table(db, "fb_promo_rotate_first_deposit").Fields("id").Where(b.Eq("uid", uidInt)).Select(&depositAward)
	if err != nil {
		fmt.Println("RotateFirstDepositBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	if len(depositAward.ID) > 0 {
		fmt.Println("RotateFirstDepositBonusCall 奖励已领取  username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.Eq("ty", 11),
	}
	// 从盲盒活动表中，查询当前活动
	_, err = b.Table(db, "fb_promo_list").Where(conds...).Limit(1).Select(&promo)
	if err != nil {
		fmt.Println("RotateFirstDepositBonusCall  promo err", err)
		return
	}

	// 没有活动，直接返回
	if len(promo.Id) <= 0 {
		log.Printf("RotateFirstDepositBonusCall len(data.Id) <= 0 ")
		return
	}

	endAt := time.UnixMilli(int64(promo.EndAt))
	startAt := time.UnixMilli(int64(promo.StartAt))
	if curTime.After(endAt) || curTime.Before(startAt) {
		fmt.Println("RotateFirstDepositBonusCall 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"))
		return
	}

	var (
		nums int64 = 50
		gear int64 = 1
	)
	if depositAmount.GreaterThanOrEqual(decimal.NewFromInt(1000)) {
		nums = 100
		gear = 2
	}

	_, err = b.Table(db, "fb_promo_rotate_record").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateRecord)
	if err != nil {
		fmt.Println("RotateFirstDepositBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

	ymd, _ := strconv.Atoi(curTime.In(locFixed).Format("20060102"))
	data := PromoRotateFirstDeposit{
		ID:            depositInfo.Id,
		Uid:           memberInfo.Uid,
		Username:      memberInfo.Username,
		Phone:         memberInfo.Phone,
		ParentUid:     memberInfo.ParentUid,
		ParentName:    memberInfo.ParentName,
		Pid:           "12",
		Bonus:         "0",
		BetAmount:     "0",
		NetAmount:     "0",
		State:         0,
		BonusRate:     "0",
		CreatedAt:     curTime.UnixMilli(),
		UpdatedAt:     curTime.UnixMilli(),
		Ymd:           int64(ymd),
		ReceivedAt:    curTime.UnixMilli(),
		ReviewAt:      curTime.UnixMilli(),
		Multiple:      "1",
		Number:        nums,
		UnusedNum:     nums,
		DepositAmount: depositAmount.String(),
		GameId:        "0",
		Gear:          gear,
	}

	multiple, err := decimal.NewFromString(data.Multiple)
	if err != nil {
		fmt.Println("RotateFirstDepositBonusCall multiple err ", err, " Multiple ", data.Multiple)
		return isDone, err
	}

	depositLock := "rotate:u:" + depositInfo.Uid
	isLocked, err := red.SetNX(ctx, depositLock, "1", time.Hour*24).Result()
	if err != nil || !isLocked {
		fmt.Println("RotateFirstDepositBonusCall 已存在 Uid ", memberInfo.Uid, " Username ", memberInfo.Username, " depositInfo.Id ", depositInfo.Id)
		return
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err := b.Table(tx, "fb_promo_rotate_first_deposit").Insert(&data)
		if err != nil {
			fmt.Println("RotateFirstDepositBonusCall Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		if len(rotateRecord.Uid) > 0 {
			_, err = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uidInt)).Update(b.V{
				"first_deposit_num":       data.Number,
				"first_deposit_total_num": data.Number,
				"total_num":               b.U(fmt.Sprintf("total_num+%d", data.Number)),
				"updated_at":              data.CreatedAt,
			})
		} else {
			rotateRecord.Id = helper.GenId()
			rotateRecord.Uid = data.Uid
			rotateRecord.FirstDepositNum = data.Number
			rotateRecord.CreatedAt = data.CreatedAt
			rotateRecord.Username = data.Username
			rotateRecord.Phone = data.Phone
			rotateRecord.ParentUid = data.ParentUid
			rotateRecord.ParentName = data.ParentName
			rotateRecord.NetAmount = "0"
			rotateRecord.Bonus = "0"
			rotateRecord.TotalNum = data.Number
			rotateRecord.FirstDepositTotalNum = data.Number
			_, err = b.Table(tx, "fb_promo_rotate_record").Insert(&rotateRecord)
		}

		if err != nil {
			fmt.Println("RotateFirstDepositBonusCall fb_promo_rotate_record err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		turnoverAmount := depositAmount.Mul(multiple)
		turnover := MembersTurnoverDb{
			ID:          helper.GenId(),
			Uid:         data.Uid,                      // 用户ID
			Username:    data.Username,                 // 用户名
			Phone:       data.Phone,                    //手机号
			ParentUid:   data.ParentUid,                // 上级UID
			ParentName:  data.ParentName,               // 上级用户名
			BillNo:      data.ID,                       // 活动ID
			Pid:         data.Pid,                      // 活动ID
			Bonus:       "0",                           // 奖金金额
			Locked:      turnoverAmount.StringFixed(2), // 奖金金额
			Multiple:    data.Multiple,                 // 打码倍数
			Turnover:    turnoverAmount.StringFixed(2), // 流水金额
			Finished:    "0",                           // 已完成流水金额
			State:       1,                             // 状态 1:未完成 2:已完成 3清零
			Plats:       "[]",                          // 打码流水计算场馆
			CreatedAt:   data.CreatedAt,                // 创建时间
			UpdatedAt:   data.CreatedAt,                // 更新时间
			Ty:          2,                             // 流水类型 1后台上分 2活动彩金
			Pname:       "",                            // 活动名
			UpdatedUid:  "0",                           //
			UpdatedName: "",
			CreatedName: "system",
		}
		_, err = b.Table(tx, "fb_members_turnover").Insert(&turnover)
		if err != nil {
			fmt.Println("receiveDepositBonus Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}
		return nil
	})

	if err1 != nil {
		_ = red.Del(ctx, depositLock).Err()
		fmt.Println("receiveDepositBonus Transaction err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return isDone, err1
	}
	isDone = true
	//// 检查在线状态
	//isOnline, err := red.Exists(ctx, "onlines:"+memberInfo.Uid).Result()
	//if err != nil {
	//	log.Println("receiveDepositBonus CheckMemberOnline err:", err)
	//}
	//
	//// 通过uid推送给前端
	//pubData := MqttRotatePublishItem{
	//	Ty:        11,
	//	Num:       nums,
	//	UnusedNum: nums,
	//	List: []MqttRotateGameItem{{
	//		GameId:     "17453879174946", // Super Ace 首存送免费旋转
	//		GameCode:   "jili_slot_super_ace_49",
	//		PlatformId: "201",
	//	}},
	//}
	//
	//pubDataByte, _ := helper.JsonMarshal(pubData)
	//if isOnline == 1 {
	//	topicId := "mqtt_rotate_notify_" + memberInfo.Uid
	//	err1 = mqt.Publish(ctx, topicId, pubDataByte, mqtt.AtLeastOnce)
	//	fmt.Println("receiveDepositBonus NotifyMember err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	//	return nil
	//}
	//
	//keys := "rotate_popup_" + memberInfo.Uid
	//red.LPush(ctx, keys, pubDataByte)
	//red.Expire(ctx, keys, time.Hour*24*30)

	return isDone, nil
}

// RotateRegKycBonusCall 当天注册并且kyc审核成功发放免费次数
func RotateRegKycBonusCall(db *sql.DB, red *redis.ClusterClient, mqt *mqtt.Client, memberInfo Member) (err error) {

	var (
		curTime            = time.Now()
		rotateRegKycRecord PromoRotateRegKyc
		locFixed           = time.FixedZone("GMT", 8*3600)
		promo              PromoListDb
		rotateRecord       PromoRotateRecord
		rotateKycKey       = fmt.Sprintf("rotate:kyc:num")
	)

	// 新手默认条件
	if memberInfo.CreatedAt <= 0 {
		m, err := MemberByCache(nil, red, memberInfo.Uid)
		if err != nil || len(m.Uid) <= 0 {
			m, err = MemberFlushOneExt(db, red, memberInfo.Uid)
			if err != nil {
				fmt.Println("TaskNewbieBonusCall get member err ", err, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
				return nil
			}
		}
		if len(m.Uid) > 0 {
			memberInfo = m
		}
	}
	timeDiff := math.Ceil(curTime.Sub(time.UnixMilli(memberInfo.CreatedAt)).Hours())
	if timeDiff > 24 {
		fmt.Println("RotateRegKycBonusCall 已超过当日", timeDiff, " uid ", memberInfo.Uid, " username ", memberInfo.Username)
		return nil
	}

	uidInt, _ := strconv.ParseInt(memberInfo.Uid, 10, 64)
	_, err = b.Table(db, "fb_promo_rotate_reg_kyc").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateRegKycRecord)
	if err != nil {
		fmt.Println("RotateRegKycBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	if len(rotateRegKycRecord.Uid) > 0 {
		fmt.Println("RotateRegKycBonusCall 奖励已领取  username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.Eq("ty", 10),
	}
	// 从盲盒活动表中，查询当前活动
	_, err = b.Table(db, "fb_promo_list").Where(conds...).Limit(1).Select(&promo)
	if err != nil {
		fmt.Println("RotateRegKycBonusCall  promo err", err)
		return
	}

	// 没有活动，直接返回
	if len(promo.Id) <= 0 {
		log.Printf("RotateRegKycBonusCall len(data.Id) <= 0 ")
		return
	}

	endAt := time.UnixMilli(int64(promo.EndAt))
	startAt := time.UnixMilli(int64(promo.StartAt))
	if curTime.After(endAt) || curTime.Before(startAt) {
		fmt.Println("RotateRegKycBonusCall 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"))
		return
	}

	_, err = b.Table(db, "fb_promo_rotate_record").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateRecord)
	if err != nil {
		fmt.Println("RotateRegKycBonusCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

	ymd, _ := strconv.Atoi(curTime.In(locFixed).Format("20060102"))
	data := PromoRotateRegKyc{
		Id:           helper.GenId(),
		Uid:          memberInfo.Uid,
		Username:     memberInfo.Username,
		Phone:        memberInfo.Phone,
		ParentUid:    memberInfo.ParentUid,
		ParentName:   memberInfo.ParentName,
		Pid:          "11",
		Bonus:        "0",
		BetAmount:    "0",
		NetAmount:    "0",
		State:        0,
		BonusRate:    "0",
		CreatedAt:    curTime.UnixMilli(),
		RegCreatedAt: memberInfo.CreatedAt,
		UpdatedAt:    curTime.UnixMilli(),
		Ymd:          int64(ymd),
		ReceivedAt:   curTime.UnixMilli(),
		ReviewAt:     curTime.UnixMilli(),
		Multiple:     "0",
		Number:       20,
		UnusedNum:    20,
		GameId:       "0",
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_rotate_reg_kyc").Insert(&data)
		if err != nil {
			fmt.Println("RotateRegKycBonusCall Claim turnover insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		if len(rotateRecord.Uid) > 0 {
			_, err = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uidInt)).Update(b.V{
				"kyc_num":       data.Number,
				"kyc_num_total": data.Number,
				"total_num":     b.U(fmt.Sprintf("total_num+%d", data.Number)),
				"updated_at":    data.CreatedAt,
			})
		} else {
			rotateRecord.Id = helper.GenId()
			rotateRecord.Uid = data.Uid
			rotateRecord.KycNum = data.Number
			rotateRecord.CreatedAt = data.CreatedAt
			rotateRecord.Username = data.Username
			rotateRecord.Phone = data.Phone
			rotateRecord.ParentUid = data.ParentUid
			rotateRecord.ParentName = data.ParentName
			rotateRecord.NetAmount = "0"
			rotateRecord.Bonus = "0"
			rotateRecord.KycNumTotal = data.Number
			rotateRecord.TotalNum = data.Number
			_, err = b.Table(tx, "fb_promo_rotate_record").Insert(&rotateRecord)
		}

		if err != nil {
			fmt.Println("RotateRegKycBonusCall fb_promo_rotate_record err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		return nil
	})

	if err1 != nil {
		fmt.Println("RotateRegKycBonusCall Transaction err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err1
	}
	err = red.IncrBy(ctx, rotateKycKey, 20).Err()
	if err != nil {
		fmt.Println("RotateRegKycBonusCall red.IncrBy err ", err)
		return err
	}

	// 检查在线状态
	isOnline, err := red.Exists(ctx, "onlines:"+memberInfo.Uid).Result()
	if err != nil {
		log.Println("receiveDepositBonus CheckMemberOnline err:", err)
	}

	// 通过uid推送给前端
	pubData := MqttRotatePublishItem{
		Id:        data.Id,
		Ty:        10,
		Num:       20,
		UnusedNum: 20,
		List: []MqttRotateGameItem{{
			GameId:     "17453879164351", // Super Ace 首存送免费旋转
			GameCode:   "jili_slot_fortune_gems_109",
			PlatformId: "201",
		}},
	}
	pubDataByte, _ := helper.JsonMarshal(pubData)
	if isOnline == 1 {
		topicId := "mqtt_rotate_notify_" + memberInfo.Uid
		err1 = mqt.Publish(ctx, topicId, pubDataByte, mqtt.AtLeastOnce)
		fmt.Println("RotateRegKycBonusCall NotifyMember err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return nil
	}
	keys := "rotate_popup_" + memberInfo.Uid
	red.LPush(ctx, keys, string(pubDataByte))
	red.Expire(ctx, keys, time.Hour*24*30)
	return nil
}

// kyc 送免费旋转
func RotateKycCall(db *sql.DB, red *redis.ClusterClient, mqt *mqtt.Client, memberInfo Member) (err error) {

	var (
		curTime         = time.Now()
		rotateKycRecord PromoRotateKyc
		locFixed        = time.FixedZone("GMT", 8*3600)
		promo           PromoListDb
		rotateRecord    PromoRotateRecord
		rotateKycKey    = fmt.Sprintf("rotate:kyc:pass:num")
		conf            PromConfig
		gameIds         []string
		gameList        []Game
	)

	uidInt, _ := strconv.ParseInt(memberInfo.Uid, 10, 64)
	_, err = b.Table(db, "fb_promo_rotate_kyc").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateKycRecord)
	if err != nil {
		fmt.Println("RotateKycCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	if len(rotateKycRecord.Uid) > 0 {
		fmt.Println("RotateKycCall 奖励已领取  username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return
	}

	promo = GetPromoCache(red, "19")
	/*conds := []interface{}{
		b.Eq("state", 1), // 开启中
		b.Eq("ty", 18),
	}
	// 从盲盒活动表中，查询当前活动
	_, err = b.Table(db, "fb_promo_list").Where(conds...).Limit(1).Select(&promo)
	if err != nil {
		fmt.Println("RotateKycCall  promo err", err)
		return
	}*/

	// 没有活动，直接返回
	if len(promo.Id) <= 0 || promo.State != 1 {
		log.Printf("RotateKycCall len(data.Id) <= 0 ")
		return
	}

	endAt := time.UnixMilli(int64(promo.EndAt))
	startAt := time.UnixMilli(int64(promo.StartAt))
	if curTime.After(endAt) || curTime.Before(startAt) {
		fmt.Println("RotateKycCall 活动已结束活未开始 ", startAt.Format("2006-01-02 15:04:05"), "~", endAt.Format("2006-01-02 15:04:05"))
		return
	}

	_, err = b.Table(db, "fb_promo_rotate_record").Fields("uid").Where(b.Eq("uid", uidInt)).Select(&rotateRecord)
	if err != nil {
		fmt.Println("RotateKycCall select err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
	}

	ymd, _ := strconv.Atoi(curTime.In(locFixed).Format("20060102"))

	err = helper.JsonUnmarshal([]byte(promo.Config), &conf)
	if err != nil {
		fmt.Println("RotateKycCall Config err ", err, " config ", promo.Config)
	}

	data := PromoRotateKyc{
		Id:           helper.GenId(),
		Uid:          memberInfo.Uid,
		Username:     memberInfo.Username,
		Phone:        memberInfo.Phone,
		ParentUid:    memberInfo.ParentUid,
		ParentName:   memberInfo.ParentName,
		Pid:          promo.Id,
		Pname:        promo.Name,
		Bonus:        "0",
		BetAmount:    "0",
		NetAmount:    "0",
		State:        0,
		BonusRate:    "0",
		CreatedAt:    curTime.UnixMilli(),
		RegCreatedAt: memberInfo.CreatedAt,
		UpdatedAt:    curTime.UnixMilli(),
		Ymd:          int64(ymd),
		ReceivedAt:   curTime.UnixMilli(),
		ReviewAt:     curTime.UnixMilli(),
		Multiple:     "0",
		Number:       conf.JiliNum,
		UnusedNum:    conf.JiliNum,
		GameId:       "0",
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_rotate_kyc").Insert(&data)
		if err != nil {
			fmt.Println("RotateKycCall insert err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		if len(rotateRecord.Uid) > 0 {
			_, err = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uidInt)).Update(b.V{
				"rotate_kyc_num":       data.Number,
				"rotate_kyc_num_total": data.Number,
				"total_num":            b.U(fmt.Sprintf("total_num+%d", data.Number)),
				"updated_at":           data.CreatedAt,
			})
		} else {
			rotateRecord.Id = helper.GenId()
			rotateRecord.Uid = data.Uid
			rotateRecord.RotateKycNum = int64(data.Number)
			rotateRecord.CreatedAt = data.CreatedAt
			rotateRecord.Username = data.Username
			rotateRecord.Phone = data.Phone
			rotateRecord.ParentUid = data.ParentUid
			rotateRecord.ParentName = data.ParentName
			rotateRecord.NetAmount = "0"
			rotateRecord.Bonus = "0"
			rotateRecord.RotateKycNumTotal = int64(data.Number)
			rotateRecord.TotalNum = int64(data.Number)
			_, err = b.Table(tx, "fb_promo_rotate_record").Insert(&rotateRecord)
		}

		if err != nil {
			fmt.Println("RotateKycCall fb_promo_rotate_record err ", err, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
			return err
		}

		return nil
	})

	if err1 != nil {
		fmt.Println("RotateKycCall Transaction err ", err1, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return err1
	}
	err = red.IncrBy(ctx, rotateKycKey, int64(data.Number)).Err()
	if err != nil {
		fmt.Println("RotateKycCall red.IncrBy err ", err)
		return err
	}

	// 检查在线状态
	isOnline, err := red.Exists(ctx, "onlines:"+memberInfo.Uid).Result()
	if err != nil {
		log.Println("RotateKycCall CheckMemberOnline err:", err)
	}

	// 获取游戏列表
	for _, v := range conf.GameList {
		gameIds = append(gameIds, v.Id)
	}
	_, err = b.Table(db, "fb_game_lists").
		Where(b.In("id", gameIds)).
		Fields("en_name", "img", "code", "game_id", "id", "platform_id").
		Limit(200).
		Select(&gameList)
	if err != nil {
		fmt.Println("RotateKycCall fb_game_lists err ", err)
	}
	// 通过uid推送给前端
	ty, _ := strconv.Atoi(data.Pid)
	pubData := MqttRotatePublishItem{
		Id:        data.Id,
		Ty:        ty,
		Num:       int64(data.Number),
		UnusedNum: int64(data.Number),
	}

	for _, v1 := range gameList {
		pubData.List = append(pubData.List, MqttRotateGameItem{
			GameId:     v1.Id,
			GameCode:   v1.Code,
			PlatformId: v1.PlatformId,
			Img:        v1.Img,
			Name:       v1.EnName,
		})
	}

	pubDataByte, _ := helper.JsonMarshal(pubData)
	if isOnline == 1 {
		//topicId := "mqtt_rotate_notify_" + memberInfo.Uid
		//err1 = mqt.Publish(ctx, topicId, pubDataByte, mqtt.AtLeastOnce)
		fmt.Println("RotateKycCall NotifyMember err ", err1, "pubData", pubData, " username ", memberInfo.Username, " uid ", memberInfo.Uid)
		return nil
	}
	keys := "rotate_popup_" + memberInfo.Uid
	red.LPush(ctx, keys, string(pubDataByte))
	red.Expire(ctx, keys, time.Hour*24*30)
	return nil
}

// Super Ace 首存送免费旋转
func rotateFirstDepositCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {

	// 指定游戏 Super Ace
	if gameId != "17453879174946" {
		return
	}
	var (
		data    PromoRotateFirstDeposit
		t       = b.Table(db, "fb_promo_rotate_first_deposit")
		curTime = time.Now()
	)

	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("state", 0)).Select(&data)
	if err != nil {
		fmt.Println("rotateFirstDepositCallExt select err ", err, " uid ", uidInt)
		return
	}

	// 旋转次数未使用完
	if data.UnusedNum > 0 {
		_, err = t.Where(b.Eq("uid", uidInt)).Update(b.V{
			"state":      1,
			"updated_at": curTime.UnixMilli(),
			"game_id":    gameId,
		})
		if err != nil {
			fmt.Println("rotateFirstDepositCallExt update err ", err, " uidInt ", uidInt)
			return
		}

		resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationFDepositBonus, data.ID)
		resp.UnusedNum = data.UnusedNum
		resp.State = data.State
		resp.BetAmount = "0.5"
		return
	}
	return
}

// Fortune Gems 注册-KYC送20次免费旋转
func rotateRegKycCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {

	// 指定游戏 Fortune Gems
	if gameId != "17453879164351" {
		return
	}
	var (
		rotateRegKycRecord PromoRotateRegKyc
		t                  = b.Table(db, "fb_promo_rotate_reg_kyc")
		curTime            = time.Now()
	)
	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("state", 0)).Select(&rotateRegKycRecord)
	if err != nil {
		fmt.Println("rotateRegKycCallExt select err ", err, " uidInt ", uidInt)
		return
	}

	// 旋转次数未使用完
	if rotateRegKycRecord.UnusedNum > 0 {
		_, err = t.Where(b.Eq("uid", uidInt)).Update(b.V{
			"state":      1,
			"updated_at": curTime.UnixMilli(),
			"game_id":    gameId,
		})
		if err != nil {
			fmt.Println("rotateRegKycCallExt update err ", err, " uidInt ", uidInt)
			return
		}

		resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationRegKycBonus, rotateRegKycRecord.Uid)
		resp.UnusedNum = rotateRegKycRecord.UnusedNum
		resp.State = rotateRegKycRecord.State
		resp.BetAmount = "0.5"
		return
	}
	return
}

func rotateDailyDepositCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {
	var (
		data    PromoRotateDailyDeposit
		t       = b.Table(db, "fb_promo_rotate_daily_deposit")
		curTime = time.Now()
		gameMap = map[string]struct{}{
			"17453878929602": {},
			"17453879254297": {},
			"17453878613662": {},
			"17453878619132": {},
			"17453879174946": {},
			"17453879164351": {},
		}
	)

	// 指定游戏
	if _, ok := gameMap[gameId]; !ok {
		return
	}

	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("state", 0)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("rotateDailyDepositCallExt select err ", err, " uid ", uidInt)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	idInt, _ := strconv.Atoi(data.ID)
	_, err = t.Where(b.Eq("id", idInt)).Update(b.V{
		"state":      1,
		"batch_no":   idInt,
		"updated_at": curTime.UnixMilli(),
		"game_id":    gameId,
	})
	if err != nil {
		fmt.Println("rotateDailyDepositCallExt update err ", err, " uidInt ", uidInt)
		return
	}
	resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationDepositAndBetBonus, data.ID)
	resp.UnusedNum = data.Number
	resp.BetAmount = "0.5"
	return
}

func GetPromoCache(red *redis.ClusterClient, id string) (data PromoListDb) {

	// 保存当前所有活动
	key := fmt.Sprintf("promo:%s", id)
	cacheByte, err := red.Get(ctx, key).Bytes()
	if err != nil {
		fmt.Println("PromoCacheList promo is empty err:", err)
		return
	}

	if len(cacheByte) <= 0 {
		fmt.Println("PromoCacheList promo is empty")
		return
	}
	err = cbor.Unmarshal(cacheByte, &data)
	if err != nil {
		fmt.Println("PromoCacheList promo is empty err:", err)
	}

	return
}

func RotateKycCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {
	var (
		data    PromoRotateKyc
		t       = b.Table(db, "fb_promo_rotate_kyc")
		curTime = time.Now()
		promo   PromoListDb
		conf    PromConfig
	)

	promo = GetPromoCache(red, "19")
	err = helper.JsonUnmarshal([]byte(promo.Config), &conf)
	if err != nil {
		return
	}
	ext := false
	for _, v := range conf.GameList {
		if v.Id == gameId {
			ext = true
		}
	}
	if !ext {
		return
	}

	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("state", 0)).Limit(1).Select(&data)
	fmt.Println("RotateKycCallExt-data err ", err, " --- ", gameId, " uidInt ", uidInt, "conf", conf)
	if err != nil {
		fmt.Println("RotateKycCallExt select err ", err, " uid ", uidInt)
		return
	}

	if len(data.Id) <= 0 {
		return
	}

	idInt, _ := strconv.Atoi(data.Id)
	_, err = t.Where(b.In("id", idInt)).Update(b.V{
		"state": 1,
		//"batch_no":   idInt,
		"updated_at": curTime.UnixMilli(),
		"game_id":    gameId,
	})
	if err != nil {
		fmt.Println("RotateKycCallExt update err ", err, " uidInt ", uidInt)
		return
	}
	//resp.RotateId = "kycRorate_" + data.Id
	resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationKyc, data.Id)
	resp.UnusedNum = int64(data.Number)
	resp.BetAmount = "0.5"
	return
}

func turntableRotateCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {
	var (
		data    PromoTurntableRewardRecordDb
		t       = b.Table(db, "fb_promo_turntable_reward_record")
		curTime = time.Now()
	)

	conf := TurntableGameList[gameId]
	if len(conf.Name) <= 0 {
		fmt.Println("turntableRotateCallExt-data --- ", gameId, " uidInt ", uidInt, " conf ", conf)
		return
	}

	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("reward_type", 3), b.Eq("rotation_state", 0)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("turntableRotateCallExt select err ", err, " uid ", uidInt)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	idInt, _ := strconv.Atoi(data.ID)
	_, err = t.Where(b.Eq("id", idInt)).Update(b.V{
		"rotation_state": 1,
		"updated_at":     curTime.UnixMilli(),
		"game_id":        gameId,
		"platform_id":    conf.Name,
	})
	if err != nil {
		fmt.Println("turntableRotateCallExt update err ", err, " uidInt ", uidInt)
		return
	}

	resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationTurntableBonus, data.ID)
	resp.UnusedNum = data.Number
	resp.BetAmount = conf.BetAmount
	return
}

func depositRotateCallExt(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {
	var (
		data       PromoDepositTiered
		t          = b.Table(db, "fb_promo_deposit_tiered")
		curTime    = time.Now()
		conf       = DepositLadderConf{}
		isGameOpen bool
	)

	_, err = t.Where(b.Eq("uid", uidInt), b.Gt("number", 0), b.Eq("rotation_state", 0)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("depositRotateCallExt select err ", err, " uid ", uidInt)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	promo, err := promoRedis(red, data.Pid)
	if err != nil {
		fmt.Println("depositRotateCallExt promoRedis err ", err, " uid ", uidInt, " data ", data)
		return
	}

	// 解析配置
	err = helper.JsonUnmarshal([]byte(promo.Config), &conf)
	if err != nil {
		fmt.Printf("DepositConf JsonUnmarshal conf 多存 err: %s data %s \n", err.Error(), promo.Config)
	}

	for _, v := range conf.RotateGame {
		if v == gameId {
			isGameOpen = true
			break
		}
	}
	if !isGameOpen {
		fmt.Println("depositRotateCallExt 游戏不支持 Game ", conf.RotateGame, " gameId", gameId, " uid ", uidInt, " data ", data)
		return
	}

	idInt, _ := strconv.Atoi(data.ID)
	_, err = t.Where(b.Eq("id", idInt)).Update(b.V{
		"rotation_state": 1,
		"updated_at":     curTime.UnixMilli(),
		"game_id":        gameId,
	})
	if err != nil {
		fmt.Println("depositRotateCallExt update err ", err, " uidInt ", uidInt)
		return
	}
	prefix := PromoRotationDepositDailyBonus
	switch data.Ty {
	case 19:
		prefix = PromoRotationDepositFirstBonus
	case 20:
		prefix = PromoRotationDepositRestoreBonus

	}

	if len(conf.RotateSingleBet) <= 0 {
		conf.RotateSingleBet = "0.5"
	}

	resp.RotateId = fmt.Sprintf("%d_%s", prefix, data.ID)
	resp.UnusedNum = data.Number
	resp.BetAmount = conf.RotateSingleBet
	return
}

func promoRedis(red *redis.ClusterClient, id string) (PromoListDb, error) {

	data := PromoListDb{}
	key := fmt.Sprintf("promo:%s", id)
	temp, err := red.Get(ctx, key).Bytes()
	if err != nil {
		return data, err
	}

	err = cbor.Unmarshal(temp, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func rotateTelemarketingCall(db *sql.DB, red *redis.ClusterClient, uidInt int64, gameId string) (resp UserRotateDetail, err error) {
	// 指定游戏
	if gameId != "17453879164351" {
		return
	}

	var (
		data    PromoRotateTelemarketing
		t       = b.Table(db, "fb_promo_rotate_telemarketing")
		curTime = time.Now()
	)
	_, err = t.Where(b.Eq("uid", uidInt), b.Eq("state", 0)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("rotateTelemarketingCall select err ", err, " uid ", uidInt)
		return
	}

	if len(data.ID) <= 0 {
		return
	}

	idInt, _ := strconv.Atoi(data.ID)
	_, err = t.Where(b.Eq("id", idInt)).Update(b.V{
		"state":      1,
		"updated_at": curTime.UnixMilli(),
		"game_id":    gameId,
	})
	if err != nil {
		fmt.Println("rotateDailyDepositCallExt update err ", err, " uidInt ", uidInt)
		return
	}

	resp.RotateId = fmt.Sprintf("%d_%s", PromoRotationTelemarketingBonus, data.ID)
	resp.UnusedNum = data.Number
	resp.BetAmount = "0.5"
	return
}

func getRotateKey(gameId string) string {
	// TODO 游戏旋转次数拉取幂等
	switch gameId {
	case "17453879164351": // Fortune Gems 注册-KYC送20次免费旋转
		return "1"
	case "17453879174946": // Super Ace 首存送免费旋转
		return "2"
	case "17453878929602", "17453879254297", "17453878613662", "17453878619132": // Super Ace Deluxe / Super Ace Joker /Fortune Gems 2 Fortune Gems 3
		return "3"
	default:
		return gameId
	}
}

func cancelRotateKycCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (ok bool, err error) {

	var (
		data    PromoRotateKyc
		t       = b.Table(db, "fb_promo_rotate_kyc")
		curTime = time.Now()
	)
	_, err = t.Where(b.Eq("id", rebateIdInt), b.Eq("state", 1)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("cancelRotateKycCall select err ", err, " uid ", uid)
		return
	}

	// 取消
	if data.State == 1 && data.UnusedNum > 0 && data.UnusedNum == data.Number {
		_, err = t.Where(b.Eq("id", rebateIdInt)).Update(b.V{
			"state": 0,
			//"batch_no":   "",
			"updated_at": curTime.UnixMilli(),
			"game_id":    -2,
		})
		if err != nil {
			fmt.Println("cancelRotateKycCall update err ", err, " uidInt ", uid)
			return
		}
		return true, nil
	}
	return
}

func cancelDailyRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (ok bool, err error) {
	var (
		data    PromoRotateDailyDeposit
		t       = b.Table(db, "fb_promo_rotate_daily_deposit")
		curTime = time.Now()
		gameMap = map[string]struct{}{
			"17453878929602": {},
			"17453879254297": {},
			"17453878613662": {},
			"17453878619132": {},
			"17453879174946": {},
			"17453879164351": {},
		}
	)

	// 指定游戏
	if _, okk := gameMap[gameId]; !okk {
		return
	}

	_, err = t.Where(b.Eq("id", rebateIdInt), b.Eq("state", 1)).Limit(1).Select(&data)
	if err != nil {
		fmt.Println("RotateRegKycBonusCall select err ", err, " uid ", uid)
		return
	}

	// 取消
	if data.State == 1 && data.UnusedNum > 0 && data.UnusedNum == data.Number {
		_, err = t.Where(b.Eq("id", rebateIdInt)).Update(b.V{
			"state":      0,
			"batch_no":   "",
			"game_id":    -2,
			"updated_at": curTime.UnixMilli(),
		})
		if err != nil {
			fmt.Println("RotateRegKycBonusCall update err ", err, " uidInt ", uid)
			return
		}
		return true, nil
	}
	return
}

func cancelTruncateRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (err error) {

	var (
		curTime = time.Now()
		conds   = []interface{}{
			b.Eq("id", rebateIdInt),
		}
		t      = b.Table(db, "fb_promo_turntable_reward_record")
		record = PromoTurntableRewardRecordDb{}
	)

	_, err = t.Where(conds...).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("CancelUserRotateNumCall ", uid, err)
		return
	}

	if len(record.ID) <= 0 {
		return nil
	}
	// 取消
	if record.RotationState == 1 && record.RotationNum > 0 && record.RotationNum == record.Number {
		_, err = t.Where(b.Eq("id", rebateIdInt)).Update(b.V{
			"rotation_state": 0,
			"game_id":        -2,
			"updated_at":     curTime.UnixMilli(),
		})
		if err != nil {
			fmt.Println("CancelUserRotateNumCall update err ", err, " uidInt ", uid)
			return
		}
	}
	return
}

func cancelTelemarketingRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (ok bool, err error) {

	// 指定游戏 Super Ace
	if gameId != "17453879164351" {
		return
	}
	var (
		dataTelemarketing PromoRotateTelemarketing
		t                 = b.Table(db, "fb_promo_rotate_telemarketing")
		curTime           = time.Now()
	)
	_, err = t.Where(b.Eq("id", rebateIdInt)).Limit(1).Select(&dataTelemarketing)
	if err != nil {
		fmt.Println("cancelTelemarketingRotateNumCall select err ", err, " uid ", uid)
		return
	}

	if dataTelemarketing.State == 1 && dataTelemarketing.UnusedNum > 0 && dataTelemarketing.UnusedNum == dataTelemarketing.Number {
		_, err = t.Where(b.Eq("id", rebateIdInt)).Update(b.V{
			"state":      0,
			"updated_at": curTime.UnixMilli(),
			"game_id":    -2,
		})
		if err != nil {
			fmt.Println("cancelTelemarketingRotateNumCall update err ", err, " uidInt ", uid)
			return
		}
		return true, nil
	}
	return
}

func cancelKycRegRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (ok bool, err error) {

	// 指定游戏 Super Ace
	if gameId != "17453879164351" {
		return
	}
	var (
		data    PromoRotateRegKyc
		curTime = time.Now()
	)
	kycReg := b.Table(db, "fb_promo_rotate_reg_kyc")
	_, err = kycReg.Where(b.Eq("uid", rebateIdInt)).Select(&data)
	if err != nil {
		fmt.Println("cancelKycRegRotateNumCall select err ", err, " uid ", uid)
		return
	}
	// 取消
	if data.State == 1 && data.UnusedNum > 0 && data.UnusedNum == data.Number {
		_, err = kycReg.Where(b.Eq("uid", rebateIdInt)).Update(b.V{
			"state":      0,
			"updated_at": curTime.UnixMilli(),
			"game_id":    -2,
		})
		if err != nil {
			fmt.Println("cancelKycRegRotateNumCall update err ", err, " uidInt ", uid)
			return
		}
		return true, nil
	}
	return
}

func cancelFirstDepositRotateNumCall(db *sql.DB, red *redis.ClusterClient, uid string, gameId string, rebateIdInt int64) (ok bool, err error) {

	// 指定游戏 Super Ace
	if gameId != "17453879174946" {
		return
	}
	var (
		data    PromoRotateFirstDeposit
		t       = b.Table(db, "fb_promo_rotate_first_deposit")
		curTime = time.Now()
	)
	_, err = t.Where(b.Eq("id", rebateIdInt)).Select(&data)
	if err != nil {
		fmt.Println("cancelFirstDepositRotateNumCall select err ", err, " uid ", uid)
		return
	}

	// 取消
	if data.State == 1 && data.UnusedNum > 0 && data.UnusedNum == data.Number {
		_, err = t.Where(b.Eq("id", rebateIdInt)).Update(b.V{
			"state":      0,
			"updated_at": curTime.UnixMilli(),
			"game_id":    -2,
		})
		if err != nil {
			fmt.Println("cancelFirstDepositRotateNumCall update err ", err, " uidInt ", uid)
			return
		}
		return true, nil

	}
	return
}

func rotateKycDecNumCallExt(db *sql.DB, red *redis.ClusterClient, uid int64, gameId string, rotateId int64, remain int64, netAmountFloat decimal.Decimal, billNoHash string) (decSuccess bool, err error) {
	var (
		curTime      = time.Now()
		rotateKycKey = fmt.Sprintf("rotate:kyc:pass:amount")
	)
	conds := []interface{}{
		b.Eq("id", rotateId),
	}
	t := b.Table(db, "fb_promo_rotate_kyc")
	record := PromoRotateKyc{}
	_, err = t.Where(conds...).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("rotateKycDecNumCallExt ", uid, err)
		return
	}

	if len(record.Id) <= 0 {
		return
	}
	data := b.V{
		"unused_num": remain,
		"net_amount": b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
		"updated_at": curTime.UnixMilli(),
	}
	if remain <= 0 {
		data["state"] = 2
		data["unused_num"] = 0
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_rotate_kyc").Where(b.Eq("uid", uid)).Update(data)
		if err != nil {
			fmt.Println("rotateKycDecNumCallExt", uid, record.Id, err.Error())
			return err
		}
		uidStr := strconv.FormatInt(uid, 10)
		_, err = b.Table(tx, "fb_promo_kyc_record").Insert(&KycRecord{
			Uid:      uidStr,
			RecordId: billNoHash,
		})

		_, err = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uid)).Update(b.V{
			"rotate_kyc_num": b.U("rotate_kyc_num-1"),
			"net_amount":     b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at":     curTime.UnixMilli(),
		})
		return err
	})

	if err1 != nil {
		fmt.Println("rotateDecNumCallExt Transaction err ", err1, " uid ", uid)
	}

	err1 = red.IncrByFloat(ctx, rotateKycKey, netAmountFloat.InexactFloat64()).Err()
	if err1 != nil {
		fmt.Println("rotateDecNumCallExt red.IncrByFloat err ", err1)
	}

	return true, err1
}

func rotateDecNumCall(db *sql.DB, red *redis.ClusterClient, uid int64, netAmountFloat decimal.Decimal, gameId string) (err error) {
	var curTime = time.Now()
	conds := []interface{}{
		b.Eq("uid", uid),
		b.Eq("state", 1),
		b.Eq("game_id", gameId),
		b.Gt("unused_num", 0),
	}
	t := b.Table(db, "fb_promo_rotate_daily_deposit")
	record := PromoRotateDailyDeposit{}
	_, err = t.Where(conds...).OrderBy("id asc").Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("rotateDecNumCall ", uid, err)
		return err
	}

	// TODO 二次查询
	if len(record.ID) <= 0 || record.UnusedNum <= 0 {
		_, err = t.Where(conds...).OrderBy("id asc").Limit(1).Select(&record)
		if err != nil && err != sql.ErrNoRows {
			fmt.Println("rotateDecNumCall 二次查询 ", uid, err)
			return err
		}
	}

	if len(record.ID) <= 0 {
		return nil
	}
	netAmounts, _ := decimal.NewFromString(record.NetAmount)

	data := b.V{
		"unused_num": record.UnusedNum - 1,
		"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
		"updated_at": curTime.UnixMilli(),
	}
	if (record.UnusedNum - 1) <= 0 {
		data["state"] = 2
		data["unused_num"] = 0
	}
	recordId, _ := strconv.ParseInt(record.ID, 10, 64)
	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_rotate_daily_deposit").Where(b.Eq("id", recordId)).Update(data)
		if err != nil {
			fmt.Println("rotateDecNumCall", uid, record.ID, err.Error())
			return err
		}

		_, err = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uid)).Update(b.V{
			"num":        b.U("num-1"),
			"net_amount": b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at": curTime.UnixMilli(),
		})
		return err
	})

	if err1 != nil {
		fmt.Println("rotateDecNumCall Transaction err ", err1, " uid ", uid)
	}
	return err1
}

func rotateDecNumCallExt(db *sql.DB, red *redis.ClusterClient, uid int64, netAmountFloat decimal.Decimal, gameId string, rotateId int64, remain int64) (decSuccess bool, err error) {
	var (
		curTime = time.Now()
		gameMap = map[string]struct{}{
			"17453878929602": {},
			"17453879254297": {},
			"17453878613662": {},
			"17453878619132": {},
			"17453879174946": {},
			"17453879164351": {},
		}
	)
	// 指定游戏
	if _, ok := gameMap[gameId]; !ok {
		return
	}
	conds := []interface{}{
		b.Eq("id", rotateId),
	}
	t := b.Table(db, "fb_promo_rotate_daily_deposit")
	record := PromoRotateDailyDeposit{}
	_, err = t.Where(conds...).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("rotateDecNumCallExt ", uid, err)
		return
	}

	if len(record.ID) <= 0 {
		return
	}
	netAmounts, _ := decimal.NewFromString(record.NetAmount)
	data := b.V{
		"unused_num": remain,
		"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
		"updated_at": curTime.UnixMilli(),
	}
	if remain <= 0 {
		data["state"] = 2
		data["unused_num"] = 0
	}

	err = b.Transaction(db, func(tx *sql.Tx) error {
		_, err1 := b.Table(tx, "fb_promo_rotate_daily_deposit").Where(b.Eq("id", rotateId)).Update(data)
		if err1 != nil {
			fmt.Println("rotateDecNumCallExt", uid, record.ID, err1.Error())
			return err1
		}

		_, err1 = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uid)).Update(b.V{
			"num":        b.U("num-1"),
			"net_amount": b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at": curTime.UnixMilli(),
		})
		return err1
	})

	if err != nil {
		fmt.Println("rotateDecNumCallExt Transaction err ", err, " uid ", uid)
		return
	}
	return true, nil
}

func turnTableRotateDecNumCallExt(db *sql.DB, red *redis.ClusterClient, uid int64, netAmountFloat decimal.Decimal, gameId string, rotateId int64, remain int64) (err error) {
	var curTime = time.Now()
	conds := []interface{}{
		b.Eq("id", rotateId),
	}
	t := b.Table(db, "fb_promo_turntable_reward_record")
	record := PromoTurntableRewardRecordDb{}
	_, err = t.Where(conds...).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("turnTableRotateDecNumCallExt ", uid, err)
		return err
	}

	if len(record.ID) <= 0 {
		return nil
	}
	netAmounts, _ := decimal.NewFromString(record.BetAmount)
	data := b.V{
		"rotation_num": remain,
		"bet_amount":   netAmounts.Add(netAmountFloat).StringFixed(2),
		"updated_at":   curTime.UnixMilli(),
	}
	if remain <= 0 {
		data["rotation_state"] = 2
		data["rotation_num"] = 0
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_turntable_reward_record").Where(b.Eq("id", rotateId)).Update(data)
		if err != nil {
			fmt.Println("turnTableRotateDecNumCallExt", uid, record.ID, err.Error())
			return err
		}
		turntableTy := "lucky"
		switch record.TurntableTy {
		case TurntableByRoyal:
			turntableTy = "royal"
		case TurntableByLegend:
			turntableTy = "legend"

		}

		_, err = b.Table(tx, "fb_promo_turntable_user_num").Where(b.Eq("uid", uid)).Update(b.V{
			turntableTy + "_rotation": b.U(turntableTy + "_rotation-1"),
			"net_amount":              b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at":              curTime.UnixMilli(),
		})
		return err
	})

	if err1 != nil {
		fmt.Println("turnTableRotateDecNumCallExt Transaction err ", err1, " uid ", uid)
	}
	return err1
}

func depositRotateDecNumCallExt(db *sql.DB, red *redis.ClusterClient, uid int64, netAmountFloat decimal.Decimal, gameId string, rotateId int64, remain int64) (err error) {
	var curTime = time.Now()
	conds := []interface{}{
		b.Eq("id", rotateId),
	}
	t := b.Table(db, "fb_promo_deposit_tiered")
	record := PromoDepositTiered{}
	_, err = t.Where(conds...).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("depositRotateDecNumCallExt ", uid, err)
		return err
	}

	if len(record.ID) <= 0 {
		return nil
	}
	netAmounts, _ := decimal.NewFromString(record.NetAmount)
	data := b.V{
		"unused_num": remain,
		"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
		"updated_at": curTime.UnixMilli(),
	}
	if remain <= 0 {
		data["rotation_state"] = 2
		data["unused_num"] = 0
	}

	err1 := b.Transaction(db, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_promo_deposit_tiered").Where(b.Eq("id", rotateId)).Update(data)
		if err != nil {
			fmt.Println("depositRotateDecNumCallExt", uid, record.ID, err.Error())
			return err
		}
		rotationType := "daily"
		switch record.Ty {
		case 19:
			rotationType = "first"
		case 20:
			rotationType = "restore"

		}

		_, err = b.Table(tx, "fb_promo_deposit_award_record").Where(b.Eq("uid", uid)).Update(b.V{
			rotationType + "_num": b.U(rotationType + "_num-1"),
			"net_amount":          b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at":          curTime.UnixMilli(),
		})
		return err
	})

	if err1 != nil {
		fmt.Println("depositRotateDecNumCallExt Transaction err ", err1, " uid ", uid)
	}
	return err1
}

// Super Ace 首存送免费旋转(扣减)
func decRotateFirstDepositCall(db *sql.DB,
	red *redis.ClusterClient,
	uidInt int64,
	gameId string,
	rotateIdInt int64,
	remain int64,
	netAmountFloat decimal.Decimal) (decSuccess bool, err error) {

	// 指定游戏 Super Ace
	if gameId != "17453879174946" {
		return
	}
	var (
		data    PromoRotateFirstDeposit
		t       = b.Table(db, "fb_promo_rotate_first_deposit")
		curTime = time.Now()
	)
	_, err = t.Where(b.Eq("id", rotateIdInt)).Select(&data)
	if err != nil {
		fmt.Println("decRotateFirstDepositCall select err ", err, " uid ", uidInt)
		return
	}

	if data.UnusedNum > 0 {
		netAmounts, _ := decimal.NewFromString(data.NetAmount)
		err = b.Transaction(db, func(tx *sql.Tx) error {
			_, err1 := b.Table(tx, "fb_promo_rotate_first_deposit").Where(b.Eq("id", rotateIdInt)).Update(b.V{
				"unused_num": remain,
				"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
				"updated_at": curTime.UnixMilli(),
			})

			if err1 != nil {
				return err1
			}

			_, err1 = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uidInt)).Update(b.V{
				"first_deposit_num": remain,
				"net_amount":        b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
				"updated_at":        curTime.UnixMilli(),
			})
			return err1
		})

		if err != nil {
			fmt.Println("decRotateFirstDepositCall err ", err, " rotateIdInt ", rotateIdInt)
			return
		}
		return true, nil
	}
	return
}

// Fortune Gems 注册-KYC送20次免费旋转(扣减)
func decRotateRegKycCall(db *sql.DB,
	red *redis.ClusterClient,
	uidInt int64,
	gameId string,
	rotateIdInt int64,
	remain int64,
	netAmountFloat decimal.Decimal) (decSuccess bool, err error) {

	// 指定游戏 Fortune Gems
	if gameId != "17453879164351" {
		return
	}
	var (
		data         PromoRotateRegKyc
		t            = b.Table(db, "fb_promo_rotate_reg_kyc")
		rotateKycKey = fmt.Sprintf("rotate:kyc:amount")
		curTime      = time.Now()
	)

	_, err = t.Where(b.Eq("uid", uidInt)).Select(&data)
	if err != nil {
		fmt.Println("decRotateRegKycCall select err ", err, " uid ", uidInt)
		return
	}

	if data.UnusedNum > 0 {
		netAmounts, _ := decimal.NewFromString(data.NetAmount)
		err = b.Transaction(db, func(tx *sql.Tx) error {
			_, err1 := b.Table(tx, "fb_promo_rotate_reg_kyc").Where(b.Eq("uid", uidInt)).Update(b.V{
				"unused_num": remain,
				"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
				"updated_at": curTime.UnixMilli(),
			})

			if err1 != nil {
				return err1
			}

			_, err1 = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uidInt)).Update(b.V{
				"kyc_num":    remain,
				"net_amount": b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
				"updated_at": curTime.UnixMilli(),
			})
			return err1
		})

		if err != nil {
			fmt.Println("decRotateRegKycCall Transaction err ", err, " uid ", uidInt)
			return
		}

		err1 := red.IncrByFloat(ctx, rotateKycKey, netAmountFloat.InexactFloat64()).Err()
		if err1 != nil {
			fmt.Println("decRotateRegKycCall red.IncrByFloat err ", err1)
		}
		return true, nil
	}
	return
}

// 电销(扣减)
func decRotateTelemarketingCall(db *sql.DB,
	red *redis.ClusterClient,
	uid int64,
	gameId string,
	rotateId int64,
	remain int64,
	netAmountFloat decimal.Decimal) (decSuccess bool, err error) {

	// 指定游戏 Fortune Gems
	if gameId != "17453879164351" {
		return
	}

	var (
		record  = PromoRotateTelemarketing{}
		tt      = b.Table(db, "fb_promo_rotate_telemarketing")
		curTime = time.Now()
	)

	// 电销扣减
	_, err = tt.Where(b.Eq("id", rotateId)).Limit(1).Select(&record)
	if err != nil && err != sql.ErrNoRows {
		fmt.Println("DecUserRotateNumCall 电销扣减 fb_promo_rotate_telemarketing ", uid, err)
		return
	}

	if len(record.ID) <= 0 {
		return
	}
	netAmounts, _ := decimal.NewFromString(record.NetAmount)
	data := b.V{
		"unused_num": remain,
		"net_amount": netAmounts.Add(netAmountFloat).StringFixed(2),
		"updated_at": curTime.UnixMilli(),
	}
	if remain <= 0 {
		data["state"] = 2
		data["unused_num"] = 0
	}
	err = b.Transaction(db, func(tx *sql.Tx) error {
		_, err1 := b.Table(tx, "fb_promo_rotate_telemarketing").Where(b.Eq("id", rotateId)).Update(data)
		if err1 != nil {
			return err1
		}

		_, err1 = b.Table(tx, "fb_promo_rotate_record").Where(b.Eq("uid", uid)).Update(b.V{
			"telemarketing_num": b.U("telemarketing_num-1"),
			"net_amount":        b.U(fmt.Sprintf("net_amount+%s", netAmountFloat.StringFixed(2))),
			"updated_at":        curTime.UnixMilli(),
		})
		return err1
	})

	if err != nil {
		fmt.Println("decRotateTelemarketingCall Transaction err ", err, " uid ", uid)
		return
	}
	return true, nil
}
