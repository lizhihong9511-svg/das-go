package tscadatwoyk

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaTwoYk) TScadaTwoYkValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"onMrid":      {"required"},
		"offMrid":     {"required"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:点名为必填项"},
		"description": {"required:点描述为必填项"},
		"onMrid":      {"required:合(1)遥控点为必填项"},
		"offMrid":     {"required:分(0)遥控点为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
