package tbaseequipmentsvg

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentSvg) TBaseEquipmentSvgValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":       {"required"},
		"parentMrid": {"required"},
		"name":       {"required"},
		"sort":       {"numeric"},
	}

	messages := map[string][]string{
		"mrid":       {"required:节点id为必填项"},
		"parentMrid": {"required:名称为必填项"},
		"name":       {"required:svg的地址为必填项"},
		"sort":       {"numeric:排序必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
