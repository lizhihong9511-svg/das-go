package tsaclinesegment

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSAclinesegment) TSAclinesegmentValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"name":              {"required"},
		"isubstation":       {"required"},
		"zsubstation":       {"required"},
		"ivoltagelevel":     {"required"},
		"zvoltagelevel":     {"required"},
		"line":              {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"linetype":          {"numeric"},
		"linemodel":         {"required"},
		"length":            {"required"},
		"ratedcur":          {"required"},
		"r":                 {"required"},
		"x":                 {"required"},
		"g":                 {"required"},
		"b":                 {"required"},
		"r0":                {"required"},
		"x0":                {"required"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"name":              {"required:名称为必填项"},
		"isubstation":       {"required:起厂站为必填项"},
		"zsubstation":       {"required:终厂站为必填项"},
		"ivoltagelevel":     {"required:起电压等级为必填项"},
		"zvoltagelevel":     {"required:终电压等级为必填项"},
		"line":              {"required:所属线路为必填项"},
		"connectivitynodei": {"required:起节点为必填项"},
		"connectivitynodej": {"required:终节点为必填项"},
		"linetype":          {"numeric:架空/电缆/海缆必须为数字"},
		"linemodel":         {"required:线路型号为必填项"},
		"length":            {"required:线路长度(千米)为必填项"},
		"ratedcur":          {"required:电流限值(安)为必填项"},
		"r":                 {"required:电阻(标幺)为必填项"},
		"x":                 {"required:电抗(标幺)为必填项"},
		"g":                 {"required:电导(标幺)为必填项"},
		"b":                 {"required:电纳(标幺)为必填项"},
		"r0":                {"required:零序电阻(标幺)为必填项"},
		"x0":                {"required:零序电抗(标幺)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
