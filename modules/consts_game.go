package modules

const (
	GameTypeCasino  = "1" //视讯
	GameTypeFish    = "2" //捕鱼
	GameTypeSlot    = "3" //老虎机
	GameTypeSport   = "4" //体育
	GameTypeTable   = "5" //棋牌
	GameTypeMini    = "6" //小游戏
	GameTypeLottery = "7" //彩票
)

const (
	GameNodeUnknown = 0 //未知线路
	GameNodeA       = 1 //游戏线路1
	GameNodeB       = 2 //游戏线路2
)

const (
	GameRecordBetTypeNormal   = 1 // 普通注单
	GameRecordBetTypeFreeSpin = 2 // 免费旋转注单
	GameRecordBetTypeJackpot  = 3 // jackpot注单
	GameRecordBetTypeBonus    = 4 // 红利注单
)

// 场馆定义
const (
	// 视讯
	EVO          = "101" //EVO视讯
	PP           = "102" //PP视讯
	Habanero     = "103" //Habanero视讯
	Sexy         = "104" //Sexy视讯
	WE           = "105" //WE视讯
	Sagaming     = "106" //sagaming
	PlaytechLIve = "115" //

	// 捕鱼
	JILIFish       = "201" //JILI捕鱼
	JDBFish        = "202" //JDB捕鱼
	CQ9Fish        = "203" //CQ9捕鱼
	FCFish         = "204" //FC捕鱼
	YGRFish        = "205" //YGR捕鱼
	YellowbatFish  = "206" //Yellowbat捕鱼
	TPGFish        = "207" //TPG捕鱼
	WEFish         = "208" //WE捕鱼
	FastspinFish   = "228"
	SimpleplayFish = "251"
	// 老虎机
	PG             = "301" //PG老虎机
	PPSlot         = "302" //pp老虎机
	JILISlot       = "303" //JILI老虎机
	JDBSlot        = "304" //JDB老虎机
	CQ9Slot        = "305" //CQ9老虎机
	JDBSpribe      = "306" //JDB小游戏
	FCSlot         = "307" //FC老虎机
	BTGSlot        = "308" //BTG老虎机
	NetEntSlot     = "309" //NetEnt老虎机
	NLCSlot        = "310" //NLC老虎机
	RedTigerSlot   = "311" //RedTiger老虎机
	BngSlot        = "312" //Bng老虎机
	FunkySlot      = "313" //Funky老虎机
	HabaneroSlot   = "314" //Habanero老虎机
	RTGSlot        = "315" //RTG老虎机
	TPGSlot        = "316" //TPG老虎机
	VIASlot        = "317" //VIA老虎机
	YellowbatSlot  = "318" //Yellowbat老虎机
	YGRSlot        = "319" //YGR老虎机
	WESlot         = "320" //WE老虎机
	HacksawSlot    = "325" //Hacksaw老虎机
	PlaytechSlot   = "327" //Playtech老虎机
	UUSlot         = "332" //UU老虎机
	PlaystarSlot   = "333" //Playstar老虎机
	GalaxsysSlot   = "334" //Galaxsys老虎机
	PANDASlot      = "335" //PANDA老虎机
	GeminiSlot     = "336" //
	FastspinSlot   = "337" //
	OPSlot         = "338" //OP老虎机
	KingMidasSlot  = "339" //KingMidas老虎机
	EvoSlot        = "340" //evo老虎机
	SimpleplaySlot = "351"
	MaxWinSlot     = "360"
	TAPAROOSlot    = "361"

	//体育
	FBSport    = "401" //FB体育
	APSport    = "402" //AP体育
	WESport    = "403" //WE体育
	BetbySport = "407" //Betby体育
	PANDASport = "410"
	BTISport   = "411" //BTI体育
	//棋牌
	JILIPoker       = "501" //JILI棋牌
	JDBPoker        = "502" //JDB棋牌
	YellowbatPoker  = "503" //Yellowbat棋牌
	PGPoker         = "504" //PG棋牌
	TPGPoker        = "505" //TPG棋牌
	HabaneroPoker   = "506" //Habanero棋牌
	WEPoker         = "507" //WE棋牌
	FunkyPoker      = "508" //Funky棋牌
	RTGPoker        = "509" //RTG棋牌
	PlaytechPoker   = "523" //
	PANDAPoker      = "534"
	Cq9Poker        = "535" //cq棋牌
	GeminiPoker     = "536" //
	SimpleplayPoker = "551"
	HacksawPoker    = "552"
	SaPoker         = "553" //sa棋牌

	//小游戏
	WEMini        = "601" //WE小游戏
	GeminiMini    = "616" //
	YellowbatMini = "617" //yellowbat
	FcMini        = "618" //fc
	JdbMini       = "619"
	FunkyMini     = "620"
	JiliMini      = "621"
	PPMini        = "622"
	PandaMini     = "623"
	YgrMini       = "624"
	Cq9Mini       = "625"
	EvoMini       = "626"
	PlaytechMini  = "627"
	PlaystarMini  = "628"

	//彩票
	JILIBingo      = "701" //JILI Bingo
	YellowbatBingo = "702" //Yellowbat Bingo
	PANDABingo     = "723" //PANDA Bingo
	WeBingo        = "724"
	GeminiBingo    = "725"
	Cq9Bingo       = "726"
	FunkyBingo     = "727"
)

