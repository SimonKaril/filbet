package modules

import (
	"fmt"
	"github.com/levi380/contrib/conn"
)

func NewIdGenerator(addr []string, pwd string) *IdGenerator {
	rdb := conn.InitRedisCluster(addr, pwd, 0, 10)
	return &IdGenerator{
		redis: rdb,
	}
}

// GenTransactionId 生成账变ID
func GenTransactionId(walletTy int) (string, error) {

	if idGen == nil {
		return "", fmt.Errorf("idgen is nil")
	}

	tag, err := GetTransTabByTy(walletTy)
	if err != nil {
		return "", fmt.Errorf("get tag err %d %v", walletTy, err)
	}

	if tag == "" {
		return "", fmt.Errorf("empty tag %d", walletTy)
	}

	id, err := idGen.NextID(tag)
	if err != nil {
		return "", fmt.Errorf("gen id error %s %v", tag, err)
	}

	if id < 0 {
		return "", fmt.Errorf("id too small %s %d", tag, id)
	}

	return fmt.Sprintf("%d", id), nil
}

// GenId 生成ID
func GenId(tag string) (string, error) {

	if tag == "" {
		return "", fmt.Errorf("empty tag")
	}

	if idGen == nil {
		return "", fmt.Errorf("idgen is nil")
	}

	id, err := idGen.NextID(tag)
	if err != nil {
		return "", fmt.Errorf("gen id error %s %v", tag, err)
	}

	if id < 0 {
		return "", fmt.Errorf("id too small %s %d", tag, id)
	}

	return fmt.Sprintf("%d", id), nil
}
