package tcalculation

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TCalculation) TCalculationValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"expr":        {"required"},
		"evalType":    {"numeric"},
		"type":        {"numeric"},
		"period":      {"numeric"},
		"enableFlag":  {"numeric"},
		"mridType":    {"numeric"},
		"savePeriod":  {"numeric"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一id为必填项"},
		"name":        {"required:点名为必填项"},
		"description": {"required:点描述为必填项"},
		"expr":        {"required:表达式为必填项"},
		"evalType":    {"numeric:计算类型,0:表达式;1:凝露点计算;2:双遥信;3:自定义函数;4:电量计算必须为数字"},
		"type":        {"numeric:触发方式,0:周期;1:变化必须为数字"},
		"period":      {"numeric:计算周期必须为数字"},
		"enableFlag":  {"numeric:启动标志0:不启动 1:启动必须为数字"},
		"mridType":    {"numeric:结果类型1:数字量 2:模拟量必须为数字"},
		"savePeriod":  {"numeric:存盘间隔:单位为分钟;为0表示不存盘必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
