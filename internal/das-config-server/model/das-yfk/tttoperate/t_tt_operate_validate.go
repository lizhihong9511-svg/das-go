package tttoperate

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TTtOperate) TTtOperateValidate() map[string][]string {
	rules := map[string][]string{
		"taskID":      {"numeric"},
		"taskNo":      {"numeric"},
		"stationMrid": {"required"},
		"mrid":        {"required"},
		"beforeValue": {"numeric"},
		"afterValue":  {"numeric"},
		"outTime":     {"numeric"},
		"checkFlag":   {"numeric"},
		"value":       {"numeric"},
	}

	messages := map[string][]string{
		"taskID":      {"numeric:TaskID必须为数字"},
		"taskNo":      {"numeric:TaskNo必须为数字"},
		"stationMrid": {"required:StationMrid为必填项"},
		"mrid":        {"required:Mrid为必填项"},
		"beforeValue": {"numeric:BeforeValue必须为数字"},
		"afterValue":  {"numeric:AfterValue必须为数字"},
		"outTime":     {"numeric:OutTime必须为数字"},
		"checkFlag":   {"numeric:CheckFlag必须为数字"},
		"value":       {"numeric:Value必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
