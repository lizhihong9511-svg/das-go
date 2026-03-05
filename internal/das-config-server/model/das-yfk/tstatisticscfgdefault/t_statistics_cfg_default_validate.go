package tstatisticscfgdefault

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TStatisticsCfgDefault) TStatisticsCfgDefaultValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"type":        {"required"},
		"period":      {"numeric"},
		"description": {"required"},
		"enable":      {"required"},
		"name":        {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一id为必填项"},
		"type":        {"required:统计类型1:厂站个数,2设备个数 3:实时告警点个数,4:逻辑计算数字量点个数,5:遥信个数,6:历史告警个数,默认2为必填项"},
		"period":      {"numeric:计算周期,单位为秒必须为数字"},
		"description": {"required:描述为必填项"},
		"enable":      {"required:是否启用为必填项"},
		"name":        {"required:名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
