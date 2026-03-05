package tscurrenttransformer

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSCurrenttransformer) TSCurrenttransformerValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"connectivitynode": {"required"},
		"ratio":            {"required"},
		"ZEROratio":        {"required"},
		"RATEDsecondaryA":  {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"ratio":            {"required:变比为必填项"},
		"ZEROratio":        {"required:零序变比为必填项"},
		"RATEDsecondaryA":  {"required:二次额定电流(安培)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