var (
	ProviderGameTypes = map[string]map[string]bool{
		"jili": {
			JILIFish:  true,
			JILISlot:  true,
			JILIPoker: true,
			JiliMini:  true,
			JILIBingo: true,
		},
		"jdb": {
			JDBFish:   true,
			JDBSlot:   true,
			JDBSpribe: true,
			JDBPoker:  true,
			JdbMini:   true,
		},
		"cq9": {
			CQ9Fish:  true,
			CQ9Slot:  true,
			Cq9Poker: true,
			Cq9Mini:  true,
			Cq9Bingo: true,
		},
		"fc": {
			FCFish: true,
			FCSlot: true,
			FcMini: true,
		},
		"ygr": {
			YGRFish: true,
			YGRSlot: true,
			YgrMini: true,
		},
		"yellowbat": {
			YellowbatFish:  true,
			YellowbatSlot:  true,
			YellowbatPoker: true,
			YellowbatMini:  true,
			YellowbatBingo: true,
		},
		"tpg": {
			TPGFish:  true,
			TPGSlot:  true,
			TPGPoker: true,
		},
		"we": {
			WEFish:  true,
			WESlot:  true,
			WEPoker: true,
			WEMini:  true,
			WeBingo: true,
			WESport: true,
		},
		"fastspin": {
			FastspinFish: true,
			FastspinSlot: true,
		},
		"simpleplay": {
			SimpleplayFish:  true,
			SimpleplaySlot:  true,
			SimpleplayPoker: true,
		},
		"pg": {
			PG:      true,
			PGPoker: true,
		},
		"pp": {
			PP:     true,
			PPSlot: true,
			PPMini: true,
		},
		"btg": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"netent": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"nlc": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"redtiger": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"maxwin": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"taparoo": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"bng": {
			BngSlot: true,
		},
		"funky": {
			FunkySlot:  true,
			FunkyPoker: true,
			FunkyMini:  true,
			FunkyBingo: true,
		},
		"habanero": {
			Habanero:      true,
			HabaneroSlot:  true,
			HabaneroPoker: true,
		},
		"via": {
			VIASlot: true,
		},
		"hacksaw": {
			HacksawSlot:  true,
			HacksawPoker: true,
		},
		"playtech": {
			PlaytechLIve:  true,
			PlaytechSlot:  true,
			PlaytechPoker: true,
			PlaytechMini:  true,
		},
		"uu": {
			UUSlot: true,
		},
		"galaxsys": {
			GalaxsysSlot: true,
		},
		"panda": {
			PANDASlot:  true,
			PANDAPoker: true,
			PANDABingo: true,
			PandaMini:  true,
			PANDASport: true,
		},
		"gemini": {
			GeminiSlot:  true,
			GeminiPoker: true,
			GeminiMini:  true,
			GeminiBingo: true,
		},
		"op": {
			OPSlot: true,
		},
		"kingMidas": {
			KingMidasSlot: true,
		},
		"evo": {
			EVO:     true,
			EvoSlot: true,
			EvoMini: true,
		},
		"sexy": {
			Sexy: true,
		},
		"rtg": {
			RTGSlot:  true,
			RTGPoker: true,
		},
		"playstar": {
			PlaystarSlot: true,
			PlaystarMini: true,
		},
		"bti": {
			BTISport: true,
		},
		"sa": {
			SaPoker: true,
		},
	}
)
