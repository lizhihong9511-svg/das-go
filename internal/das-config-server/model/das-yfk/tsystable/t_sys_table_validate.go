package tsystable

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSysTable) TSysTableValidate() map[string][]string {
	rules := map[string][]string{
		"name":      {"required"},
		"aliasName": {"required"},
	}

	messages := map[string][]string{
		"name":      {"required:表英文名为必填项"},
		"aliasName": {"required:表中文名为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
