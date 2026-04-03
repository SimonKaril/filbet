package modules

type TaskType int64

func (t TaskType) TaskTypeName() string {
	return NewbieTaskTypeMap[t]
}

const (
	// 任务类型
	NewBieTaskType = 1 // 新手任务
	DailyTaskType  = 2 // 日常任务

	// 新手任务
	SuccessfullyRegisterTask     = 1  // 用户注册成功就立即赠送到钱包，此时用户钱包余额有10 peso
	LoginFilBetAppTask           = 2  // 用户成功登陆APP算完成任务
	BankAccountForWithdrawalTask = 3  // 完成绑定提款账号算完成任务
	FirstDepositTask             = 4  // 只要在GLife/H5/APP/Lazada任何一端完成首存都算
	MakeSpinsSlotsGames          = 5  // 在所有老虎机游戏总有效投注10次及以上
	PlayRoundsLiveCasinoGames    = 6  // 在所有Live casion游戏总有效投注10次及以上
	FollowFILBETFacebookPage     = 7  // 点击【Follow】就算完成任务
	ChangeNickNameTask           = 8  // 首次成功修改“nick name”算完成任务
	ChangeProfilePicture         = 9  // 首次成功修改“Profile picture”算完成任务
	DailyCheckTask               = 10 // 当前签到有效，过期则当天签到作废
	CompletePointRedemptionOnce  = 11 // 在积分商城完成任何一次积分兑换算完成任务
	CompleteOneDailyMission      = 12 // 完成任意一项日常任务（ Daily Tasks页签下的任务）
	CompleteKYCVerification      = 13 // 在新手期间KYC审批通过才算完成任务，如果是从GLife,Lazada进来则自动完成该任务
	MakeFirstWithdrawal          = 14 // 如果首次提款低于200 peso,则该任务作废

	// 日常任务
	ContinuousDailyTask            = 100 // 任务签到
	MakeSpinsSlotsGamesDaily       = 101 // 老虎机
	PlayRoundsLiveCasinoGamesDaily = 102 // 真人游戏
	SingleGGRAmountDaily           = 103 // 单注-GGR大于等于500P
	SingleBetGGRAmountDaily        = 104 // 单局赢得投注金额的 100 倍
	AsccumulativeGGRAmountDaily    = 105 // 累计赢得 1,000 PHP
	ShareFacebookDaily             = 106 // 分享
	BaccaratWinningStreakDaily     = 107 // 在百家乐中连续赢 3 局
	// 青铜
	SpinJiliSuperAceDaily        = 108 // 在 Jili 的 Super Ace 游戏中以每次 2 PHP旋转 31 次
	SpinFaChaiLuckyFortunesDaily = 109 // 在 FaChai 的 Lucky Fortunes 游戏中以每次 6.60 PHP旋转 51 次
	SpinPragmaticPlaySlotDaily   = 110 // 在 Pragmatic Play 老虎机游戏中以每次 ? PHP旋转 n 次
	// 白银
	SpinJiliSlotDaily   = 111 // 在 Jili 老虎机游戏中以每次 5 PHP旋转 51 次
	SpinPGSoftSlotDaily = 112 // 在 PG Soft 老虎机游戏中以每次 10 PHP旋转 101 次
	// 黄，铂，砖石
	SpinSlotGamesDailyOne   = 113 // 在老虎机游戏中以每次 ? PHP或以上旋转 n 次
	SpinSlotGamesDailyTwo   = 114 // 在老虎机游戏中以每次 ? PHP或以上旋转 n 次
	SpinSlotGamesDailyThree = 115 // 在老虎机游戏中以每次 ? PHP或以上旋转 n 次

	// 投注返利
	ActivityPoints = 200 //投注返利
)

