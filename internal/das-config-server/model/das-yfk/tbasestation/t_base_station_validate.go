package tbasestation

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseStation) TBaseStationValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":          {"required"},
		"name":          {"required"},
		"description":   {"required"},
		"stationType":   {"numeric"},
		"subregionMrid": {"required"},
	}

	messages := map[string][]string{
		"mrid":          {"required:唯一标识为必填项"},
		"name":          {"required:名称为必填项"},
		"description":   {"required:描述为必填项"},
		"stationType":   {"numeric:变电站类型;t_base_station_type的id:1:火电厂;2:水电厂;3:变电站(默认);4:核电厂;5:风电厂;6:光伏厂;7:抽蓄电厂;8:虚拟站;9:线端连接站必须为数字"},
		"subregionMrid": {"required:所属的子地理区域,t_base_subregion (mrid)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
