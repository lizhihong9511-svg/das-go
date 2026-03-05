package tsprotectionequipment

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSProtectionequipment) TSProtectionequipmentValidate() map[string][]string {
	rules := map[string][]string{
		"id":                      {"required"},
		"equipmentsubstation":     {"required"},
		"equipmentvoltagelevel":   {"required"},
		"equipmentshortname":      {"required"},
		"equipmenttype":           {"required"},
		"equipmentfullname":       {"required"},
		"protequipmenttype":       {"numeric"},
		"protequipmenttag":        {"numeric"},
		"protequipmentname":       {"required"},
		"protequipmentmanufactor": {"required"},
		"protequipmentmodel":      {"required"},
		"protequipmentversion":    {"required"},
		"protequipmentcode":       {"required"},
		"protequipmentlocation":   {"required"},
		"protequipmentchanel":     {"numeric"},
		"sheetname":               {"required"},
		"sheetnumber":             {"required"},
		"sheetfilepath":           {"required"},
		"sheetcompiletime":        {"required"},
		"sheetcalculator":         {"required"},
	}

	messages := map[string][]string{
		"id":                      {"required:继电保护配置设备标识为必填项"},
		"equipmentsubstation":     {"required:继电保护配置所属厂(场)站为必填项"},
		"equipmentvoltagelevel":   {"required:继电保护配置所属电压等级为必填项"},
		"equipmentshortname":      {"required:继电保护装置所属一次设备短名称为必填项"},
		"equipmenttype":           {"required:继电保护装置所属一次设备类型为必填项"},
		"equipmentfullname":       {"required:继电保护装置所属一次设备全名称为必填项"},
		"protequipmenttype":       {"numeric:继电保护装置产品类型必须为数字"},
		"protequipmenttag":        {"numeric:继电保护装置套别必须为数字"},
		"protequipmentname":       {"required:继电保护装置名称为必填项"},
		"protequipmentmanufactor": {"required:继电保护装置厂家为必填项"},
		"protequipmentmodel":      {"required:继电保护装置产品型号为必填项"},
		"protequipmentversion":    {"required:继电保护装置设备版本号为必填项"},
		"protequipmentcode":       {"required:继电保护装置校验码为必填项"},
		"protequipmentlocation":   {"required:继电保护装置,保护安装位置为必填项"},
		"protequipmentchanel":     {"numeric:继电保护装置通道必须为数字"},
		"sheetname":               {"required:定值单名称为必填项"},
		"sheetnumber":             {"required:定值单编号为必填项"},
		"sheetfilepath":           {"required:定值单文件为必填项"},
		"sheetcompiletime":        {"required:编制时间为必填项"},
		"sheetcalculator":         {"required:计算人为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
