package tareagraph

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TAreaGraph) TAreaGraphValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"required"},
	}

	messages := map[string][]string{
		"id": {"required:标识为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
