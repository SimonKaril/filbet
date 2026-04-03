package modules

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	WebauthnAuthTemporaryKey = "webauthn:temporary:"
	WebAuthnExpiration       = 5 * time.Minute
)

func SetTemporaryToken(rds *redis.ClusterClient, key, val string) error {
	key = fmt.Sprintf("%v%v", WebauthnAuthTemporaryKey, key)
	return rds.SetNX(ctx, key, val, WebAuthnExpiration).Err()
}

func GetTemporaryToken(rds *redis.ClusterClient, key string) (string, error) {
	key = fmt.Sprintf("%v%v", WebauthnAuthTemporaryKey, key)
	val, err := rds.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

func CheckTemporaryToken(rds *redis.ClusterClient, key, val string) error {
	token, err := GetTemporaryToken(rds, key)
	if err != nil {
		return err
	}
	if token != val {
		return fmt.Errorf("invalid token")
	}
	return nil
}
func RandNum(n int) (int, error) {
	if n <= 0 {
		return 0, fmt.Errorf("位数必须大于 0")
	}

	// 1. 计算最小值 (min) 和最大值 (max)
	xmin := int(math.Pow10(n - 1))
	xmax := int(math.Pow10(n)) - 1

	// 2. 计算范围大小 (rangeSize)
	rangeSize := xmax - xmin + 1

	// 3. 生成随机数
	// rand.IntN(N) 返回 [0, N) 范围内的随机非负整数
	// V2 包会自动处理播种，无需手动 rand.Seed()
	// 注意：我们直接使用 rand.IntN，它返回的是 int 类型
	randomNumber := rand.IntN(rangeSize) + xmin

	return randomNumber, nil
}
