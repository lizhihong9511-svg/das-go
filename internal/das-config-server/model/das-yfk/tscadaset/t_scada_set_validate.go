package tscadaset

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaSet) TScadaSetValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":              {"required"},
		"name":              {"required"},
		"description":       {"required"},
		"associateMridType": {"numeric"},
		"stationMrid":       {"required"},
		"type":              {"numeric"},
		"modulus":           {"numeric"},
		"offset":            {"numeric"},
		"accuracy":          {"numeric"},
		"controlFlag":       {"required"},
		"manualFlag":        {"required"},
		"savePeriod":        {"numeric"},
	}

	messages := map[string][]string{
		"mrid":              {"required:唯一标识为必填项"},
		"name":              {"required:点名为必填项"},
		"description":       {"required:点描述为必填项"},
		"associateMridType": {"numeric:关联点类型,t_base_mrid_type(id)默认值为2必须为数字"},
		"stationMrid":       {"required:所属厂站号为必填项"},
		"type":              {"numeric:设置点类型,t_scada_set_type(id)必须为数字"},
		"modulus":           {"numeric:工程值转换系数必须为数字"},
		"offset":            {"numeric:工程值偏移量必须为数字"},
		"accuracy":          {"numeric:小数位数必须为数字"},
		"controlFlag":       {"required:是否控制点标志为必填项"},
		"manualFlag":        {"required:人工置数标志为必填项"},
		"savePeriod":        {"numeric:间隔为0,表示不存盘必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
