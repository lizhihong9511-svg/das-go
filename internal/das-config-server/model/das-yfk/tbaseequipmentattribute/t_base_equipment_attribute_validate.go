package tbaseequipmentattribute

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseEquipmentAttribute) TBaseEquipmentAttributeValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"type":        {"required"},
		"value":       {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:设备ID为必填项"},
		"name":        {"required:名称,mrid+ name唯一为必填项"},
		"description": {"required:描述为必填项"},
		"type":        {"required:属性类型,类型有:string;int;float;boolean为必填项"},
		"value":       {"required:属性值为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
