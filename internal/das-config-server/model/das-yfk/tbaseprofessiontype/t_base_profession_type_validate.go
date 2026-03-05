package tbaseprofessiontype

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseProfessionType) TBaseProfessionTypeValidate() map[string][]string {
	rules := map[string][]string{
		"id":   {"numeric"},
		"name": {"required"},
	}

	messages := map[string][]string{
		"id":   {"numeric:编号必须为数字"},
		"name": {"required:名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
