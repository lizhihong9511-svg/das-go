package tiotequipmentfixedvalueconfig

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TIotEquipmentFixedvalueConfig) TIotEquipmentFixedvalueConfigValidate() map[string][]string {
	rules := map[string][]string{
		"mrid": {"required"},
	}

	messages := map[string][]string{
		"mrid": {"required:Mrid为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
