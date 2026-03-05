package tsprotectionsetting

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSProtectionsetting) TSProtectionsettingValidate() map[string][]string {
	rules := map[string][]string{
		"protequipmentid": {"required"},
		"itemname":        {"required"},
		"itemaliasname":   {"required"},
		"itemtype":        {"numeric"},
		"itemunit":        {"numeric"},
		"itemstep":        {"required"},
		"itemvaluerange":  {"required"},
		"itemtimerange":   {"required"},
		"primaryvalue":    {"required"},
		"secondaryvalue":  {"required"},
		"actiontime":      {"required"},
		"settingvalue":    {"required"},
		"settingtime":     {"required"},
		"zone":            {"required"},
		"cttype":          {"numeric"},
		"ctratio":         {"required"},
		"pttype":          {"numeric"},
		"ptratio":         {"required"},
		"activateobject":  {"numeric"},
	}

	messages := map[string][]string{
		"protequipmentid": {"required:继电保护装置标识为必填项"},
		"itemname":        {"required:定值项名称为必填项"},
		"itemaliasname":   {"required:定值项别名为必填项"},
		"itemtype":        {"numeric:定值项类型必须为数字"},
		"itemunit":        {"numeric:定值项量纲必须为数字"},
		"itemstep":        {"required:步长为必填项"},
		"itemvaluerange":  {"required:定值范围为必填项"},
		"itemtimerange":   {"required:时间范围为必填项"},
		"primaryvalue":    {"required:定值一次值(定值单值)为必填项"},
		"secondaryvalue":  {"required:定值二次值(定值单值)为必填项"},
		"actiontime":      {"required:保护动作时间(定值单值)为必填项"},
		"settingvalue":    {"required:保护整定值(计算值)为必填项"},
		"settingtime":     {"required:保护整定时间(计算值)为必填项"},
		"zone":            {"required:所属定值区为必填项"},
		"cttype":          {"numeric:CT类别必须为数字"},
		"ctratio":         {"required:定值项CT变比为必填项"},
		"pttype":          {"numeric:PT类别必须为数字"},
		"ptratio":         {"required:定值项PT变比为必填项"},
		"activateobject":  {"numeric:动作对象必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
