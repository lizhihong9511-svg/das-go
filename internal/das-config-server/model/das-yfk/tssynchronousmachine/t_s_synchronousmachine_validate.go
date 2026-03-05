package tssynchronousmachine

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSSynchronousmachine) TSSynchronousmachineValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"planp":            {"required"},
		"planq":            {"required"},
		"pv":               {"required"},
		"connectivitynode": {"required"},
		"type":             {"numeric"},
		"pmax":             {"required"},
		"pmin":             {"required"},
		"qmax":             {"required"},
		"qmin":             {"required"},
		"mvarate":          {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"planp":            {"required:计划有功(兆瓦)为必填项"},
		"planq":            {"required:计划无功(兆乏)为必填项"},
		"pv":               {"required:pv值(标幺)为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"type":             {"numeric:发电机类型必须为数字"},
		"pmax":             {"required:最大有功(兆瓦)为必填项"},
		"pmin":             {"required:最小有功(兆瓦)为必填项"},
		"qmax":             {"required:最大无功(兆乏)为必填项"},
		"qmin":             {"required:最小无功(兆乏)为必填项"},
		"mvarate":          {"required:视在功率(兆伏安)归算基准为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
