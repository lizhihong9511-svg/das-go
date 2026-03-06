package tsvoltagelevel

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSVoltagelevel) TSVoltagelevelValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"name":             {"required"},
		"nominalvoltage":   {"required"},
		"highvoltagelimit": {"required"},
		"lowvoltagelimit":  {"required"},
		"dcvoltagelevel":   {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"name":             {"required:名称为必填项"},
		"nominalvoltage":   {"required:平均电压(千伏)为必填项"},
		"highvoltagelimit": {"required:高压限值(千伏)为必填项"},
		"lowvoltagelimit":  {"required:低压限值(千伏)为必填项"},
		"dcvoltagelevel":   {"numeric:直流电压等级标志必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
