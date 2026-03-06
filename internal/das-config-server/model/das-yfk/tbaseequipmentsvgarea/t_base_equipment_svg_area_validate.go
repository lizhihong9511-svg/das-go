package tbaseequipmentsvgarea

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentSvgArea) TBaseEquipmentSvgAreaValidate() map[string][]string {
	rules := map[string][]string{
		"areaMrid": {"required"},
		"nodeMrid": {"required"},
		"id":       {"numeric"},
	}

	messages := map[string][]string{
		"areaMrid": {"required:责任区id为必填项"},
		"nodeMrid": {"required:树节点id为必填项"},
		"id":       {"numeric:递增id必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
