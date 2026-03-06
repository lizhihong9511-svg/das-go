package tsenergyconsumer

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSEnergyconsumer) TSEnergyconsumerValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"capacity":         {"required"},
		"planp":            {"required"},
		"planq":            {"required"},
		"MOTORratio":       {"required"},
		"connectivitynode": {"required"},
		"R0":               {"required"},
		"X0":               {"required"},
		"type":             {"numeric"},
		"MOTORtype":        {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"capacity":         {"required:负荷容量(兆瓦)为必填项"},
		"planp":            {"required:计划有功(兆瓦)为必填项"},
		"planq":            {"required:计划无功(兆乏)为必填项"},
		"MOTORratio":       {"required:马达占比(01)为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"R0":               {"required:负荷零序电阻(标幺系统容量基准)为必填项"},
		"X0":               {"required:负荷零序电抗(标幺系统容量基准)为必填项"},
		"type":             {"numeric:负荷类型必须为数字"},
		"MOTORtype":        {"numeric:发电机类型必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