var (
	NewbieTaskTypeMap = map[TaskType]string{
		SuccessfullyRegisterTask:     "注册成功赠送",
		LoginFilBetAppTask:           "登录APP",
		BankAccountForWithdrawalTask: "绑定提款账号",
		FirstDepositTask:             "首次存款",
		MakeSpinsSlotsGames:          "老虎机投注",
		PlayRoundsLiveCasinoGames:    "真人投注",
		FollowFILBETFacebookPage:     "关注",
		ChangeNickNameTask:           "修改昵称",
		ChangeProfilePicture:         "修改头像",
		DailyCheckTask:               "签到",
		CompletePointRedemptionOnce:  "积分兑换",
		CompleteOneDailyMission:      "完成日常任务",
		CompleteKYCVerification:      "KYC审核",
		MakeFirstWithdrawal:          "首次提款",
	}

	VipTaskDaily = map[string]map[int64]string{
		"bronze": { // 青铜
			ContinuousDailyTask:            "任务签到",
			MakeSpinsSlotsGamesDaily:       "老虎机",
			PlayRoundsLiveCasinoGamesDaily: "真人游戏",
			SingleGGRAmountDaily:           "单注-GGR大于等于500P",
			SingleBetGGRAmountDaily:        "单局赢得投注金额的 100 倍",
			AsccumulativeGGRAmountDaily:    "累计赢得 1,000 PHP",
			ShareFacebookDaily:             " 分享Facebook",
			BaccaratWinningStreakDaily:     "在百家乐中连续赢 3 局",
			SpinJiliSuperAceDaily:          "在 Jili 的 Super Ace 游戏中以每次 2 PHP旋转 31 次",
			SpinFaChaiLuckyFortunesDaily:   "在 FaChai 的 Lucky Fortunes 游戏中以每次 6.60 PHP旋转 51 次",
			SpinPragmaticPlaySlotDaily:     "在 Pragmatic Play 老虎机游戏中以每次 ? PHP旋转 n 次",
		},
		"silver": { // 白银
			ContinuousDailyTask:            "任务签到",
			MakeSpinsSlotsGamesDaily:       "老虎机",
			PlayRoundsLiveCasinoGamesDaily: "真人游戏",
			SingleGGRAmountDaily:           "单注-GGR大于等于500P",
			SingleBetGGRAmountDaily:        "单局赢得投注金额的 100 倍",
			AsccumulativeGGRAmountDaily:    "累计赢得 1,000 PHP",
			ShareFacebookDaily:             "分享Facebook",
			SpinJiliSlotDaily:              "在 Jili 老虎机游戏中以每次 5 PHP旋转 51 次",
			SpinPGSoftSlotDaily:            "在 PG Soft 老虎机游戏中以每次 10 PHP旋转 101 次",
			SpinPragmaticPlaySlotDaily:     "在 Pragmatic Play 老虎机游戏中以每次 ? PHP旋转 n 次",
		},
		"gold": { // 黄金
			ContinuousDailyTask:            "任务签到",
			MakeSpinsSlotsGamesDaily:       "老虎机",
			PlayRoundsLiveCasinoGamesDaily: "真人游戏",
			SingleGGRAmountDaily:           "单注-GGR大于等于500P",
			SingleBetGGRAmountDaily:        "单局赢得投注金额的 100 倍",
			AsccumulativeGGRAmountDaily:    "累计赢得 1,000 PHP",
			ShareFacebookDaily:             " 分享Facebook",
			SpinSlotGamesDailyOne:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyTwo:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyThree:        "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
		},
		"platinum": { // 铂金
			ContinuousDailyTask:            "任务签到",
			MakeSpinsSlotsGamesDaily:       "老虎机",
			PlayRoundsLiveCasinoGamesDaily: "真人游戏",
			SingleGGRAmountDaily:           "单注-GGR大于等于500P",
			SingleBetGGRAmountDaily:        "单局赢得投注金额的 100 倍",
			AsccumulativeGGRAmountDaily:    "累计赢得 1,000 PHP",
			ShareFacebookDaily:             " 分享Facebook",
			SpinSlotGamesDailyOne:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyTwo:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyThree:        "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
		},
		"diamond": { // 钻石
			ContinuousDailyTask:            "任务签到",
			MakeSpinsSlotsGamesDaily:       "老虎机",
			PlayRoundsLiveCasinoGamesDaily: "真人游戏",
			SingleGGRAmountDaily:           "单注-GGR大于等于500P",
			SingleBetGGRAmountDaily:        "单局赢得投注金额的 100 倍",
			AsccumulativeGGRAmountDaily:    "累计赢得 1,000 PHP",
			ShareFacebookDaily:             " 分享Facebook",
			SpinSlotGamesDailyOne:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyTwo:          "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
			SpinSlotGamesDailyThree:        "在老虎机游戏中以每次 ? PHP或以上旋转 n 次",
		},
	}
)

