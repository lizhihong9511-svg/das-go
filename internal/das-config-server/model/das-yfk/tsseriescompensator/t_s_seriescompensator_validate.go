package tsseriescompensator

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSSeriescompensator) TSSeriescompensatorValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"substation":        {"required"},
		"voltagelevel":      {"required"},
		"name":              {"required"},
		"model":             {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"R":                 {"required"},
		"X":                 {"required"},
		"X0":                {"required"},
		"RATEKV":            {"required"},
		"RATEA":             {"required"},
		"REACTANCE":         {"required"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"substation":        {"required:厂站为必填项"},
		"voltagelevel":      {"required:电压等级为必填项"},
		"name":              {"required:名称为必填项"},
		"model":             {"required:模型为必填项"},
		"connectivitynodei": {"required:起节点为必填项"},
		"connectivitynodej": {"required:终节点为必填项"},
		"R":                 {"required:电阻(标幺)为必填项"},
		"X":                 {"required:电抗(标幺)为必填项"},
		"X0":                {"required:零序电抗(标幺)为必填项"},
		"RATEKV":            {"required:额定电压(千伏)为必填项"},
		"RATEA":             {"required:额定电流(安培)为必填项"},
		"REACTANCE":         {"required:电抗率(%)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
