package tscabinet

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSCabinet) TSCabinetValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":    {"required"},
		"id":            {"required"},
		"equipmenttype": {"required"},
		"substation":    {"required"},
		"voltagelevel":  {"required"},
		"equipmentname": {"required"},
		"name":          {"required"},
		"bay":           {"required"},
		"SET":           {"numeric"},
		"type":          {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":    {"required:资源Id为必填项"},
		"id":            {"required:id为必填项"},
		"equipmenttype": {"required:二次设备所属一次设备类型为必填项"},
		"substation":    {"required:二次设备所属厂(场)站为必填项"},
		"voltagelevel":  {"required:二次设备所属电压等级为必填项"},
		"equipmentname": {"required:二次设备所属一次设备名称为必填项"},
		"name":          {"required:二次设备柜名称为必填项"},
		"bay":           {"required:二次设备柜名称为必填项"},
		"SET":           {"numeric:套别必须为数字"},
		"type":          {"numeric:二次装置类型必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