// TaskList 任务列表
type TaskList struct {
	ID              string `json:"id" borm:"id"`
	Name            string `json:"name" borm:"name"`                           // 任务名称英文名称
	NameTa          string `json:"name_ta" borm:"name_ta"`                     // 任务名称英文名称
	TaskCategory    int64  `json:"task_category" borm:"task_category"`         // 任务大类 1新手任务，2日常任务
	Ty              int64  `json:"ty" borm:"ty"`                               // 任务类型
	VipLevel        string `json:"vip_level" borm:"vip_level"`                 // vip_level
	Vip             int64  `json:"vip" borm:"vip"`                             // vip
	State           int64  `json:"state" borm:"state"`                         // 状态 1进行中 2关闭 3开启 4已删除
	StartAt         int64  `json:"start_at" borm:"start_at"`                   // 开始时间
	EndAt           int64  `json:"end_at" borm:"end_at"`                       // 结束时间
	Multiple        string `json:"multiple" borm:"multiple"`                   // 流水倍数
	Recommend       int64  `json:"recommend" borm:"recommend"`                 // 推荐状态 1推荐 2不推荐
	Sort            int64  `json:"sort" borm:"sort"`                           // 英语排序
	Images          string `json:"images" borm:"images"`                       // 图片(包含背景图和logo)
	Summary         string `json:"summary" borm:"summary"`                     // 简介
	SummaryTa       string `json:"summary_ta" borm:"summary_ta"`               // 简介
	DisplayType     int64  `json:"display_type" borm:"display_type"`           // // 展示方式 1:内置页面 2:跳转外部链接
	CreatedAt       int64  `json:"created_at" borm:"created_at"`               // 创建时间
	CreatedUid      string `json:"created_uid" borm:"created_uid"`             // 创建人uid
	CreatedName     string `json:"created_name" borm:"created_name"`           // 创建人名
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`               // 修改时间
	UpdatedUid      string `json:"updated_uid" borm:"updated_uid"`             // 修改人uid
	UpdatedName     string `json:"updated_name" borm:"updated_name"`           // 修改人名
	Config          string `json:"config" borm:"config"`                       // config
	VenueId         int64  `json:"venue_id" borm:"venue_id"`                   // venue_id
	DoubleStartTime int64  `json:"double_start_time" borm:"double_start_time"` // 开始时间
	DoubleEndTime   int64  `json:"double_end_time" borm:"double_end_time"`     // 结束时间
	DoubleState     int64  `json:"double_state" borm:"double_state"`           // 结束时间
	TaskState       int64  `json:"task_state"`                                 // 用户任务状态
}

// 新手任务配置
type TaskNewbieBonusConfig struct {
	Bonus        string   `json:"bonus" `
	Daily        []string `json:"daily" `
	DailyDone    []int64  `json:"daily_done" `
	ProgressBar  string   `json:"progress_bar" `
	GoalProgress string   `json:"goal_progress" `
}

// 日常任务配置
type DailyBonusConfig struct {
	Type             int64    `json:"type"`
	Bonus            string   `json:"bonus"`
	ProgressBar      string   `json:"progress_bar" `
	GoalProgress     string   `json:"goal_progress" `
	SignInDaysDetail []string `json:"sign_in_days_detail" `
	Daily            []string `json:"daily" `
	SignInDays       int64    `json:"sign_in_days" `
	Constraints      []struct {
		Key   int64  `json:"key"`
		Value string `json:"value"`
		Bonus string `json:"bonus"`
	} `json:"constraints"`
}
