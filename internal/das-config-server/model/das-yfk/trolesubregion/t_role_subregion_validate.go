package trolesubregion

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TRoleSubregion) TRoleSubregionValidate() map[string][]string {
	rules := map[string][]string{
		"id":            {"required"},
		"roleID":        {"required"},
		"subregionMrid": {"required"},
	}

	messages := map[string][]string{
		"id":            {"required:ID为必填项"},
		"roleID":        {"required:RoleID为必填项"},
		"subregionMrid": {"required:SubregionMrid为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
