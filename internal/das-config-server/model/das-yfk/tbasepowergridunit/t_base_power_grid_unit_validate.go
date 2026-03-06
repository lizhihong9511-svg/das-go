package tbasepowergridunit

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBasePowerGridUnit) TBasePowerGridUnitValidate() map[string][]string {
	rules := map[string][]string{
		"mrid": {"required"},
		"name": {"required"},
	}

	messages := map[string][]string{
		"mrid": {"required:唯一标识为必填项"},
		"name": {"required:名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
