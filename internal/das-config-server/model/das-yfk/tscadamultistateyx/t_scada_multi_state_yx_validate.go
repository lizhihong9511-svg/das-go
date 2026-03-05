package tscadamultistateyx

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaMultiStateYx) TScadaMultiStateYxValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"stationMrid": {"required"},
		"sourceType":  {"numeric"},
	}

	messages := map[string][]string{
		"mrid":        {"required:点唯一标识为必填项"},
		"name":        {"required:点名为必填项"},
		"description": {"required:点描述为必填项"},
		"stationMrid": {"required:所属厂站号为必填项"},
		"sourceType":  {"numeric:来源类型,1:遥测,2:逻辑计算模拟量必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
