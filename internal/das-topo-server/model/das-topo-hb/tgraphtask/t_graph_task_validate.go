package tgraphtask

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TGraphTask) TGraphTaskValidate() map[string][]string {
	rules := map[string][]string{
		"id":       {"required"},
		"taskName": {"required"},
	}

	messages := map[string][]string{
		"id":       {"required:ID为必填项"},
		"taskName": {"required:任务名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
