package modules

import (
	"database/sql"
	"errors"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/validator"
	"github.com/redis/go-redis/v9"
	"net/url"
	"strconv"
	"strings"
)

// GetUidByPhones 用缓存中phone 换取 uid
func GetUidByPhones(db *sql.DB, rdb *redis.ClusterClient, phone string,
	maxLength int, reSearchDB bool) ([]int64, error) {

	var (
		uids           []int64
		notFoundPhones []string
	)

	phones := GetValidPhone(phone)
	if len(phones) == 0 {
		return uids, nil
	}

	if len(phones) > maxLength {
		return uids, errors.New("phone out of range")
	}

	redisKey := "mh:phone"
	cli := rdb.HMGet(ctx, redisKey, phones...)
	val := cli.Val()
	for i, v := range val {

		uidStr, ok := v.(string)
		if !ok {
			continue
		}

		uid, _ := strconv.ParseInt(uidStr, 10, 64)
		if uid > 0 {
			uids = append(uids, uid)
		} else {
			if reSearchDB {
				notFoundPhones = append(notFoundPhones, phones[i])
			}
		}
	}

	if len(notFoundPhones) == 0 {
		return uids, nil
	}

	var members []Member
	_, _ = b.Table(db, "fb_members").Fields("uid").
		Where(b.In("phone", notFoundPhones)).Select(&members)

	if len(members) == 0 {
		return uids, nil
	}

	for _, m := range members {
		uid, _ := strconv.ParseInt(m.Uid, 10, 64)
		uids = append(uids, uid)
	}

	return uids, nil
}

func GetValidPhone(phoneStr string) []string {

	var res []string
	phones := strings.Split(phoneStr, ",")

	for _, phone := range phones {
		if !validator.PhPhone(strings.TrimSpace(phone)) {
			continue
		}
		res = append(res, phone)
	}

	return res
}

func GetNormalizeDomain(link string) string {

	link = strings.TrimSpace(link)
	if link == "" {
		return ""
	}

	if !strings.Contains(link, "://") {
		link = "https://" + link
	}

	u, err := url.Parse(link)
	if err != nil {
		fmt.Printf("link invalid.link:%s\n", link)
		return ""
	}

	host := u.Hostname()
	domain := strings.TrimPrefix(host, "www.")

	return domain
}
