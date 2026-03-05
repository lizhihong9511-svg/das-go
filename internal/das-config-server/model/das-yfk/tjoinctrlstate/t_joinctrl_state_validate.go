package tjoinctrlstate

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TJoinctrlState) TJoinctrlStateValidate() map[string][]string {
	rules := map[string][]string{
		"triggerID":   {"numeric"},
		"triggerNo":   {"numeric"},
		"name":        {"required"},
		"mridType":    {"numeric"},
		"stationMrid": {"required"},
		"mrid":        {"required"},
		"value":       {"numeric"},
	}

	messages := map[string][]string{
		"triggerID":   {"numeric:TriggerID必须为数字"},
		"triggerNo":   {"numeric:TriggerNo必须为数字"},
		"name":        {"required:Name为必填项"},
		"mridType":    {"numeric:MridType必须为数字"},
		"stationMrid": {"required:StationMrid为必填项"},
		"mrid":        {"required:Mrid为必填项"},
		"value":       {"numeric:Value必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
