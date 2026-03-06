package tttvedio

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TTtVedio) TTtVedioValidate() map[string][]string {
	rules := map[string][]string{
		"taskID": {"numeric"},
		"taskNo": {"numeric"},
	}

	messages := map[string][]string{
		"taskID": {"numeric:TaskID必须为数字"},
		"taskNo": {"numeric:TaskNo必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
