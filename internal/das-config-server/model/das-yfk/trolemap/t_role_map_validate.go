package trolemap

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TRoleMap) TRoleMapValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"required"},
	}

	messages := map[string][]string{
		"id": {"required:自增主键为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
