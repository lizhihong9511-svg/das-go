package tbasepowerareatype

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBasePowerAreaType) TBasePowerAreaTypeValidate() map[string][]string {
	rules := map[string][]string{
		"id":          {"numeric"},
		"name":        {"required"},
		"description": {"required"},
	}

	messages := map[string][]string{
		"id":          {"numeric:唯一标识必须为数字"},
		"name":        {"required:名称为必填项"},
		"description": {"required:描述为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
