package modules

type CHANNEL_TYPE = string

// 投放渠道枚举
const (
	CHANNEL_FACEBOOK  CHANNEL_TYPE = "FACEBOOK"
	CHANNEL_GOOGLE    CHANNEL_TYPE = "GOOGLE"
	CHANNEL_ADJUST    CHANNEL_TYPE = "ADJUST"
	CHANNEL_ENGAGELAB CHANNEL_TYPE = "ENGAGELAB"
)

type EVENT_TYPE = string

const (
	REGISTER_SUCCESS_EVENT      EVENT_TYPE = "register_success_event"
	ADD_TO_CART__EVENT          EVENT_TYPE = "add_to_cart_event"
	FIRST_DEPOSIT_EVENT         EVENT_TYPE = "first_deposit_event"
	SECOND_DEPOSIT_EVENT        EVENT_TYPE = "second_deposit_event"
	THIRD_DEPOSIT_EVENT         EVENT_TYPE = "third_deposit_event"
	FIRST_WITHD_EVENT           EVENT_TYPE = "first_withdraw_event"
	LOGIN_SUCCESS_EVENT         EVENT_TYPE = "login_success_event"
	LOGIN_FIRST_EVENT           EVENT_TYPE = "login_first_event"
	SUBMITS_KYC_EVENT           EVENT_TYPE = "submits_kyc_event"
	KYC_RESULT_EVENT            EVENT_TYPE = "kyc_result_event"
	TOP_UP_EVENT                EVENT_TYPE = "top_up_event"
	APPLY_WITHDRAWAL_EVENT      EVENT_TYPE = "apply_withdrawal_event"
	WITHDRAWAL_RESULT_EVENT     EVENT_TYPE = "withdrawal_result_event"
	BONUS_AMOUNT_CREDITED_EVENT EVENT_TYPE = "bonus_amount_credited_event"
	BET_SUCCESSFUL_EVENT        EVENT_TYPE = "bet_successful_event"
	ORDER_SETTLEMENT_EVENT      EVENT_TYPE = "order_settlement_event"
	PURCHASE_EVENT              EVENT_TYPE = "purchase_event"
	DEPOSIT_EVENT               EVENT_TYPE = "deposit_event"
	VIP_UPGRADE_EVENT           EVENT_TYPE = "vip_upgrade_event"
	INVITE_REGISTERED_EVENT     EVENT_TYPE = "invite_registered_event"
	INVITING_REWARD_EVENT       EVENT_TYPE = "inviting_reward_event"
	DAILY_SLOT_RANKING_EVENT    EVENT_TYPE = "daily_slot_ranking_event"
	COMMISSION_RECEIVED_EVENT   EVENT_TYPE = "commission_received_event"

	// 其它不用上报的事件
	MEMBER_TOTAL_REPORT_EVENT EVENT_TYPE = "member_total_report_event"
	MEMBER_DAY_REPORT_EVENT   EVENT_TYPE = "member_day_report_event"
	MEMBER_STATE_CHANGE_EVENT EVENT_TYPE = "member_state_change_event"
)

