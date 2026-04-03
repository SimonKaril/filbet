package modules

import (
	"database/sql"
	"fmt"
	"github.com/fxamacker/cbor/v2"
	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"time"
)

// MembersBirthdayDb 会员生日表
type MembersBirthdayDb struct {
	Uid       int64 `json:"uid" borm:"uid"`               // 用户ID
	Year      int64 `json:"year" borm:"year"`             // 年
	Month     int64 `json:"month" borm:"month"`           // 月
	Day       int64 `json:"day" borm:"day"`               // 日
	CreatedAt int64 `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt int64 `json:"updated_at" borm:"updated_at"` // 更新时间
}

func MemberBirthdayFindWithCache(db *sql.DB, red *redis.ClusterClient, uid string) (MembersBirthdayDb, error) {

	var data MembersBirthdayDb
	key := "m:birthday:" + uid
	payload, _ := red.Get(ctx, key).Bytes()
	if len(payload) > 0 {
		err := cbor.Unmarshal(payload, &data)
		if err != nil {
			fmt.Println("MemberBirthdayFindWithCacheUnmarshalERR", uid, err)
		}
		if data.Uid > 0 {
			fmt.Println("MemberBirthdayFindHitCache", uid)
			return data, nil
		}
	}
	fmt.Println("MemberBirthdayFindHitDb", uid)
	data, err := MemberBirthdayFind(db, uid)
	if err != nil || data.Uid == 0 {
		return data, err
	}

	payload, _ = cbor.Marshal(data)
	red.Set(ctx, key, payload, 24*time.Hour)

	return data, nil
}

func MemberBirthdayFind(db *sql.DB, uid string) (MembersBirthdayDb, error) {

	var data MembersBirthdayDb

	conds := []interface{}{
		b.Eq("uid", uid),
	}
	_, err := b.Table(db, "fb_members_birthday").Where(conds...).Limit(1).Select(&data)

	return data, err
}
