package tssplate

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSSplate) TSSplateValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"cabinetid":         {"required"},
		"name":              {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"power":             {"numeric"},
		"status":            {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"cabinetid":         {"required:装置所属二次装置容器为必填项"},
		"name":              {"required:名称为必填项"},
		"connectivitynodei": {"required:二次节点I为必填项"},
		"connectivitynodej": {"required:二次节点J为必填项"},
		"power":             {"numeric:电源必须为数字"},
		"status":            {"numeric:开合状态(输入)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
