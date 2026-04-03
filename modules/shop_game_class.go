package modules

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
	"strconv"
	"time"

	b "github.com/levi380/contrib/borm"
)

type ShopGameClassManage struct {
	ID            int64  `json:"id" borm:"id"`                           // ID
	ShopID        int64  `json:"shop_id" borm:"shop_id"`                 // 门店ID
	GameClass     string `json:"game_class" borm:"game_class"`           // 游戏分类
	GameClassName string `json:"game_class_name" borm:"game_class_name"` // 游戏分类名称
	Status        int64  `json:"status" borm:"status"`                   // 开关状态 1:开启 2:关闭
	Sort          int64  `json:"sort" borm:"sort"`                       // 排序
	CreatedAt     int64  `json:"created_at" borm:"created_at"`           // 创建时间
	UpdatedAt     int64  `json:"updated_at" borm:"updated_at"`           // 更新时间
	UpdatedName   string `json:"updated_name" borm:"updated_name"`       // 更新人
	CanUpdated    bool   `json:"can_updated"`
}

type ShopGameClassCache struct {
	ShopId    string `json:"shop_id"`
	GameClass string `json:"game_class"`
}

func GetShopGameClassCacheKey(shopId string) string {
	return fmt.Sprintf("shop:gs:manage:%s", shopId)
}

// GetDomainAvailableGameCategoryMap 获取域名可用的游戏分类map
func GetDomainAvailableGameCategoryMap(fctx *fasthttp.RequestCtx, db *sql.DB, rdb *redis.ClusterClient) (map[string]bool, error) {

	rsp := make(map[string]bool)
	domain := DomainGetByReq(fctx)
	domain = GetNormalizeDomain(domain)
	sid, _ := ShopDomainConversion(rdb, domain)
	if sid == "" {
		fmt.Println("GetDomainAvailableGameCategoryMap.Shop.Empty", domain)
		//未找到sid 全部放行
		rsp = map[string]bool{
			GameTypeCasino:  true,
			GameTypeFish:    true,
			GameTypeSlot:    true,
			GameTypeSport:   true,
			GameTypeTable:   true,
			GameTypeMini:    true,
			GameTypeLottery: true,
		}

		return rsp, nil
	}

	shopId, _ := strconv.ParseInt(sid, 10, 64)
	datas, err := GetShopAvailableGameCategories(fctx, db, rdb, shopId)
	if err != nil {
		fmt.Println("GetDomainAvailableGameCategoryMap.Shop.Cate.ERR", shopId, err)
		return rsp, err
	}

	if len(datas) == 0 {
		fmt.Println("GetDomainAvailableGameCategoryMap.Empty", shopId)
		return rsp, nil
	}

	for _, data := range datas {
		rsp[data.GameClass] = true
	}

	return rsp, nil
}

// GetShopAvailableGameCategoryMap 获取门店可用的游戏分类map
func GetShopAvailableGameCategoryMap(fctx *fasthttp.RequestCtx, db *sql.DB,
	rdb *redis.ClusterClient, shopId int64) (map[string]bool, error) {

	rsp := make(map[string]bool)
	datas, err := GetShopAvailableGameCategories(fctx, db, rdb, shopId)
	if err != nil {
		return nil, err
	}

	if len(datas) == 0 {
		return rsp, nil
	}

	for _, data := range datas {
		rsp[data.GameClass] = true
	}

	return rsp, nil
}

// GetShopAvailableGameCategories 获取门店可用的游戏分类
func GetShopAvailableGameCategories(fctx *fasthttp.RequestCtx, db *sql.DB,
	rdb *redis.ClusterClient, shopId int64) ([]ShopGameClassCache, error) {

	var (
		err     error
		rsp     []ShopGameClassCache
		manages []ShopGameClassManage
	)

	sid := fmt.Sprintf("%d", shopId)
	key := GetShopGameClassCacheKey(sid)
	payload, _ := rdb.Get(fctx, key).Bytes()
	if len(payload) > 0 {
		err = json.Unmarshal(payload, &rsp)
		if err != nil {
			fmt.Println("GetShopGameClasses.Unmarshal.ERR", shopId, err)
		}
		if len(rsp) > 0 {
			return rsp, nil
		}
	}

	t := b.Table(db, "fb_shop_game_class_manage").Debug()
	_, err = t.Where(b.Eq("shop_id", sid), b.Eq("status", 1)).Select(&manages)
	if err != nil {
		return rsp, err
	}

	if len(manages) == 0 {
		return rsp, nil
	}

	for _, manage := range manages {
		rsp = append(rsp, ShopGameClassCache{
			ShopId:    fmt.Sprintf("%d", manage.ShopID),
			GameClass: manage.GameClass,
		})
	}

	payload, _ = helper.JsonMarshal(rsp)
	rdb.Set(fctx, key, payload, 7*24*time.Hour)

	return rsp, nil
}
