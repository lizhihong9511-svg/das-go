package tbasesubregion

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseSubregion) TBaseSubregionValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"regionMrid":  {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:名称为必填项"},
		"description": {"required:描述为必填项"},
		"regionMrid":  {"required:所属的地理区域为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
