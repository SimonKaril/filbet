package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
)

type Game struct {
	Id              string `borm:"id" json:"id" db:"id"`                                  //id
	PlatformId      string `borm:"platform_id" json:"platform_id" db:"platform_id"`       //场馆id
	VenueId         string `borm:"venue_id" json:"venue_id" db:"venue_id"`                //厂商id
	PlatformName    string `borm:"platform_name" json:"platform_name" db:"platform_name"` // 场馆名
	TwName          string `json:"tw_name" borm:"tw_name" db:"tw_name"`                   // 繁体中文名
	ZhName          string `borm:"zh_name" json:"zh_name" db:"zh_name"`                   // 中文名称
	EnName          string `borm:"en_name" json:"en_name" db:"en_name"`                   // 英文名称
	TgName          string `json:"tg_name" borm:"tg_name" db:"tg_name"`                   // （菲律宾）Tagalog名
	GameType        string `borm:"game_type" json:"game_type" db:"game_type"`             // 游戏类型:1=真人,2=捕鱼,3=电子,4=体育,5=棋牌,6=电竞
	Online          int    `borm:"online" json:"online" db:"online"`                      // 上线状态 1上线 2下线
	Maintained      int    `borm:"maintained" json:"maintained" db:"maintained"`          // 维护状态 1正常 2维护中 3关闭
	MaintainedSt    int64  `json:"maintained_st" borm:"maintained_st" db:"maintained_st"` // 维护开始时间
	MaintainedEt    int64  `json:"maintained_et" borm:"maintained_et" db:"maintained_et"` // 维护结束时间
	GameId          string `borm:"game_id" json:"game_id" db:"game_id"`                   // 游戏ID
	Img             string `borm:"img" json:"img" db:"img"`                               // 手机图片
	Img2            string `borm:"img2" json:"img2" db:"img2"`                            // 手机图片2
	Sorting         int    `borm:"sorting" json:"sorting" db:"sorting"`                   // 排序
	CreatedAt       int64  `borm:"created_at" json:"created_at" db:"created_at"`          // 添加时间
	Rtp             string `borm:"rtp" json:"rtp" db:"rtp"`                               // rtp
	IsHot           int    `borm:"is_hot" json:"is_hot" db:"is_hot"`                      // 热门 1热门 2一般
	IsNew           int    `borm:"is_new" json:"is_new" db:"is_new"`                      // 新游戏 1是 2否
	ReleasedAt      int    `json:"released_at" borm:"released_at" db:"released_at"`       // 游戏发布时间
	Code            string `borm:"code" json:"code" db:"code"`                            // 游戏编码
	Category        string `borm:"category" json:"category" db:"category"`                // 游戏类别
	Weight          int    `borm:"weight" json:"weight" db:"weight"`                      // 权重
	TotalWeight     int    `json:"total_weight" borm:"total_weight" db:"total_weight"`    // 最终权重
	BoxState        int    `borm:"box_state" json:"box_state" db:"box_state"`             // 是否参与盲盒活动 1是 2否
	IsFreeSpin      int    `borm:"is_freespin" json:"is_freespin" db:"is_freespin"`       // 是否支持免费旋转 1是 2否
	Compliance      int    `borm:"compliance" json:"compliance" db:"compliance"`          // 1合规 2不合规
	UpdatedAt       int64  `borm:"updated_at" json:"updated_at" db:"updated_at"`          // 更新时间
	UpdatedUid      string `borm:"updated_uid" json:"updated_uid" db:"updated_uid"`       // 更新人uid
	UpdatedName     string `borm:"updated_name" json:"updated_name" db:"updated_name"`    // 更新人名
	HotUntil        int64  `json:"hot_until" borm:"hot_until" db:"hot_until"`             // hot截止日期
	NewUntil        int64  `json:"new_until" borm:"new_until" db:"new_until"`             // new截止日期
	PagcorTypeNames string `json:"pagcor_type_names" borm:"pagcor_type_names" db:"pagcor_type_names"`
}

