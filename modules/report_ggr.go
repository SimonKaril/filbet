package modules

import (
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"time"
)

type ReportGGR struct {
	ID             string                  `json:"id" borm:"id"`
	Day            int                     `json:"day" borm:"day"`
	Weekday        int                     `json:"weekday" borm:"weekday"`
	Hour           int                     `json:"hour" borm:"hour"`
	Period         int                     `json:"period" borm:"period"`
	CurDailyGGR    string                  `json:"cur_daily_ggr" borm:"cur_daily_ggr"`
	CurDailyCfgGGR string                  `json:"cur_daily_cfg_ggr" borm:"cur_daily_cfg_ggr"`
	HourMaxGGR     string                  `json:"hour_max_ggr" borm:"hour_max_ggr"`
	PeriodMaxGGR   string                  `json:"period_max_ggr" borm:"period_max_ggr"`
	Ggr            string                  `json:"ggr" borm:"ggr"`
	Detail         string                  `json:"detail"  borm:"detail"`
	Percent        string                  `json:"percent"  borm:"percent"`
	CreatedAt      int64                   `json:"created_at" borm:"created_at"`
	UpdateAt       int64                   `json:"updated_at" borm:"updated_at"`
	NodeDetail     map[int]ReportGGRDetail `json:"node_detail,omitempty"`
}

type ReportGGRDetail struct {
	Node           int    `json:"node"`
	Ggr            string `json:"ggr" borm:"ggr"`
	CurDailyGGR    string `json:"cur_daily_ggr" borm:"cur_daily_ggr"`
	BetAmount      string `json:"bet_amount" borm:"bet_amount"`
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount"`
	Orders         int    `json:"orders" borm:"orders"`
	Players        int    `json:"players" borm:"players"`
	Logged         int    `json:"logged" borm:"logged"`
}

type GGRNodePercent struct {
	Node    int    `json:"node"`
	Percent string `json:"percent"`
}

func ReportGGRFindWithCache(rdb *redis.ClusterClient, db *sql.DB,
	day, hour, period int) (ReportGGR, error) {

	data := reportGGRFindByCache(rdb, day, hour, period)
	if data.ID != "" {
		return data, nil
	}

	data, err := ReportGGRFind(db, day, hour, period)
	if err != nil {
		return data, err
	}

	if data.ID != "" {
		return data, nil
	}

	//构建缓存
	key := fmt.Sprintf("ggrdispatch:%d:%d:%d", day, hour, period)
	payload, _ := cbor.Marshal(data)
	rdb.Set(ctx, key, payload, 2*time.Hour)

	return data, nil
}

func reportGGRFindByCache(rdb *redis.ClusterClient, day, hour, period int) ReportGGR {

	var data ReportGGR

	key := fmt.Sprintf("ggrdispatch:%d:%d:%d", day, hour, period)
	payload, _ := rdb.Get(ctx, key).Bytes()
	if len(payload) <= 0 {
		return data
	}

	_ = cbor.Unmarshal(payload, &data)
	return data
}

func ReportGGRFind(db *sql.DB, day, hour, period int) (ReportGGR, error) {

	var data ReportGGR

	conds := []any{
		b.Eq("day", day),
		b.Eq("hour", hour),
		b.Eq("period", period),
	}
	_, err := b.Table(db, "fb_report_ggr").Debug().Where(conds...).Limit(1).Select(&data)
	if err != nil {
		return data, err
	}

	if data.ID == "" {
		return data, nil
	}

	var details []ReportGGRDetail
	_ = helper.JsonUnmarshal([]byte(data.Detail), &details)
	data.NodeDetail = make(map[int]ReportGGRDetail)
	for _, item := range details {
		data.NodeDetail[item.Node] = item
	}

	return data, nil
}
