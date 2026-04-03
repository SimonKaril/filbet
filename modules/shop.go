package modules

import (
	"fmt"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
	"strconv"
	"strings"
)

type Shops struct {
	ID           int64  `json:"id" borm:"id"`
	Name         string `json:"name" borm:"name"`                   // 门店名
	Address      string `json:"address" borm:"address"`             // 门店地址
	Domains      string `json:"domains" borm:"domains"`             // 域名
	State        int64  `json:"state" borm:"state"`                 // 1:开启 2:关闭
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
	Note         string `json:"note" borm:"note"`                   // 备注
	Reviewer     string `json:"reviewer" borm:"reviewer"`           // 操作人
	ReviewerTime int64  `json:"reviewer_time" borm:"reviewer_time"` // 创建时间
	Sort         int64  `json:"sort" borm:"sort"`                   // 排序
}

func ShopDomainConversion(red *redis.ClusterClient, domain string) (string, error) {
	if domain == "" {
		fmt.Println("ShopDomainConversion called with empty value")
		return "", nil
	}

	result, err := red.HGet(ctx, "shop:domain", domain).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}
		fmt.Printf("ShopDomainConversion code '%s' not found in Redis\n", domain)
		return "", err
	}

	return result, nil
}

func GetShopCache(red *redis.ClusterClient, id string) (Shops, error) {
	var data Shops
	result, err := red.HGet(ctx, "mh:shop", id).Bytes()
	if err != nil {
		if err == redis.Nil {
			return data, nil
		}
		fmt.Printf("GetShopCache id '%s' err %s not found in Redis\n", id, err)
		return data, err
	}
	err1 := helper.JsonUnmarshal(result, &data)
	if err1 != nil {
		fmt.Println("GetShopCache err ", err1)
		return data, err1
	}

	return data, nil
}

func GetShopAll(red *redis.ClusterClient) (map[int]Shops, error) {
	var data = make(map[int]Shops)

	result, err := red.HGetAll(ctx, "mh:shop").Result()
	if err != nil {
		if err == redis.Nil {
			return data, nil
		}
		fmt.Printf("GetShopCache err %s not found in Redis\n", err)
		return data, err
	}

	for k, v := range result {
		var info Shops
		err1 := helper.JsonUnmarshal([]byte(v), &info)
		if err1 != nil {
			fmt.Println("GetShopCache err ", err1)
			continue
		}
		id, _ := strconv.Atoi(k)
		data[id] = info
	}
	return data, nil
}

func DomainGetByReq(fctx *fasthttp.RequestCtx) string {

	domain := string(fctx.Host())
	forwardDomain := string(fctx.Request.Header.Peek("X-Forward-Host"))
	if forwardDomain != "" {
		domain = forwardDomain
	}

	if idx := strings.IndexByte(domain, ':'); idx >= 0 {
		return domain[:idx]
	}

	return domain

}
