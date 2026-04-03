package modules

import (

	// "github.com/sqids/sqids-go"
	"time"
)

// InviteFriends 邀请好友表
type InviteFriends struct {
	Uid              string    `json:"uid" borm:"uid" db:"uid"`
	Username         string    `json:"username" borm:"username" db:"uid"`                                 // 用户名
	Phone            string    `json:"phone" borm:"phone" db:"uid"`                                       // 手机号
	ParentUid        string    `json:"parent_uid" borm:"parent_uid" db:"uid"`                             // 父级代理id
	ParentSharedCode string    `json:"parent_shared_code" borm:"parent_shared_code" db:"uid"`             // 父级邀请码
	ParentS1Uid      string    `json:"parent_s1_uid" borm:"parent_s1_uid" db:"parent_s1_uid"`             // 父级上级id
	ParentS2Uid      string    `json:"parent_s2_uid" borm:"parent_s2_uid" db:"parent_s2_uid"`             // 父级上上级id
	DeviceNumber     string    `json:"device_number" borm:"device_number" db:"device_number"`             // 登录设备号
	State            int64     `json:"state" borm:"state" db:"state"`                                     // 1=有效 2=命中风控 3完成好友
	FriendsNum       int64     `json:"friends_num" borm:"friends_num" db:"friends_num"`                   // 好友数量
	IsDepositFinish  int64     `json:"is_deposit_finish" borm:"is_deposit_finish" db:"is_deposit_finish"` // 0未完成,1已完成
	IsBetFinish      int64     `json:"is_bet_finish" borm:"is_bet_finish" db:"is_bet_finish"`             // 0未完成,1已完成
	CreatedAt        int64     `json:"created_at" borm:"created_at" db:"created_at"`                      // 创建时间
	CreatedTime      time.Time `json:"created_time" borm:"created_time" db:"created_time"`                // 分区时间戳(等于created_at)
	CreatedIp        string    `json:"created_ip" borm:"created_ip" db:"created_ip"`                      // 创建ip
}

// InviteFriendsBaseReward 邀请好友基础奖励表
type InviteFriendsBaseReward struct {
	Uid          string `json:"uid" borm:"uid"`
	Username     string `json:"username" borm:"username"`           // 用户名
	Phone        string `json:"phone" borm:"phone"`                 // 手机号
	ParentUid    string `json:"parent_uid" borm:"parent_uid"`       // 父级id
	ParentName   string `json:"parent_name" borm:"parent_name"`     // 父级名称
	NumberTicket int64  `json:"number_ticket" borm:"number_ticket"` // 抽奖券
	Ty           int64  `json:"ty" borm:"ty"`                       // 类型
	Bonus        string `json:"bonus" borm:"bonus"`                 // 彩金
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
}

// InviteFriendsUpgradeReward 邀请好友升级奖励表
type InviteFriendsUpgradeReward struct {
	Uid          string `json:"uid" borm:"uid"`
	Username     string `json:"username" borm:"username"`           // 用户名
	Phone        string `json:"phone" borm:"phone"`                 // 手机号
	ParentUid    string `json:"parent_uid" borm:"parent_uid"`       // 父级id
	Level        int64  `json:"level" borm:"level"`                 // 等级
	NumberTicket int64  `json:"number_ticket" borm:"number_ticket"` // 抽奖券
	Ty           int64  `json:"ty" borm:"ty"`                       // 类型
	Bonus        string `json:"bonus" borm:"bonus"`                 // 彩金
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
}

