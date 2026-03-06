package tstoggle

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSToggle) TSToggleValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":         {"required"},
		"cabinetid":          {"required"},
		"name":               {"required"},
		"connectivitynodei":  {"required"},
		"connectivitynodej1": {"required"},
		"connectivitynodej2": {"required"},
		"connectivitynodej3": {"required"},
		"connectivitynodej4": {"required"},
		"position":           {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":         {"required:资源Id为必填项"},
		"cabinetid":          {"required:装置所属二次装置容器为必填项"},
		"name":               {"required:名称为必填项"},
		"connectivitynodei":  {"required:二次节点I为必填项"},
		"connectivitynodej1": {"required:二次节点J1为必填项"},
		"connectivitynodej2": {"required:二次节点J2为必填项"},
		"connectivitynodej3": {"required:二次节点J3为必填项"},
		"connectivitynodej4": {"required:二次节点J4为必填项"},
		"position":           {"numeric:位置(输入)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