type EventToken struct {
	RegisterSuccessEvent     string `json:"register_success_event"`      // 注册事件
	AddToCartEvent           string `json:"add_to_cart_event"`           // 加入购物车(拉起充值订单)
	FirstDepositEvent        string `json:"first_deposit_event"`         // 首充成功事件
	SecondDepositEvent       string `json:"second_deposit_event"`        // 二充成功事件
	ThirdDepositEvent        string `json:"third_deposit_event"`         // 三充成功事件
	FirstWithdrawEvent       string `json:"first_withdraw_event"`        // 首次成功提事件
	LoginSuccessEvent        string `json:"login_success_event"`         // 登录事件
	LoginFirstEvent          string `json:"login_first_event"`           // 首次登录事件
	SubmitsKycEvent          string `json:"submits_kyc_event"`           // 用户提交KYC事件
	KycResultEvent           string `json:"kyc_result_event"`            // KYC验证结果事件
	TopUpEvent               string `json:"top_up_event"`                // 充值成功事件
	ApplyWithdrawalEvent     string `json:"apply_withdrawal_event"`      // 申请提款事件
	CompleteWithdrawalEvent  string `json:"complete_withdrawal_event"`   // 完成提款事件
	BonusAmountCreditedEvent string `json:"bonus_amount_credited_event"` // 彩金到账事件
	BetSuccessfulEvent       string `json:"bet_successful_event"`        // 下注成功事件
	OrderSettlementEvent     string `json:"order_settlement_event"`      // 注单结算事件
	PurchaseEvent            string `json:"purchase_event"`              // 完成购买事件
	DepositEvent             string `json:"deposit_event"`               // 存款成功事件
	VipUpgradeEvent          string `json:"vip_upgrade_event"`           // VIP升级事件
	InviteRegisteredEvent    string `json:"invite_registered_event"`     // 邀请好友已注册事件
	InvitingRewardEvent      string `json:"inviting_reward_event"`       // 邀请好友已达到奖励标准事件
	DailySlotRankingEvent    string `json:"daily_slot_ranking_event"`    // 每日老虎机排行榜事件
	CommissionReceivedEvent  string `json:"commission_received_event"`   // 佣金到账事件
	MemberTotalReportEvent   string `json:"member_total_report_event"`   // 会员总统计报表事件(不上报事件)
	MemberDayReportEvent     string `json:"member_day_report_event"`     // 会员天统计报表事件(不上报事件)
	MemberStateChangeEvent   string `json:"member_state_change_event"`   // 会员状态改变事件(不上报事件)
}

type ChannelFaceBookJson struct {
	PixelId       string      `json:"pixel_id"`        // Pixel ID
	AccessToken   string      `json:"access_token"`    // AccessToken
	EventToken    *EventToken `json:"event_token"`     // 事件Token
	TestEventCode string      `json:"test_event_code"` // 测试事件码
}

type ChannelGoogleJson struct {
	GtagId        string      `json:"gtag_id"`         // GTAG ID
	ApiSecret     string      `json:"api_secret"`      // api密钥
	EventToken    *EventToken `json:"event_token"`     // 事件Token
	TestEventCode string      `json:"test_event_code"` // 测试事件码
}

type ChannelAdJustJson struct {
	AppToken   string      `json:"app_token"`   // AppToken
	S2SToken   string      `json:"s2s_token"`   // S2SToken
	EventToken *EventToken `json:"event_token"` // 事件Token
}

type ChannelTkJson struct {
	AppToken   string      `json:"app_token"`   // AppToken
	PixelId    string      `json:"pixel_id"`    // PixelId
	EventToken *EventToken `json:"event_token"` // 事件Token
}

type ChannelPropellerJson struct {
	Aid        string      `json:"aid"`         // AppToken
	Pid        string      `json:"pid"`         // PixelId
	Tid        string      `json:"tid"`         // PixelId
	EventToken *EventToken `json:"event_token"` // 事件Token
}

type ChannelGTMJson struct {
	ContainerID string `json:"container_id"`
}

type ChannelEngageLabJson struct {
	ApiKey     string      `json:"api_key"`     // ApiKey
	ApiSecret  string      `json:"api_secret"`  // ApiSecret
	EventToken *EventToken `json:"event_token"` // 事件Token
}

type BuriedPointDb struct {
	AdId        string `json:"ad_id" borm:"ad_id"`               // 广告ID
	AdName      string `json:"ad_name" borm:"ad_name"`           // 广告名称
	Channel     string `json:"channel" borm:"channel"`           // 投放渠道
	Config      string `json:"config" borm:"config"`             // 三方平台配置信息
	DomainId    string `json:"domain_id" borm:"domain_id"`       // 域名ID
	State       int    `json:"state" borm:"state"`               // 状态 1启用 2禁用
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	Ty          string `json:"ty" borm:"ty"`                     // 埋点类型(Specify,WholeSite)
	Client      string `json:"client" borm:"client"`             // 客户端类型(H5,APP,Glife,PC)
}

type BuriedPointEventInfo struct {
	AdId               string
	GAdId              string
	EventType          string
	UserId             string
	OrderId            string
	DeviceType         int32
	ClientId           string
	GClientId          string
	ClientIp           string
	UserAgent          string
	Currency           string
	Amount             string
	ExData             map[string]interface{}
	IsEngageLab        bool
	IsEventNotReport   bool
	Time               int64
	IsChannelPromotion bool
}
