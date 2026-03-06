package tscadayx

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaYx) TScadaYxValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"stationMrid": {"required"},
		"normalValue": {"numeric"},
	}

	messages := map[string][]string{
		"mrid":        {"required:点唯一标识为必填项"},
		"name":        {"required:点名为必填项"},
		"description": {"required:点描述为必填项"},
		"stationMrid": {"required:所属厂站号为必填项"},
		"normalValue": {"numeric:初始化/正常状态值,默认0必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
