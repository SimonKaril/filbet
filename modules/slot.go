package modules

import (
	"fmt"

	"github.com/bytedance/gopkg/util/xxhash3"
)

func GetSlot(str string) string {

	idx := xxhash3.HashString(str) % 100
	return fmt.Sprintf("%d", idx)
}
