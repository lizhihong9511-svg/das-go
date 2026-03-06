package tsprotectionconfig

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSProtectionconfig) TSProtectionconfigValidate() map[string][]string {
	rules := map[string][]string{
		"id":                    {"required"},
		"equipmenttype":         {"required"},
		"equipmentsubstation":   {"required"},
		"equipmentvoltagelevel": {"required"},
		"equipmentname":         {"required"},
		"prottag":               {"numeric"},
		"protitemnum":           {"numeric"},
	}

	messages := map[string][]string{
		"id":                    {"required:继电保护配置设备标识为必填项"},
		"equipmenttype":         {"required:继电保护配置所属一次设备类型为必填项"},
		"equipmentsubstation":   {"required:继电保护配置所属厂(场)站为必填项"},
		"equipmentvoltagelevel": {"required:继电保护配置所属电压等级为必填项"},
		"equipmentname":         {"required:继电保护配置所属一次设备名称为必填项"},
		"prottag":               {"numeric:继电保护套别必须为数字"},
		"protitemnum":           {"numeric:继电保护项数量必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
