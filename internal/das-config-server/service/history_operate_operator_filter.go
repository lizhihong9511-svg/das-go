// @File history_operate_operator_filter.go
// @Description t_history_operate 操作人筛选条件构造
//
// 库里 operator 存在两种合法存法：存量中文名（"智能调度服务"）与系统标识（"@@DISPATCH@@"）。
// 为了让任意一种输入（中文/中文片段/英文/英文片段/标识）都能同时命中两种存法，
// 关键词先经 common.SystemOperators 扩展成候选标识，再用 OR 并联 LIKE。

package service

import (
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/common"
)

// operatorFilter 构造"操作人"筛选的 SQL 条件与参数。
//
// 返回的表达式已带括号：调用方会把它与其他条件以 AND 串联，
// 若缺少括号，OR 的优先级更高会导致其他筛选条件被绕过（分页总数与列表也会不一致）。
func operatorFilter(keyword string) (string, []any) {
	keyword = strings.TrimSpace(keyword)
	like := "%" + keyword + "%"
	if codes := common.SystemOperatorCodesByKeyword(keyword); len(codes) > 0 {
		return "(operator LIKE ? OR operator IN ?)", []any{like, codes}
	}
	// 真实用户名（Admin、张三等）：保持原有模糊匹配行为
	return "operator LIKE ?", []any{like}
}