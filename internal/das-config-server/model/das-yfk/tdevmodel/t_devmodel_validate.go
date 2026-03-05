package tdevmodel

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TDevmodel) TDevmodelValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"numeric"},
	}

	messages := map[string][]string{
		"id": {"numeric:ID必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