type GameClass struct {
	GameClass      string `json:"game_class,omitempty" borm:"game_class"` // 对应其它业务中 game_type 字段
	EnName         string `json:"en_name,omitempty" borm:"en_name"`
	ZhName         string `json:"zh_name,omitempty" borm:"zh_name"`
	TgName         string `json:"tg_name,omitempty" borm:"tg_name"`
	EnName2        string `json:"en_name2,omitempty" borm:"en_name2"`
	ZhName2        string `json:"zh_name2,omitempty" borm:"zh_name2"`
	TgName2        string `json:"tg_name2,omitempty" borm:"tg_name2"`
	PagcorName     string `json:"pagcor_name,omitempty" borm:"pagcor_name"`
	Logo           string `json:"logo,omitempty" borm:"logo"`
	Logo2          string `json:"logo2,omitempty" borm:"logo2"`
	Weight         int    `json:"weight,omitempty" borm:"weight"`
	PagcorTaxRatio string `json:"pagcor_tax_ratio,omitempty" borm:"pagcor_tax_ratio"`
	PagcorTaxState int64  `json:"pagcor_tax_state,omitempty" borm:"pagcor_tax_state"`
	CreatedAt      int64  `json:"created_at,omitempty" borm:"created_at"`
	CreatedUid     string `json:"created_uid,omitempty" borm:"created_uid"`
	CreatedName    string `json:"created_name,omitempty" borm:"created_name"`
	UpdatedAt      int64  `json:"updated_at,omitempty" borm:"updated_at"`
	UpdatedUid     string `json:"updated_uid,omitempty" borm:"updated_uid"`
	UpdatedName    string `json:"updated_name,omitempty" borm:"updated_name"`
	Maintainer     string `json:"maintainer,omitempty" borm:"maintainer"`
	MaintainedSt   int64  `json:"maintained_st,omitempty" borm:"maintained_st"`
	MaintainedEt   int64  `json:"maintained_et,omitempty" borm:"maintained_et"`
}

func GameFindByGameCodeWithCache(db *sql.DB, rdb *redis.ClusterClient, prefix, venueTag, gameCode string) (Game, error) {

	var curGame Game

	cacheKey := fmt.Sprintf("game:game_id:%s:%s:%s", prefix, venueTag, gameCode)
	payload, _ := rdb.Get(ctx, cacheKey).Bytes()
	if len(payload) > 0 {
		err := helper.JsonUnmarshal(payload, &curGame)
		if err != nil {
			fmt.Println("GameFindByGameCodeWithCache.Unmarshal.ERR", prefix, venueTag, gameCode, err)
		}

		if curGame.Id != "" {
			return curGame, nil
		}
	}

	conds := []any{
		b.Eq("game_id", gameCode),
		b.Eq("platform_name", venueTag),
	}

	_, err := b.Table(db, "fb_game_lists").Debug().Where(conds...).Limit(1).Select(&curGame)
	if err != nil {
		fmt.Println("GameFindByGameCodeWithCache.Find.ERR", prefix, venueTag, gameCode, err)
	}

	if curGame.Id == "" {
		return curGame, nil
	}

	item, _ := helper.JsonMarshal(curGame)
	rdb.Set(ctx, cacheKey, item, 0)

	return curGame, nil
}

func GameFindByIdWithCache(db *sql.DB, rdb *redis.ClusterClient, prefix, id string) (Game, error) {

	var curGame Game

	cacheKey := fmt.Sprintf("game:id:%s:%s", prefix, id)
	payload, _ := rdb.Get(ctx, cacheKey).Bytes()
	if len(payload) > 0 {
		err := helper.JsonUnmarshal(payload, &curGame)
		if err != nil {
			fmt.Println("GameFindByIdWithCache.Unmarshal.ERR", prefix, id, err)
		}

		if curGame.Id != "" {
			return curGame, nil
		}
	}

	conds := []any{
		b.Eq("id", id),
	}

	_, err := b.Table(db, "fb_game_lists").Debug().Where(conds...).Limit(1).Select(&curGame)
	if err != nil {
		fmt.Println("GameFindByIdWithCache.Find.ERR", prefix, id, err)
	}

	if curGame.Id == "" {
		return curGame, nil
	}

	item, _ := helper.JsonMarshal(curGame)
	rdb.Set(ctx, cacheKey, item, 0)

	return curGame, nil
}

// GameClassMap 游戏分类map
func GameClassMap(db *sql.DB) (map[string]string, error) {

	var records []GameClass
	kv := make(map[string]string)

	_, err := b.Table(db, "fb_game_class").Where(b.Cond("1=1")).Select(&records)
	if err != nil {
		return kv, err
	}

	for _, it := range records {
		kv[it.GameClass] = it.EnName
	}

	return kv, nil
}

// VenueMap 厂商map
func VenueMap(db *sql.DB) (map[string]Provider, error) {

	var records []Provider
	kv := make(map[string]Provider)

	_, err := b.Table(db, "fb_providers").Where(b.Cond("1=1")).Select(&records)
	if err != nil {
		return kv, err
	}

	for _, it := range records {
		kv[it.Id] = it
	}

	return kv, nil
}

// VenueNameMap 厂商name map
func VenueNameMap(db *sql.DB) (map[string]Provider, error) {

	var records []Provider
	kv := make(map[string]Provider)

	_, err := b.Table(db, "fb_providers").Where(b.Cond("1=1")).Select(&records)
	if err != nil {
		return kv, err
	}

	for _, it := range records {
		kv[it.Name] = it
	}

	return kv, nil
}
