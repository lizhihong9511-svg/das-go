package tbaseequipmentareauser

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentAreaUser) TBaseEquipmentAreaUserValidate() map[string][]string {
	rules := map[string][]string{
		"areaMrid": {"required"},
		"userID":   {"required"},
	}

	messages := map[string][]string{
		"areaMrid": {"required:责任区id为必填项"},
		"userID":   {"required:用户id为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
