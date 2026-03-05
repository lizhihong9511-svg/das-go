package tsstaticvarcompensator

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSStaticvarcompensator) TSStaticvarcompensatorValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"model":            {"required"},
		"connectivitynode": {"required"},
		"controlmode":      {"numeric"},
		"planq":            {"required"},
		"vref":             {"required"},
		"slope":            {"required"},
		"capacityrating":   {"required"},
		"inductiverating":  {"required"},
		"responsetime":     {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"model":            {"required:模型为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"controlmode":      {"numeric:控制模式必须为数字"},
		"planq":            {"required:计划无功(兆乏)为必填项"},
		"vref":             {"required:参考电压(标幺潮流pv值)为必填项"},
		"slope":            {"required:电压/电流斜率(0.5%~10%)为必填项"},
		"capacityrating":   {"required:最大容性容量(兆乏)为必填项"},
		"inductiverating":  {"required:最大感性容量(兆乏)为必填项"},
		"responsetime":     {"required:响应时间(秒,暂态控制参数)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