// InviteFriendsSettlementCommission 邀请好友结算佣金表
type InviteFriendsSettlementCommission struct {
	ID               string `json:"id" borm:"id" db:"id"`
	Uid              string `json:"uid" borm:"uid" db:"uid"`                                           // 结算用户
	Days             int64  `json:"days" borm:"days" db:"days"`                                        // 日期
	Username         string `json:"username" borm:"username" db:"username"`                            // 用户名
	Phone            string `json:"phone" borm:"phone" db:"phone"`                                     // 手机号
	ParentUid        string `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`                      // 父级id
	ParentName       string `json:"parent_name" borm:"parent_name" db:"parent_name"`                   // 父级名称
	SuperiorUid      string `json:"superior_uid" borm:"superior_uid" db:"superior_uid"`                // 父级上级id
	SuperiorName     string `json:"superior_name" borm:"superior_name" db:"superior_name"`             // 父级上级名称
	NumberTicket     int64  `json:"number_ticket" borm:"number_ticket" db:"number_ticket"`             // 抽奖券
	Ty               int64  `json:"ty" borm:"ty" db:"ty"`                                              // 类型 0自己,1一级,2 二级
	InvitedNum       int64  `json:"invited_num" borm:"invited_num" db:"invited_num"`                   // 被邀请人数
	RewardLevel      int64  `json:"reward_level" borm:"reward_level" db:"reward_level"`                // 奖励等级
	DepositAmount    string `json:"deposit_amount" borm:"deposit_amount" db:"deposit_amount"`          // 充值金额
	BetAmount        string `json:"bet_amount" borm:"bet_amount" db:"bet_amount"`                      // 有效投注
	SettlementAmount string `json:"settlement_amount" borm:"settlement_amount" db:"settlement_amount"` // 排除游戏可结算金额
	CommissionAmount string `json:"commission_amount" borm:"commission_amount" db:"commission_amount"` // 佣金
	DeclineRate      string `json:"decline_rate" borm:"decline_rate" db:"decline_rate"`                // 递减率
	ActualAmount     string `json:"actual_amount" borm:"actual_amount" db:"actual_amount"`             // 佣金*递减率
	ParentAmount     string `json:"parent_amount" borm:"parent_amount" db:"parent_amount"`             // 二级佣金=佣金*递减率
	SuperiorAmount   string `json:"superior_amount" borm:"superior_amount" db:"superior_amount"`       // 三级佣金=佣金*(递减率*递减率)
	ClacConf         string `json:"clac_conf" borm:"clac_conf" db:"clac_conf"`                         // 配置
	CreatedAt        int64  `json:"created_at" borm:"created_at" db:"created_at"`                      // 创建时间
}

//
//func GenerateShareCode(userID uint64) string {
//	var (
//		// 使用不易混淆的字符集（排除 0O1Il 等）
//		charset = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
//		salt    = "filbet"
//		length  = 8
//	)
//	// 1. ID + 盐 做哈希（增加扩散，防止连续ID产生连续码）
//	data := fmt.Sprintf("%d:%s", userID, salt)
//	hash := sha256.Sum256([]byte(data))
//	hashStr := hex.EncodeToString(hash[:])
//
//	// 2. 用哈希值映射到字符集（类似 base62，但更均匀）
//	var code strings.Builder
//	for i := 0; i < length; i++ {
//		idx := (int(hashStr[i%len(hashStr)]) + i) % len(charset)
//		code.WriteByte(charset[idx])
//	}
//	return code.String()
//}
//
//// GenerateShareCode uid（雪花ID）→ 邀请码
//func GenerateShareCode(uid uint64) (string, error) {
//	s, err := sqids.New(sqids.Options{
//		MinLength: 8,
//		Salt:      "filbet", // 盐值越复杂，生成的码看起来越“随机”
//	})
//	if err != nil {
//		return "", err
//	}
//
//	if uid == 0 {
//		return "", errors.New("uid 不能为 0")
//	}
//	code, err := s.Encode([]uint64{uid})
//	if err != nil {
//		return "", fmt.Errorf("invitation code failed: %w", err)
//	}
//	return code, nil
//}
//
//// DecodeShareCode 邀请码 → uid（雪花ID）
//func DecodeShareCode(code string) (uint64, error) {
//	s, err := sqids.New(sqids.Options{
//		MinLength: 8,
//		Salt:      "filbet", // 盐值越复杂，生成的码看起来越“随机”
//	})
//	if err != nil {
//		return 0, err
//	}
//	if code == "" {
//		return 0, errors.New("code is empty")
//	}
//
//	numbers := s.Decode(code)
//	if len(numbers) == 0 {
//		return 0, errors.New("Invalid code")
//	}
//
//	return numbers[0], nil
//}
