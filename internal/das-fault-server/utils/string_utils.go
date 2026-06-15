package utils

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

/**
 * @author wangshuo1
 * @time 2026/5/27 16:01
 * @desc
 * @version 1.0
 */

// UnwrapString 去掉 Redis 外层多余的双引号
// 优先用 strconv.Unquote（标准JSON字符串，能处理转义）
// 失败降级用 strings.Trim（兼容非标准但简单的引号包裹）
func UnwrapString(s string) string {
	// 情况1：标准JSON引号串，如 "abc" 或 "a\"b"
	if unquoted, err := strconv.Unquote(s); err == nil {
		return unquoted
	}

	// 情况2：非标准但首尾是"，直接切掉
	return strings.Trim(s, `"`)
}

// UnwrapStrings 批量处理 []string
func UnwrapStrings(list []string) []string {
	res := make([]string, 0, len(list))
	for _, s := range list {
		res = append(res, UnwrapString(s))
	}
	return res
}

func NewUUID() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")
}
