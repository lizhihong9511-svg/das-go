package tscadayk

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaYk) TScadaYkValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":              {"required"},
		"name":              {"required"},
		"description":       {"required"},
		"associateMridType": {"numeric"},
		"stationMrid":       {"required"},
		"model":             {"numeric"},
		"delay":             {"numeric"},
		"fwFlag":            {"numeric"},
	}

	messages := map[string][]string{
		"mrid":              {"required:唯一标识为必填项"},
		"name":              {"required:点名为必填项"},
		"description":       {"required:点描述为必填项"},
		"associateMridType": {"numeric:关联点类型,t_base_mrid_type(id)默认值为1必须为数字"},
		"stationMrid":       {"required:所属厂站号为必填项"},
		"model":             {"numeric:控制方式,1.选择遥控;2.直接遥控;3.双席遥控,默认为1必须为数字"},
		"delay":             {"numeric:操作间隔限值必须为数字"},
		"fwFlag":            {"numeric:防误校验标志,0:不校验;1:校验必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
