package tbaseequipment

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipment) TBaseEquipmentValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":                {"required"},
		"name":                {"required"},
		"description":         {"required"},
		"aggregate":           {"numeric"},
		"normallyServiceFlag": {"numeric"},
		"stationMrid":         {"required"},
	}

	messages := map[string][]string{
		"mrid":                {"required:唯一标识为必填项"},
		"name":                {"required:名称,station_mrid+ name唯一为必填项"},
		"description":         {"required:描述为必填项"},
		"aggregate":           {"numeric:是否为聚合体,布尔值, 设备的单个实例表示作为一个聚合体而建模在一起的多个设备. 如并列运行的电力变压器或同步电动机建模为一个聚合的变压器或同步电动机. 如果设备是由电网生产计划产生的一组互相依赖的设备的一部分, 那么不用该属性表示默认0必须为数字"},
		"normallyServiceFlag": {"numeric:是否正常运行,布尔值, 如为 1(True), 表示设备正常运行,默认1必须为数字"},
		"stationMrid":         {"required:所属变电站,t_base_station (mrid),默认mrid为0的系统站为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
