// @File operator_dictionary.go
// @Description 系统操作者（@@XXX@@）的「标识 / 中文名 / 英文名」单一数据源
//
// 背景：t_history_operate.operator 存在两种合法存法——
//   - 存量数据：go-control/util.GetOperator 转换后的中文名（如"智能调度服务"）
//   - 收敛后数据：原始系统标识（如"@@DISPATCH@@"）
//
// 落库归一化、查询筛选、展示翻译三处都必须以本表为唯一依据，
// 新增系统操作者时只改 SystemOperators 即可三处同时生效。
package common

import "strings"

// SystemOperator 系统操作者的三种等价表示。
type SystemOperator struct {
	Code string // 落库标识，也是对外协议中的 operator 取值
	Zh   string // 中文展示名（存量数据的落库值）
	En   string // 英文展示名
}

// SystemOperators 系统操作者清单（新增身份只改这里）。
// 必须与 go-control 侧 SystemOperatorPrefixes 的标识保持一致。
var SystemOperators = []SystemOperator{
	{"@@JOINCTRL@@", "联动操作", "Linkage operation"},
	{"@@SCHEDULEDTASK@@", "定时任务操作", "Scheduled task operation"},
	{"@@DISPATCH@@", "智能调度服务", "Intelligent dispatch service"},
	{"@@FAULT@@", "故障自愈服务", "Fault self-healing service"},
	{"@@TERMINAL@@", "终端管理服务", "Terminal management service"},
	{"@@TOPO@@", "拓扑服务", "Topology service"},
	{"@@AUTO_BALANCE@@", "自平衡服务", "Self-balancing service"},
	{"@@BLACK_START@@", "黑启动服务", "Black start service"},
}

// CanonicalSystemOperator 将系统身份的任一表示（标识/中文名/英文名）统一成标识；
// 真实用户名（Admin、张三等）不在表内，原样返回。
func CanonicalSystemOperator(operator string) string {
	if operator == "" {
		return operator
	}
	for _, o := range SystemOperators {
		if operator == o.Code || operator == o.Zh || strings.EqualFold(operator, o.En) {
			return o.Code
		}
	}
	return operator
}

// SystemOperatorChineseByCode 仅按标识返回中文名；非标识原样返回。
// 与 go-control 收到系统消息时的语义严格一致（只认 "@@XXX@@"），不误伤真实用户名。
func SystemOperatorChineseByCode(operator string) string {
	for _, o := range SystemOperators {
		if operator == o.Code {
			return o.Zh
		}
	}
	return operator
}

// SystemOperatorChinese 返回系统身份的中文展示名；非系统身份原样返回。
func SystemOperatorChinese(operator string) string {
	for _, o := range SystemOperators {
		if operator == o.Code || operator == o.Zh || strings.EqualFold(operator, o.En) {
			return o.Zh
		}
	}
	return operator
}

// SystemOperatorEnglish 返回系统身份的英文展示名；非系统身份返回 ok=false。
func SystemOperatorEnglish(operator string) (string, bool) {
	for _, o := range SystemOperators {
		if operator == o.Code || operator == o.Zh || strings.EqualFold(operator, o.En) {
			return o.En, true
		}
	}
	return "", false
}

// SystemOperatorCodesByKeyword 把筛选关键词扩展成候选标识列表。
//
// 用于查询侧兼容两种存法：关键词命中 标识/中文名/英文名 任一子串即纳入候选，
// 调用方据此拼 "(operator LIKE ? OR operator IN ?)"，从而同时命中存量中文行与新标识行。
// 未命中任何系统身份（如真实用户名）时返回 nil，调用方退回纯 LIKE。
func SystemOperatorCodesByKeyword(keyword string) []string {
	if keyword == "" {
		return nil
	}
	lower := strings.ToLower(keyword)
	var codes []string
	for _, o := range SystemOperators {
		if strings.Contains(strings.ToLower(o.Code), lower) ||
			strings.Contains(o.Zh, keyword) ||
			strings.Contains(strings.ToLower(o.En), lower) {
			codes = append(codes, o.Code)
		}
	}
	return codes
}
