package modules

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// ChannelDomain 渠道域名配置表
type ChannelDomain struct {
	ID          string `json:"id" borm:"id"`                     // ID
	Domain      string `json:"domain" borm:"domain"`             // 域名URL
	Desc        string `json:"desc" borm:"desc"`                 // 域名描述
	Ty          int64  `json:"ty" borm:"ty"`                     // 1普通,2推广渠道
	State       int64  `json:"state" borm:"state"`               // 状态 1启用 2禁用
	IsShare     int64  `json:"is_share" borm:"is_share"`         // 状态 1设置分享域名
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	CreatorName string `json:"creator_name" borm:"creator_name"` // 创建人
	CreatorUid  string `json:"creator_uid" borm:"creator_uid"`   // 更新人uid
}

type ChannelDepositTpl struct {
	ID          string `json:"id" borm:"id"`                     // ID
	Name        string `json:"name" borm:"name"`                 // 充值模版名称
	Ty          int64  `json:"ty" borm:"ty"`                     // ty
	MinAmount   string `json:"min_amount" borm:"min_amount"`     // min_amount
	Config      string `json:"config" borm:"config"`             // 流水倍数
	Multiple    string `json:"multiple" borm:"multiple"`         // 流水倍数
	State       int64  `json:"state" borm:"state"`               // 状态 1启用 2禁用
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	CreatorName string `json:"creator_name" borm:"creator_name"` // 创建人
	CreatorUid  string `json:"creator_uid" borm:"creator_uid"`   // 更新人uid
}

type ChannelPromotionGroup struct {
	ID          string `json:"id" borm:"id"`
	Name        string `json:"name" borm:"name"`
	Count       int64  `json:"count" borm:"count"`
	CreatorName string `json:"creator_name" borm:"creator_name"`
	CreatorUid  string `json:"creator_uid" borm:"creator_uid"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	UpdatedName string `json:"updated_name" borm:"updated_name"`
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`
}

type FbChannelPromotion struct {
	ID                   string `json:"id" borm:"id"`                                       // 广告ID
	Name                 string `json:"name" borm:"name"`                                   // 渠道名称
	GroupId              string `json:"group_id" borm:"group_id"`                           // 渠道分组ID
	DomainId             string `json:"domain_id" borm:"domain_id"`                         // 域名ID
	EntryPage            int64  `json:"entry_page" borm:"entry_page"`                       // 入口页面,0游戏页,1H5推广页,2下载页,3注册页
	DistributionChannels int64  `json:"distribution_channels" borm:"distribution_channels"` // 投放渠道,0常规,1FB-API,2FB-pixel,3GA-API,4GA-pixel
	Config               string `json:"config" borm:"config"`                               // 埋点配置(json)
	DepositTplId         string `json:"deposit_tpl_id" borm:"deposit_tpl_id"`               // 普通充值模版ID
	FirstDepositId       string `json:"first_deposit_id" borm:"first_deposit_id"`           // 首充充值模版ID
	Free                 string `json:"free" borm:"free"`                                   // 服务费
	State                int64  `json:"state" borm:"state"`                                 // 状态：0-关闭 1-开启
	CreatorName          string `json:"creator_name" borm:"creator_name"`                   // 创建人
	CreatorUid           string `json:"creator_uid" borm:"creator_uid"`                     // 创建人ID
	CreatedAt            int64  `json:"created_at" borm:"created_at"`                       // 创建时间(毫秒)
	UpdatedName          string `json:"updated_name" borm:"updated_name"`                   // 修改人
	UpdatedUid           string `json:"updated_uid" borm:"updated_uid"`                     // 修改人ID
	UpdatedAt            int64  `json:"updated_at" borm:"updated_at"`                       // 修改时间(毫秒)
}

type ChannelManageCache struct {
	Status bool                           `json:"status"`
	Data   map[string]*FbChannelPromotion `json:"data"`
}

func ChannelPromotionConfig(memberRedis *redis.ClusterClient, prefix, chId string) (*FbChannelPromotion, error) {
	key := fmt.Sprintf("%s:channel_promotions:config", prefix)
	result, err := memberRedis.Get(context.Background(), key).Result()
	if err != nil {
		return nil, err
	}

	var cache ChannelManageCache
	err = cbor.Unmarshal([]byte(result), &cache)
	if err != nil {
		return nil, fmt.Errorf("Channel cache data parsing failed")
	}

	if !cache.Status {
		return nil, fmt.Errorf("Channel cache data is temporarily unavailable")
	}

	if buriedPoint, ok := cache.Data[chId]; ok {
		return buriedPoint, nil
	}

	return nil, fmt.Errorf("The channel information does not exist or is disabled.")
}

func ChannelDepositTplSelect(db *sql.DB, red *redis.ClusterClient, chId string, firstDeposit bool, minAmounts string, maxAmounts string) (options []string, minAmount string) {
	minAmount = minAmounts
	var channelPromotionData FbChannelPromotion
	_, err := b.Table(db, "fb_channel_promotion").Where(b.Eq("id", chId)).Select(&channelPromotionData)
	if err != nil {
		fmt.Println("ChannelDepositTplSelect fb_channel_promotion err ", err)
		return
	}

	if len(channelPromotionData.ID) > 0 {
		var (
			conds      []interface{}
			depositTpl ChannelDepositTpl
		)

		minAmountFloat, err := decimal.NewFromString(minAmounts)
		if err != nil {
			fmt.Println("ChannelDepositTplSelect  minAmountFloatdecimal.NewFromString err ", err)
			return
		}

		maxAmountFloat, err := decimal.NewFromString(maxAmounts)
		if err != nil {
			fmt.Println("ChannelDepositTplSelect maxAmountFloat decimal.NewFromString err ", err)
			return
		}

		if firstDeposit {
			conds = append(conds, b.Eq("id", channelPromotionData.FirstDepositId))
		} else {
			conds = append(conds, b.Eq("id", channelPromotionData.DepositTplId))
		}
		_, err = b.Table(db, "fb_channel_deposit_tpl").Where(conds...).Select(&depositTpl)
		if err != nil {
			fmt.Println("ChannelDepositTplSelect fb_channel_deposit_tpl err ", err)
			return
		}

		if len(depositTpl.ID) > 0 {
			depositTplMinAmount, _ := decimal.NewFromString(depositTpl.MinAmount)
			if depositTplMinAmount.GreaterThanOrEqual(minAmountFloat) {
				minAmount = depositTpl.MinAmount
			}
			if len(depositTpl.Config) > 0 {
				var stepVal []int64
				err = helper.JsonUnmarshal([]byte(depositTpl.Config), &stepVal)
				if err != nil {
					fmt.Println("ChannelDepositTplSelect v err ", err, " depositTpl ", depositTpl)
					return
				}
				for _, v := range stepVal {
					if v <= 0 {
						continue
					}

					stepAmount := decimal.NewFromInt(v)
					if stepAmount.GreaterThanOrEqual(minAmountFloat) && stepAmount.LessThanOrEqual(maxAmountFloat) {
						options = append(options, stepAmount.String())
					}
				}
			}
		}

	}
	return
}
