package modules

import (
	"errors"
	"fmt"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

type SwitchWithTimeCfg struct {
	Current  int   `json:"current"`
	Target   int   `json:"target"`
	OpenTime int64 `json:"open_time"`
}

// GetSysConfigByKey 从redis 获取kv类型的配置的值
func GetSysConfigByKey(rdb *redis.ClusterClient, key string) (string, error) {

	cacheKey := fmt.Sprintf("config:%s", key)
	str, err := rdb.Get(ctx, cacheKey).Result()
	if err != nil {
		fmt.Println("GetSysConfigByKey", cacheKey, err)
		if errors.Is(err, redis.Nil) {
			return str, nil
		}
		return str, err
	}

	return str, nil
}

// GetSysConfigObjByKey 从redis 获取key+object 类型的配置的结果
func GetSysConfigObjByKey(rdb *redis.ClusterClient, key string, resp any) error {

	val, _ := GetSysConfigByKey(rdb, key)
	if val == "" {
		return nil
	}

	err := helper.JsonUnmarshal([]byte(val), resp)
	return err
}

// GetSysCfgByKey 获取缓存配置,支持数据类型检查
func GetSysCfgByKey[T any](rdb *redis.ClusterClient, key string) (T, error) {

	var rsp T
	val, _ := GetSysConfigByKey(rdb, key)
	if val == "" {
		return rsp, nil
	}

	rsp, err := ConfigKVParse[T](val)
	return rsp, err
}

func CkSwitchWithTimeCfg(rdb *redis.ClusterClient, key string) bool {

	var (
		ck   bool
		data SwitchWithTimeCfg
	)

	err := GetSysConfigObjByKey(rdb, key, &data)
	if err != nil {
		fmt.Println("CkSwitchWithTimeCfgERR", key, err)
		return ck
	}

	power := data.Current
	tm := time.Now().UnixMilli()
	if tm > data.OpenTime {
		power = data.Target
	}

	return power == 1
}

// ConfigKVParse KV配置解析方法
func ConfigKVParse[T any](val string) (T, error) {

	var (
		err error
		rsp T
	)

	//这里开始基础类型判断
	switch any(rsp).(type) {
	case int64:
		v, err := strconv.ParseInt(val, 10, 64)
		return any(v).(T), err
	case int:
		v, err := strconv.Atoi(val)
		return any(v).(T), err
	case string:
		return any(val).(T), err
	case float64:
		v, err := strconv.ParseFloat(val, 64)
		return any(v).(T), err
	case bool:
		v, err := strconv.ParseBool(val)
		return any(v).(T), err
	default:
		return rsp, fmt.Errorf("unsupported base type %T", rsp)
	}
}
