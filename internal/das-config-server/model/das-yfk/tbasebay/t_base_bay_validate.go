package tbasebay

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseBay) TBaseBayValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":              {"required"},
		"name":              {"required"},
		"description":       {"required"},
		"bayEnergyMeasFlag": {"numeric"},
		"bayPowerMeasFlag":  {"numeric"},
		"stationMrid":       {"required"},
	}

	messages := map[string][]string{
		"mrid":              {"required:唯一标识为必填项"},
		"name":              {"required:名称为必填项"},
		"description":       {"required:描述为必填项"},
		"bayEnergyMeasFlag": {"numeric:有无电量量测,默认0必须为数字"},
		"bayPowerMeasFlag":  {"numeric:有无功率量测,默认0必须为数字"},
		"stationMrid":       {"required:所属变电站,t_base_station (mrid),默认mrid为0的系统站为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
