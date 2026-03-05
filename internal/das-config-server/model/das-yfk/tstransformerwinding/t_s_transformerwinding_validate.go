package tstransformerwinding

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSTransformerwinding) TSTransformerwindingValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"substation":        {"required"},
		"name":              {"required"},
		"powertransformer":  {"required"},
		"ivoltagelevel":     {"required"},
		"zvoltagelevel":     {"required"},
		"itapchanger":       {"required"},
		"ztapchanger":       {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"ratedmva":          {"required"},
		"iratedkv":          {"required"},
		"zratedkv":          {"required"},
		"r":                 {"required"},
		"x":                 {"required"},
		"g":                 {"required"},
		"b":                 {"required"},
		"r0":                {"required"},
		"x0":                {"required"},
		"pk":                {"required"},
		"uk":                {"required"},
		"neutralr":          {"required"},
		"neutralx":          {"required"},
		"windingtype":       {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"substation":        {"required:厂站为必填项"},
		"name":              {"required:名称为必填项"},
		"powertransformer":  {"required:所属变压器为必填项"},
		"ivoltagelevel":     {"required:起电压等级为必填项"},
		"zvoltagelevel":     {"required:终电压等级为必填项"},
		"itapchanger":       {"required:变压器分接头类型为必填项"},
		"ztapchanger":       {"required:变压器分接头类型为必填项"},
		"connectivitynodei": {"required:起节点为必填项"},
		"connectivitynodej": {"required:终节点为必填项"},
		"ratedmva":          {"required:容量(兆伏安)为必填项"},
		"iratedkv":          {"required:起点铭牌电压(千伏)为必填项"},
		"zratedkv":          {"required:终点铭牌电压(千伏)为必填项"},
		"r":                 {"required:电阻(标幺)为必填项"},
		"x":                 {"required:电抗(标幺)为必填项"},
		"g":                 {"required:电导(标幺)为必填项"},
		"b":                 {"required:电纳(标幺)为必填项"},
		"r0":                {"required:零序电阻(标幺)为必填项"},
		"x0":                {"required:零序电抗(标幺)为必填项"},
		"pk":                {"required:负载损耗(千瓦)为必填项"},
		"uk":                {"required:短路电压(%)为必填项"},
		"neutralr":          {"required:中性点电阻(标幺)为必填项"},
		"neutralx":          {"required:中性点电抗(标幺)为必填项"},
		"windingtype":       {"numeric:变压器绕组类型必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
