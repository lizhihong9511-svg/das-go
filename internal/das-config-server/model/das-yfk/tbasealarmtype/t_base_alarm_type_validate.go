package tbasealarmtype

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseAlarmType) TBaseAlarmTypeValidate() map[string][]string {
	rules := map[string][]string{
		"id":        {"numeric"},
		"mridType":  {"numeric"},
		"alarmType": {"numeric"},
		"name":      {"required"},
	}

	messages := map[string][]string{
		"id":        {"numeric:编号必须为数字"},
		"mridType":  {"numeric:关联点类型必须为数字"},
		"alarmType": {"numeric:告警类型必须为数字"},
		"name":      {"required:名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
