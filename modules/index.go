package modules

var (
	IndexCategoriesMap = map[string]IndexCategory{
		"h5": {
			Category: "h5",
			Index:    ":index",
			IsJson:   false,
		},
		"filgame": {
			Category: "filgame",
			Index:    ":filgame:index",
			IsJson:   false,
		},
		"filslots": {
			Category: "filslots",
			Index:    ":filslots:index",
			IsJson:   false,
		},
		"filplay": {
			Category: "filplay",
			Index:    ":filplay:index",
			IsJson:   false,
		},
		"karakrus": {
			Category: "karakrus",
			Index:    ":karakrus:index",
			IsJson:   false,
		},
		"glife1": {
			Category: "glife1",
			Index:    ":g1:index",
			IsJson:   true,
		},
		"glife2": {
			Category: "glife2",
			Index:    ":g2:index",
			IsJson:   true,
		},
		"maya": {
			Category: "maya",
			Index:    ":maya:index",
			IsJson:   false,
		},
		"lazada": {
			Category: "lazada",
			Index:    ":lazada:index",
			IsJson:   false,
		},
	}
	IndexCategoriesMapV2 = map[string]IndexCategory{
		"h5": {
			Category: "h5",
			Index:    ":index:v2",
			IsJson:   false,
		},
		"filgame": {
			Category: "filgame",
			Index:    ":filgame:index:v2",
			IsJson:   false,
		},
		"filslots": {
			Category: "filslots",
			Index:    ":filslots:index:v2",
			IsJson:   false,
		},
		"filplay": {
			Category: "filplay",
			Index:    ":filplay:index:v2",
			IsJson:   false,
		},
		"karakrus": {
			Category: "karakrus",
			Index:    ":karakrus:index:v2",
			IsJson:   false,
		},
		"glife1": {
			Category: "glife1",
			Index:    ":g1:index:v2",
			IsJson:   true,
		},
		"glife2": {
			Category: "glife2",
			Index:    ":g2:index:v2",
			IsJson:   true,
		},
		"maya": {
			Category: "maya",
			Index:    ":maya:index:v2",
			IsJson:   false,
		},
		"lazada": {
			Category: "lazada",
			Index:    ":lazada:index:v2",
			IsJson:   false,
		},
	}
	IndexComplianceCategoriesMap = map[string]IndexCategory{
		"h5": {
			Category: "h5",
			Index:    ":index:compliance",
			IsJson:   false,
		},
		"filgame": {
			Category: "filgame",
			Index:    ":filgame:index:compliance",
			IsJson:   false,
		},
		"filslots": {
			Category: "filslots",
			Index:    ":filslots:index:compliance",
			IsJson:   false,
		},
		"filplay": {
			Category: "filplay",
			Index:    ":filplay:index:compliance",
			IsJson:   false,
		},
		"karakrus": {
			Category: "karakrus",
			Index:    ":karakrus:index:compliance",
			IsJson:   false,
		},
		"glife1": {
			Category: "glife1",
			Index:    ":g1:index:compliance",
			IsJson:   true,
		},
		"glife2": {
			Category: "glife2",
			Index:    ":g2:index:compliance",
			IsJson:   true,
		},
		"maya": {
			Category: "maya",
			Index:    ":maya:index:compliance",
			IsJson:   false,
		},
		"lazada": {
			Category: "lazada",
			Index:    ":lazada:index:compliance",
			IsJson:   false,
		},
	}
)

type IndexExtraCache struct {
	Status bool  `json:"status"`
	Data   []any `json:"data"`
}

