package thistoryfeederqualified

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *THistoryFeederQualified) THistoryFeederQualifiedValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"numeric"},
	}

	messages := map[string][]string{
		"id": {"numeric:自增主键必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
