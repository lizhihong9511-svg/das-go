package tpersontask

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TPersonTask) TPersonTaskValidate() map[string][]string {
	rules := map[string][]string{
		"id":          {"required"},
		"distributor": {"required"},
		"name":        {"required"},
		"regionList":  {"required"},
		"personLIST":  {"required"},
		"leaderID":    {"required"},
		"leaderName":  {"required"},
		"content":     {"required"},
		"state":       {"required"},
		"startTime":   {"required"},
		"endTime":     {"required"},
	}

	messages := map[string][]string{
		"id":          {"required:任务ID为必填项"},
		"distributor": {"required:任务派发人为必填项"},
		"name":        {"required:任务名为必填项"},
		"regionList":  {"required:区域列表为必填项"},
		"personLIST":  {"required:人员名称列表为必填项"},
		"leaderID":    {"required:负责人ID为必填项"},
		"leaderName":  {"required:负责人名字为必填项"},
		"content":     {"required:任务内容描述为必填项"},
		"state":       {"required:任务状态为必填项"},
		"startTime":   {"required:任务开启时间为必填项"},
		"endTime":     {"required:结束为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
