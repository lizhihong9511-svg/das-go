package ttopograph

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TTopoGraph) TTopoGraphValidate() map[string][]string {
	rules := map[string][]string{
		"id":        {"required"},
		"graphName": {"required"},
	}

	messages := map[string][]string{
		"id":        {"required:图形id为必填项"},
		"graphName": {"required:图形名字，唯一值为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
