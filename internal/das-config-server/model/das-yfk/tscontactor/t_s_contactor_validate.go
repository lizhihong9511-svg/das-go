package tscontactor

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSContactor) TSContactorValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"cabinetid":         {"required"},
		"PARENTtype":        {"numeric"},
		"PARENTname":        {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"category":          {"numeric"},
		"status":            {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"cabinetid":         {"required:装置所属二次装置容器为必填项"},
		"PARENTtype":        {"numeric:所属设备类型二次装置,软压板,继电器必须为数字"},
		"PARENTname":        {"required:所属设备名称为必填项"},
		"connectivitynodei": {"required:二次节点I为必填项"},
		"connectivitynodej": {"required:二次节点J为必填项"},
		"category":          {"numeric:类型必须为数字"},
		"status":            {"numeric:信号状态(输入)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
