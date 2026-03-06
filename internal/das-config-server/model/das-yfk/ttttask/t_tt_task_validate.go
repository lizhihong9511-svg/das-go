package ttttask

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TTtTask) TTtTaskValidate() map[string][]string {
	rules := map[string][]string{
		"id":         {"numeric"},
		"name":       {"required"},
		"exeF":       {"required"},
		"dayF":       {"required"},
		"type":       {"numeric"},
		"enableFlag": {"numeric"},
	}

	messages := map[string][]string{
		"id":         {"numeric:ID必须为数字"},
		"name":       {"required:Name为必填项"},
		"exeF":       {"required:ExeF为必填项"},
		"dayF":       {"required:DayF为必填项"},
		"type":       {"numeric:Type必须为数字"},
		"enableFlag": {"numeric:EnableFlag必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
