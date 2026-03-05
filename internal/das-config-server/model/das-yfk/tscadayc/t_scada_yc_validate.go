package tscadayc

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaYc) TScadaYcValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"stationMrid": {"required"},
		"accuracy":    {"numeric"},
		"savePeriod":  {"numeric"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:点名为必填项"},
		"description": {"required:点描述为必填项"},
		"stationMrid": {"required:所属厂站号为必填项"},
		"accuracy":    {"numeric:小数位数必须为数字"},
		"savePeriod":  {"numeric:存盘间隔,间隔为0,表示不存盘,单位为分钟必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
