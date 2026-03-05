package teconomicstrategyinfo

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TEconomicStrategyInfo) TEconomicStrategyInfoValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"required"},
	}

	messages := map[string][]string{
		"id": {"required:唯一标识为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
