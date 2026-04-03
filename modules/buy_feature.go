package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"strings"
	"time"
)

type BuyFeature struct {
	Id               string `json:"id" borm:"id" db:"id"`                                        //我方记录ID
	Uid              string `json:"uid" borm:"uid" db:"uid"`                                     //用户ID
	Username         string `json:"username" borm:"username" db:"username"`                      //玩家账号
	Phone            string `json:"phone" borm:"phone" db:"phone"`                               //手机号
	ParentUid        string `json:"parent_uid" borm:"parent_uid" db:"parent_uid"`                //上级uid
	ParentName       string `json:"parent_name" borm:"parent_name" db:"parent_name"`             //上级代理
	ParentBillNo     uint64 `json:"parent_bill_no" borm:"parent_bill_no" db:"parent_bill_no"`    //购买单号
	CurrentBillNo    uint64 `json:"current_bill_no" borm:"current_bill_no" db:"current_bill_no"` //当前旋转的单号
	Tester           int64  `json:"tester" borm:"tester" db:"tester"`                            //账号类型
	VenueId          string `json:"venue_id" borm:"venue_id" db:"venue_id"`                      //厂商ID
	VenueName        string `json:"venue_name" borm:"venue_name" db:"venue_name"`                //厂商名称
	GameClass        string `json:"game_class" borm:"game_class" db:"game_class"`                //游戏类型
	GameId           string `json:"game_id" borm:"game_id" db:"game_id"`                         //系统游戏id
	VenueGameId      string `json:"venue_game_id" borm:"venue_game_id" db:"venue_game_id"`       //厂商游戏id
	State            int    `json:"state" borm:"state" db:"state"`                               //状态 1:进行中 2:已完成
	BetAmount        string `json:"bet_amount" borm:"bet_amount" db:"bet_amount"`                //购买金额
	NetAmount        string `json:"net_amount" borm:"net_amount" db:"net_amount"`                //输赢金额
	CreatedAt        int64  `json:"created_at" borm:"created_at" db:"created_at"`                //创建时间
	UpdatedAt        int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`                //更新时间
	UpdatedUid       string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName      string `json:"updated_name" borm:"updated_name"`
	CurrNetAmount    string `json:"curr_net_amount,omitempty"`
	GameEnName       string `json:"game_en_name,omitempty"`
	ParentBillNoStr  string `json:"parent_bill_no_str,omitempty"`
	CurrentBillNoStr string `json:"current_bill_no_str,omitempty"`
}

type MemberCurrentBuyFeature struct {
	BillNo     string `json:"bill_no" `     //单号
	Uid        string `json:"uid" `         //用户ID
	Username   string `json:"username"`     //玩家账号
	Phone      string `json:"phone"`        //手机号
	VenueId    string `json:"venue_id"`     //厂商ID
	VenueName  string `json:"venue_name"`   //厂商名称
	GameId     string `json:"game_id"`      //系统游戏id
	GameEnName string `json:"game_en_name"` //游戏英文名称
}

func GetMemberCurrentBuyFeatureNumCacheKey(uid string) string {
	return fmt.Sprintf("cur_buyfeature_nums:%s", uid)
}

func GetMemberCurrentBuyFeatureCacheKey(uid string) string {
	return fmt.Sprintf("mb_cur_buyfeature:%s", uid)
}

func MemberCurrentBuyFeatureExist(rdb *redis.ClusterClient, uid string) bool {

	key := GetMemberCurrentBuyFeatureNumCacheKey(uid)
	count, _ := rdb.HLen(ctx, key).Result()

	return count > 0
}

func GetCurrentBuyFeatureWithCache(db *sql.DB, rdb *redis.ClusterClient,
	uid string) ([]MemberCurrentBuyFeature, error) {

	var (
		err   error
		datas []MemberCurrentBuyFeature
	)

	key := GetMemberCurrentBuyFeatureCacheKey(uid)
	payload, _ := rdb.Get(ctx, key).Bytes()
	if len(payload) > 0 {
		err = helper.JsonUnmarshal(payload, &datas)
		if err != nil {
			fmt.Printf("GetCurrentBuyFeatureWithCache.Unmarshal.ERR %s %v \n", uid, err)
		}

		if len(datas) > 0 {
			return datas, nil
		}
	}

	datas, err = GetMemberCurrentBuyFeature(db, rdb, uid)
	if err != nil {
		return datas, err
	}

	if len(datas) == 0 {
		return datas, nil
	}

	payload, _ = helper.JsonMarshal(datas)
	rdb.Set(ctx, key, payload, 24*time.Hour)

	return datas, nil
}

func GetMemberCurrentBuyFeature(db *sql.DB, rdb *redis.ClusterClient,
	uid string) ([]MemberCurrentBuyFeature, error) {

	var (
		err   error
		datas []BuyFeature
		resp  []MemberCurrentBuyFeature
	)

	conds := []any{
		b.Eq("uid", uid),
		b.Eq("state", 1),
	}

	_, err = b.Table(db, "fb_buy_features").Where(conds...).Select(&datas)
	if err != nil {
		return resp, err
	}

	if len(datas) == 0 {
		return resp, nil
	}

	for _, data := range datas {
		game, _ := GameFindByIdWithCache(db, rdb, cfg.Prefix, data.GameId)
		resp = append(resp, MemberCurrentBuyFeature{
			Uid:        data.Uid,
			Username:   data.Username,
			Phone:      data.Phone,
			VenueId:    data.VenueId,
			VenueName:  strings.ToUpper(data.VenueName),
			GameId:     data.GameId,
			GameEnName: game.EnName,
		})
	}

	return resp, nil
}
