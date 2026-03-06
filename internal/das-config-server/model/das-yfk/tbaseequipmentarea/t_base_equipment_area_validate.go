package tbaseequipmentarea

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentArea) TBaseEquipmentAreaValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:责任区名称为必填项"},
		"description": {"required:描述为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
