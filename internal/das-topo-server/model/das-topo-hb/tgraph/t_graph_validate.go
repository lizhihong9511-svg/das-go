package tgraph

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TGraph) TGraphValidate() map[string][]string {
	rules := map[string][]string{
		"graphName": {"required"},
		"flowID":    {"required"},
	}

	messages := map[string][]string{
		"graphName": {"required:图名称为必填项"},
		"flowID":    {"required:流程id为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
