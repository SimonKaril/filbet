package modules

import (
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

const (
	defaultRedisKeyPrefix = "rlock:"
	lockTimeout           = 20 * time.Second
)

func Lock(red *redis.ClusterClient, id string) error {

	val := fmt.Sprintf("%s%s", defaultRedisKeyPrefix, id)
	ok, err := red.SetNX(ctx, val, "1", lockTimeout).Result()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("lock failed")
	}

	return nil
}

func LockRelease(red *redis.ClusterClient, id string) error {

	val := fmt.Sprintf("%s%s", defaultRedisKeyPrefix, id)
	err := red.Del(ctx, val).Err()
	return err
}

func LockTTL(red *redis.ClusterClient, id string, ttl time.Duration) error {

	val := fmt.Sprintf("%s%s", defaultRedisKeyPrefix, id)
	ok, err := red.SetNX(ctx, val, "1", ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("lock failed")
	}
	return nil
}

func LockSetExpire(red *redis.ClusterClient, id string, expiration time.Duration) error {

	val := fmt.Sprintf("%s%s", defaultRedisKeyPrefix, id)
	ok, err := red.Expire(ctx, val, expiration).Result()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("lock failed")
	}

	return nil
}
