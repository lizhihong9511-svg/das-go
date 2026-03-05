package tsbasevoltage

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSBasevoltage) TSBasevoltageValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":     {"required"},
		"name":           {"required"},
		"nominalvoltage": {"required"},
		"lowVlimit":      {"required"},
		"HIGVHlimit":     {"required"},
	}

	messages := map[string][]string{
		"resourceid":     {"required:资源Id为必填项"},
		"name":           {"required:名称为必填项"},
		"nominalvoltage": {"required:计算基准值(千伏)为必填项"},
		"lowVlimit":      {"required:电压最小值(千伏)为必填项"},
		"HIGVHlimit":     {"required:电压最大值(千伏)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
