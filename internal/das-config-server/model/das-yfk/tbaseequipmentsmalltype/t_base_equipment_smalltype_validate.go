package tbaseequipmentsmalltype

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentSmalltype) TBaseEquipmentSmalltypeValidate() map[string][]string {
	rules := map[string][]string{
		"id":            {"numeric"},
		"name":          {"required"},
		"equipmentType": {"numeric"},
	}

	messages := map[string][]string{
		"id":            {"numeric:ID必须为数字"},
		"name":          {"required:Name为必填项"},
		"equipmentType": {"numeric:EquipmentType必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
