package modules

// 设备端类型
const (
	DeviceTypeWeb     = "24" //web
	DeviceTypeH5      = "25" //h5
	DeviceTypeAndroid = "26" //android
	DeviceTypeIOS     = "27" //ios
	DeviceTypePwa     = "28" //pwa
)

var (
	DeviceTypes = map[string]string{
		DeviceTypeWeb:     "1", //web
		DeviceTypeH5:      "2", //h5
		DeviceTypeAndroid: "3", //android
		DeviceTypeIOS:     "4", //ios
		DeviceTypePwa:     "5", //pwa
	}

	PromoBonus2Str = map[int64]string{
		PromoBonusBlindBox:            "盲盒活动彩金",
		PromoBonusSuperAce:            "SuperAce活动彩金",
		PromoBonusVipUpgrade:          "vip升级奖励",
		PromoBonusVipBirthday:         "vip生日奖励",
		PromoBonusCq9Rebate:           "cq9返水",
		PromoBonusTPGRebate:           "TPG负盈利返水",
		PromoBonusSlotMachineRankings: "老虎机排行榜",
		PromoBonusAppLogin:            "app首次登录奖励",
		PromoBonusDeposit:             "充值活动返现",
		PromoDepositAndBetBonus:       "每日充值投注奖励",
		PromoSuperAppLoginBonus:       "app版本>1.0.8首次登录奖励",
	}

	//ConfigKVTys config kv 类型
	ConfigKVTys = map[int]bool{
		ConfigTyBaseSetting:  true,
		ConfigTyComplGame:    true,
		ConfigTyComplFinance: true,
		ConfigTyCommission:   true,
	}

	//ConfigObjectTys config key+object 类型
	ConfigObjectTys = map[int]bool{
		ConfigTyGameNode:     true,
		ConfigTyAgencySwitch: true,
	}

	FilSites = map[int]string{
		FilbetSiteId:  "filbet",
		FilplaySiteId: "filplay",
		FilslotSiteId: "filslot",
	}

	PayPlatformTys = map[int]string{
		PayPlatformWebPay:       "Web Pay",
		PayPlatformBankTransfer: "Bank Transfer",
		PayPlatformQRPH:         "QrCode",
		PayPlatformBillPay:      "Bill Pay",
		PayPlatformMini:         "Mini APP",
		PayPlatformFilCoins:     "FilCoins",
	}
)

const (
	// 活动礼金奖励
	PromoBonusBlindBox            = 4001 //盲盒活动彩金
	PromoBonusSuperAce            = 4002 //SuperAce活动彩金
	PromoBonusVipUpgrade          = 4003 // vip升级奖励
	PromoBonusVipBirthday         = 4004 // vip生日奖励
	PromoBonusCq9Rebate           = 4005 // cq9返水
	PromoBonusTPGRebate           = 4006 // TPG负盈利返水
	PromoBonusSlotMachineRankings = 4007 // 老虎机排行榜
	PromoBonusAppLogin            = 4008 // app首次登录奖励
	PromoBonusDeposit             = 4009 // 充值活动返现
	PromoDepositAndBetBonus       = 4010 // 每日充值投注奖励
	PromoSuperAppLoginBonus       = 4011 // app版本>1.0.8首次登录奖励
	PromoTurntableBonus           = 4012 // 大转盘奖励
	PromoDepositFirstBonus        = 4013 // 首存奖励
	PromoDepositRestoreBonus      = 4014 // 复存盘奖励
	PromoDepositDailyBonus        = 4015 // 多次存奖励
	PromoFlipCardBonus            = 4016 // 王牌翻转活动

	// 免费旋转礼金奖励
	PromoRotationDepositAndBetBonus  = 4501 // 每日充值投注奖励
	PromoRotationTelemarketingBonus  = 4502 // 电销
	PromoRotationTurntableBonus      = 4503 // 大转盘奖励
	PromoRotationFDepositBonus       = 4504 // 首存
	PromoRotationRegKycBonus         = 4505 // 注册kyc
	PromoRotationDepositFirstBonus   = 4506 // 首存奖励
	PromoRotationDepositRestoreBonus = 4507 // 复存盘奖励
	PromoRotationDepositDailyBonus   = 4508 // 多次存奖励
	PromoRotationKyc                 = 4509 // kyc通过送免费旋转

	MemberTypeMember       = 1 //正式会员
	MemberTypeTesterMember = 2 //测试会员
	MemberTypeAgency       = 3 //代理
	MemberTypeTesterAgency = 4 //测试代理

	AgencyApplyRecordStatePending  = 1 //代理审核待处理
	AgencyApplyRecordStateAudited  = 2 //代理审核通过
	AgencyApplyRecordStateRejected = 3 //代理审核拒绝

	CommissionStateUndone   = 1 //佣金当月不达标
	CommissionStatePending  = 2 //佣金审核待处理
	CommissionStateAudited  = 3 //佣金审核通过
	CommissionStateRejected = 4 //佣金审核拒绝

	CommissionSettleTypeWeek  = 1 //周结
	CommissionSettleTypeMonth = 2 //月结

	CommissionAccTypeAccProfit = 1 //盈利累计
	CommissionAccTypeCurProfit = 2 //盈利不累计

	CommissionDetailTyTax   = 1 //pagcor税明细
	CommissionDetailTyVenue = 2 //场馆费明细

	ConfigTyBaseSetting  = 1 // 系统基础配置
	ConfigTyComplGame    = 2 // 合规游戏配置
	ConfigTyComplFinance = 3 // 合规财务配置
	ConfigTyCommission   = 4 // 佣金配置
	ConfigTyGameNode     = 5 //游戏线路切换
	ConfigTyAgencySwitch = 6 //代理开关

	CmplWalletTransferIn  = 1 //合规钱包转入
	CmplWalletTransferOut = 2 //合规钱包转入
	WalletTransferIn      = 3 //普通钱包转入
	WalletTransferOut     = 4 //普通钱包转入

	FilbetSiteId  = 0 // filbet
	FilplaySiteId = 1 // filplay
	FilslotSiteId = 2 // filslot

	// Kyc状态 0-Pending，2-Under Review，3-Resubmit Required，5-Approved
	KycPending          = 0 //待办
	KycUnderReview      = 2 //待审核
	KycResubmitRequired = 3 //拒绝，重新提交
	KycApproved         = 5 //审核通过
	// Kyc状态
	KycStrPending          = "Pending"           //待办
	KycStrUnderReview      = "Under Review"      //待审核
	KycStrResubmitRequired = "Resubmit Required" //拒绝，重新提交
	KycStrApproved         = "Approved"          //审核通过

	// 支付渠道分类
	PayPlatformWebPay       = 1 //web pay
	PayPlatformBillPay      = 2 //bill pay
	PayPlatformBankTransfer = 3 //bank transfer
	PayPlatformQRPH         = 4 //qrph
	PayPlatformMini         = 5 //小程序
	PayPlatformFilCoins     = 6 //FilCoins
)
