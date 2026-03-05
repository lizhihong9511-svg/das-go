package tsairswitch

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSAirswitch) TSAirswitchValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":        {"required"},
		"cabinetid":         {"required"},
		"name":              {"required"},
		"connectivitynodei": {"required"},
		"connectivitynodej": {"required"},
		"status":            {"numeric"},
		"type":              {"numeric"},
	}

	messages := map[string][]string{
		"resourceid":        {"required:资源Id为必填项"},
		"cabinetid":         {"required:装置所属二次装置容器为必填项"},
		"name":              {"required:名称为必填项"},
		"connectivitynodei": {"required:二次节点I为必填项"},
		"connectivitynodej": {"required:二次节点J为必填项"},
		"status":            {"numeric:状态(输入)必须为数字"},
		"type":              {"numeric:类型必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
