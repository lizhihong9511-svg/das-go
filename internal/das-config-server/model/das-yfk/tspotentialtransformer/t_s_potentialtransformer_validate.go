package tspotentialtransformer

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSPotentialtransformer) TSPotentialtransformerValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"connectivitynode": {"required"},
		"model":            {"required"},
		"ratio":            {"required"},
		"ratedsecondaryv":  {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"model":            {"required:型号为必填项"},
		"ratio":            {"required:变比为必填项"},
		"ratedsecondaryv":  {"required:二次额定电压(千伏)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
