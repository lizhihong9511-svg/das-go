package tbaseequipmenttype

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentType) TBaseEquipmentTypeValidate() map[string][]string {
	rules := map[string][]string{
		"id":             {"numeric"},
		"name":           {"required"},
		"description":    {"required"},
		"equipmentClass": {"numeric"},
	}

	messages := map[string][]string{
		"id":             {"numeric:ID必须为数字"},
		"name":           {"required:Name为必填项"},
		"description":    {"required:Description为必填项"},
		"equipmentClass": {"numeric:EquipmentClass必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