type BannerFront struct {
	Id           string `json:"id" borm:"id"`
	Url          string `json:"url" borm:"url"`
	LinkType     string `json:"link_type" borm:"link_type"`
	LinkH5       string `json:"link_h5" borm:"link_h5"`
	LinkApp      string `json:"link_app" borm:"link_app"`
	BackColor    string `json:"back_color" borm:"back_color"`
	StartTime    int64  `json:"start_time" borm:"start_time"`
	EndTime      int64  `json:"end_time" borm:"end_time"`
	State        int    `json:"state" borm:"state"`
	Seq          int    `json:"seq" borm:"seq"`
	Ty           string `json:"ty" borm:"ty"`
	Category     string `json:"category" borm:"category"`
	Content      string `json:"content" borm:"content"`
	Remark       string `json:"remark" borm:"remark"`
	Frequency    int64  `json:"frequency" borm:"frequency"`
	VisibleType  int64  `json:"visible_type" borm:"visible_type"`
	LevelList    string `json:"level_list" borm:"level_list"`
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`
	PicType      int64  `json:"pic_type" borm:"pic_type"`
	ActivityId   string `json:"activity_id" borm:"activity_id"`
	ActivityTy   string `json:"activity_ty" borm:"activity_ty"`
	ActivityName string `json:"activity_name" borm:"activity_name"`
	Title        string `json:"title" borm:"title"`
}

type PlatformFront struct {
	Id       string `json:"id" borm:"id"`
	VenueId  string `json:"venue_id" borm:"venue_id"`
	Name     string `json:"name" borm:"name"`
	EnName   string `json:"en_name" borm:"en_name"`
	GameType string `json:"game_type" borm:"game_type"`
	Logo     string `json:"logo" borm:"logo"` // 厂商 logo
	Icon     string `json:"icon"`             // 场馆 logo
	Icon2    string `json:"icon2"`            // 场馆 logo2
	Weight   int    `json:"weight"`           // 场馆权重
}

type GameFront struct {
	Id           string `json:"id" borm:"id"`                       //id
	PlatformId   string `json:"platform_id" borm:"platform_id"`     //场馆id
	VenueId      string `json:"venue_id" borm:"venue_id"`           //厂商id
	EnName       string `json:"en_name" borm:"en_name"`             // 英文名称
	GameType     string `json:"game_type" borm:"game_type"`         // 游戏类型:1=真人,2=捕鱼,3=电子,4=体育,5=棋牌,6=电竞
	GameId       string `json:"game_id" borm:"game_id"`             // 游戏ID
	Img          string `json:"img" borm:"img"`                     // 手机图片
	Rtp          string `json:"rtp" borm:"rtp"`                     // rtp
	IsHot        int    `json:"is_hot" borm:"is_hot"`               // 热门 1热门 2一般
	IsNew        int    `json:"is_new" borm:"is_new"`               // 新游戏 1是 2否
	Code         string `json:"code" borm:"code"`                   // 游戏编码
	Maintained   int    `json:"maintained" borm:"maintained"`       // 维护状态 1正常 2维护中 3下线
	MaintainedSt int64  `json:"maintained_st" borm:"maintained_st"` // 维护开始时间
	MaintainedEt int64  `json:"maintained_et" borm:"maintained_et"` // 维护结束时间
	Weight       int    `json:"weight"`                             // 场馆权重
}

type IndexCache struct {
	Status bool `json:"status"`
	Data   struct {
		Banners   []BannerFront              `json:"banners"`
		Top       []BannerFront              `json:"top"`
		Middle    []BannerFront              `json:"middle"`
		Bottom    []BannerFront              `json:"bottom"`
		Loading   []BannerFront              `json:"loading"`
		Logo      []BannerFront              `json:"logo"`
		Media     []BannerFront              `json:"media"`
		Version   []BannerFront              `json:"version"`
		VIP       []BannerFront              `json:"vip"`
		Nav       map[string][]PlatformFront `json:"nav"`
		List      map[string][]GameFront     `json:"list"`
		Cmpl      int64                      `json:"cmpl"`
		CmplStart int64                      `json:"cmpl_start"`
		CmplEnd   int64                      `json:"cmpl_end"`
	} `json:"data"`
}

type IndexCacheV2 struct {
	Status bool `json:"status"`
	Data   struct {
		Banners   []BannerFront `json:"banners"`
		Top       []BannerFront `json:"top"`
		Middle    []BannerFront `json:"middle"`
		Bottom    []BannerFront `json:"bottom"`
		Loading   []BannerFront `json:"loading"`
		Logo      []BannerFront `json:"logo"`
		Media     []BannerFront `json:"media"`
		Version   []BannerFront `json:"version"`
		VIP       []BannerFront `json:"vip"`
		Nav       []IndexGame   `json:"nav"`
		List      []IndexGame   `json:"list"`
		Hot       IndexGame     `json:"hot"`
		New       IndexGame     `json:"new"`
		Cmpl      int64         `json:"cmpl"`
		CmplStart int64         `json:"cmpl_start"`
		CmplEnd   int64         `json:"cmpl_end"`
	} `json:"data"`
}

type IndexGame struct {
	GameClass
	Games     []GameFront
	Providers []PlatformFront
}

type ExtraCache struct {
	Status bool  `json:"status"`
	Data   []any `json:"data"`
}

type IndexCategory struct {
	Category string
	Index    string
	IsJson   bool
}

func IndexExtraCacheTypeMap() map[string]int {
	// 1 文本类型 2 对象类型
	return map[string]int{
		"faq":     1,
		"stmts":   1,
		"terms":   1,
		"privacy": 1,
		"invite":  2,
		"welfare": 2,
		"popup":   2,
	}
}

func IndexExtraCacheSetup() map[string]map[int]IndexExtraCache {

	dataTypes := IndexExtraCacheTypeMap()
	rsp := make(map[string]map[int]IndexExtraCache)
	for name, ty := range dataTypes {
		param := map[int]IndexExtraCache{
			ty: {Status: true, Data: []any{}},
		}
		rsp[name] = param
	}

	return rsp
}
