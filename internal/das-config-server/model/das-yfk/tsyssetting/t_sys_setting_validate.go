package tsyssetting

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSysSetting) TSysSettingValidate() map[string][]string {
	rules := map[string][]string{
		"code":  {"required"},
		"name":  {"required"},
		"value": {"required"},
	}

	messages := map[string][]string{
		"code":  {"required:唯一标识,应用名_字段名为必填项"},
		"name":  {"required:名称为必填项"},
		"value": {"required:值为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
