package tscadadd

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaDd) TScadaDdValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"stationMrid": {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:点名为必填项"},
		"stationMrid": {"required:所属厂站号为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
