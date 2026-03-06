package tbasealarmcategory

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseAlarmCategory) TBaseAlarmCategoryValidate() map[string][]string {
	rules := map[string][]string{
		"id":         {"numeric"},
		"cUseFlag":   {"numeric"},
		"webUseFlag": {"numeric"},
	}

	messages := map[string][]string{
		"id":         {"numeric:唯一标识,告警类别id必须为数字"},
		"cUseFlag":   {"numeric:C端使用标志(0-不使用,1-使用)必须为数字"},
		"webUseFlag": {"numeric:WEB端使用标志(0-不使用,1-使用)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
