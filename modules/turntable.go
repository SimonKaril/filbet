package modules

// PromoTurntableRewardRecordDb 每日获取转盘次数
type PromoTurntableRewardRecordDb struct {
	ID            string `json:"id" borm:"id"  db:"id" `
	Uid           string `json:"uid" borm:"uid" db:"uid"`                            // 用户ID
	Username      string `json:"username" borm:"username" db:"username"`             // 用户名
	Phone         string `json:"phone" borm:"phone" db:"phone"`                      // 手机号
	ParentUid     string `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`       // 上级UID
	ParentName    string `json:"parent_name" borm:"parent_name" db:"parent_name"`    // 上级用户名
	Vip           string `json:"vip" borm:"vip"  db:"vip"`                           // vip等级
	TurntableTy   int64  `json:"turntable_ty" borm:"turntable_ty" db:"turntable_ty"` // 转盘类型
	Pid           string `json:"pid" borm:"pid" db:"pid"`                            // 活动ID
	State         int64  `json:"state" borm:"state" db:"state"`                      // 状态 1:结算发放 2:旋转消耗 3:失效销毁
	CreatedAt     int64  `json:"created_at" borm:"created_at" db:"created_at"`       // 创建时间
	UpdatedAt     int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`       // 更新时间
	Ymd           int64  `json:"ymd" borm:"ymd" db:"ymd"`                            // 20060102
	Number        int64  `json:"number" borm:"number" db:"number"`
	RewardId      string `json:"reward_id" borm:"reward_id" db:"reward_id"`
	RotationNum   int64  `json:"rotation_num" borm:"rotation_num" db:"rotation_num"`
	RotationState int64  `json:"rotation_state" borm:"rotation_state" db:"rotation_state"`
	BetAmount     string `json:"bet_amount" borm:"bet_amount" db:"bet_amount"`
	RewardBonus   string `json:"reward_bonus" borm:"reward_bonus" db:"reward_bonus"`
	RewardName    string `json:"reward_name" borm:"reward_name" db:"reward_name"`
	RewardCond    string `json:"reward_cond" borm:"reward_cond" db:"reward_cond"`
	RotationTime  int64  `json:"rotation_time" borm:"rotation_time" db:"rotation_time"`
	GameId        string `json:"game_id" borm:"game_id" db:"game_id"`
	PlatformId    string `json:"platform_id" borm:"platform_id" db:"platform_id"`
	RewardType    int64  `json:"reward_type" borm:"reward_type" db:"reward_type"`
	Multiple      string `json:"multiple" borm:"multiple" db:"multiple"`
	IsControl     int64  `json:"is_control" borm:"is_control" db:"is_control"`
	SiteId        int64  `json:"site_id" borm:"site_id" db:"site_id"`
	BatchNo       string `json:"batch_no" borm:"batch_no" db:"batch_no"`
	ActivityName  string `json:"activity_name"`
}

// PromoTurntableNumTransaction 获取转盘次数帐变
type PromoTurntableNumTransactionDb struct {
	ID           string                 `json:"id" borm:"id" db:"id"`
	BillNo       string                 `json:"bill_no" borm:"bill_no" db:"bill_no"`                   // bill_no
	Pid          string                 `json:"pid" borm:"pid" db:"pid"`                               // 活动ID
	Uid          string                 `json:"uid" borm:"uid" db:"uid"`                               // 用户ID
	Vip          string                 `json:"vip" borm:"vip" db:"vip"`                               // vip等级
	Username     string                 `json:"username" borm:"username" db:"username"`                // 用户名
	Phone        string                 `json:"phone" borm:"phone" db:"phone"`                         // phone
	CashType     TurntableCashTypeConst `json:"cash_type" borm:"cash_type" db:"cash_type"`             // 帐变类型
	BusinessType TurntableTypeConst     `json:"business_type" borm:"business_type" db:"business_type"` // 业务类型
	Symbol       int64                  `json:"symbol" borm:"symbol" db:"symbol"`                      // 符号1加，2减
	Num          int64                  `json:"num" borm:"num" db:"num"`                               // 账变数量
	BeforeNum    int64                  `json:"before_num" borm:"before_num" db:"before_num"`          // 账变前的数量
	AfterNum     int64                  `json:"after_num" borm:"after_num" db:"after_num"`             // 账变后的数量
	CreatedAt    int64                  `json:"created_at" borm:"created_at" db:"created_at"`          // 帐变时间
	Remark       string                 `json:"remark" borm:"remark" db:"remark"`                      // 备注
	OperatorUid  string                 `json:"operator_uid" borm:"operator_uid" db:"operator_uid"`    // 操作人uid
	OperatorName string                 `json:"operator_name" borm:"operator_name" db:"operator_name"` // 操作人
	SiteId       int64                  `json:"site_id" borm:"site_id" db:"site_id"`
	ActivityName string                 `json:"activity_name"`
}

// 转盘奖励商品
type PromoTurntableRewardProductsDb struct {
	ID                string `json:"id" borm:"id"`
	GoodsName         string `json:"goods_name" borm:"goods_name"`                 // 商品名称
	TurntableTy       int64  `json:"turntable_ty" borm:"turntable_ty"`             // 转盘类型
	Pid               string `json:"pid" borm:"pid"`                               // 转盘活动ID
	Image             string `json:"image" borm:"image"`                           // 商品图片
	GoodsType         int64  `json:"goods_type" borm:"goods_type"`                 // 商品类型
	GoodsNum          int64  `json:"goods_num" borm:"goods_num"`                   // 商品数量
	State             int64  `json:"state" borm:"state"`                           // 1开启，2关闭
	Sort              int64  `json:"sort" borm:"sort"`                             // 排序
	IsControl         int64  `json:"is_control" borm:"is_control"`                 // 排序
	GuaranteedMinimum int64  `json:"guaranteed_minimum" borm:"guaranteed_minimum"` // 排序
	Bonus             string `json:"bonus" borm:"bonus"`                           // 礼金
	TheoreticalRate   string `json:"theoretical_rate" borm:"theoretical_rate"`     // 理论中奖率
	ActualRate        string `json:"actual_rate" borm:"actual_rate"`               // 实际中奖率
	CreatedAt         int64  `json:"created_at" borm:"created_at"`                 // 创建时间
	UpdatedAt         int64  `json:"updated_at" borm:"updated_at"`                 // 变更时间
	WinRange          int64  `json:"win_range" borm:"win_range"`                   // 中奖范围
	RotationNum       int64  `json:"rotation_num" borm:"rotation_num"`             // rotation_num
	OperatorUid       string `json:"operator_uid" borm:"operator_uid"`             // 操作人uid
	OperatorName      string `json:"operator_name" borm:"operator_name"`           // 操作人
	Config            string `json:"config" borm:"config"`                         // config
}

// PromoTurntableUserNumDb 用户转盘剩余数量
type PromoTurntableUserNumDb struct {
	ID                  string `json:"id" borm:"id"`
	Uid                 string `json:"uid" borm:"uid"`                                     // uid
	Username            string `json:"username" borm:"username"`                           // 用户名
	Phone               string `json:"phone" borm:"phone"`                                 // phone
	LuckyNum            int64  `json:"lucky_num" borm:"lucky_num"`                         // 幸运转盘数量
	LuckyNumTotal       int64  `json:"lucky_num_total" borm:"lucky_num_total"`             // 幸运转盘总数量
	LuckyDestroy        int64  `json:"lucky_destroy" borm:"lucky_destroy"`                 // 幸运转盘总数量
	RoyalNum            int64  `json:"royal_num" borm:"royal_num"`                         // 皇家转盘数量
	RoyalNumTotal       int64  `json:"royal_num_total" borm:"royal_num_total"`             // 皇家转盘总数量
	RoyalDestroy        int64  `json:"royal_destroy" borm:"royal_destroy"`                 // 皇家转盘总数量
	LegendNum           int64  `json:"legend_num" borm:"legend_num"`                       // 传奇转盘数量
	LegendNumTotal      int64  `json:"legend_num_total" borm:"legend_num_total"`           // 传奇转盘总数量
	LegendDestroy       int64  `json:"legend_destroy" borm:"legend_destroy"`               // 传奇转盘总数量
	Bonus               string `json:"bonus" borm:"bonus"`                                 // 转盘获取礼金数量
	LastTransId         string `json:"last_trans_id" borm:"last_trans_id"`                 // last_trans_id
	Config              string `json:"config" borm:"config"`                               // config
	CreatedAt           int64  `json:"created_at" borm:"created_at"`                       // 创建时间
	UpdatedAt           int64  `json:"updated_at" borm:"updated_at"`                       // 更新时间
	LuckyRotation       int64  `json:"lucky_rotation" borm:"lucky_rotation"`               // 幸运转盘数量
	LuckyRotationTotal  int64  `json:"lucky_rotation_total" borm:"lucky_rotation_total"`   // 幸运转盘总数量
	RoyalRotation       int64  `json:"royal_rotation" borm:"royal_rotation"`               // 幸运转盘数量
	RoyalRotationTotal  int64  `json:"royal_rotation_total" borm:"royal_rotation_total"`   // 幸运转盘总数量
	LegendRotation      int64  `json:"legend_rotation" borm:"legend_rotation"`             // 幸运转盘数量
	LegendRotationTotal int64  `json:"legend_rotation_total" borm:"legend_rotation_total"` // 幸运转盘总数量
	NetAmount           string `json:"net_amount" borm:"net_amount"`                       // net_amount
	LastRewardId        string `json:"last_reward_id" borm:"last_reward_id"`               // 幸运转盘总数量
}
