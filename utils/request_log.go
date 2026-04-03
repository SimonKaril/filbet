package utils

import (
	"fmt"
	"sort"
	"strings"

	"github.com/valyala/fasthttp"
)

// BuildReqLogPrefix 构建请求日志前缀，按 key A-Z 排序拼接参数。
func BuildReqLogPrefix(provider, method string, pArgs map[string]string) string {
	provider = strings.TrimSpace(provider)
	method = strings.TrimSpace(method)
	if provider == "" {
		provider = "unknown"
	}
	if method == "" {
		method = "unknown"
	}
	if len(pArgs) == 0 {
		return fmt.Sprintf("single_%s_t.%s.", strings.ToUpper(provider), method)
	}

	keys := make([]string, 0, len(pArgs))
	for k := range pArgs {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", key, pArgs[key]))
	}

	return fmt.Sprintf("single_%s_t.%s.%s", strings.ToUpper(provider), method, strings.Join(parts, ","))
}

// ReqInfoF 记录信息日志，并统一追加请求前缀。
func ReqInfoF(ctx *fasthttp.RequestCtx, provider, method string, pArgs map[string]string, format string, args ...interface{}) {
	prefix := BuildReqLogPrefix(provider, method, pArgs)
	message := fmt.Sprintf(format, args...)
	ctx.Logger().Printf("%s INFO: %s", prefix, message)
}

// ReqErrorF 记录错误日志，并统一追加请求前缀。
func ReqErrorF(ctx *fasthttp.RequestCtx, provider, method string, pArgs map[string]string, format string, args ...interface{}) {
	prefix := BuildReqLogPrefix(provider, method, pArgs)
	message := fmt.Sprintf(format, args...)
	ctx.Logger().Printf("%s ERROR: %s", prefix, message)
}
