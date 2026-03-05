package tjoinctrlswitch

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TJoinctrlSwitch) TJoinctrlSwitchValidate() map[string][]string {
	rules := map[string][]string{
		"triggerID":   {"numeric"},
		"triggerNo":   {"numeric"},
		"name":        {"required"},
		"stationMrid": {"required"},
		"mridType":    {"numeric"},
		"mrid":        {"required"},
		"afterValue":  {"numeric"},
		"ctrlMode":    {"required"},
		"ctrlDelay":   {"numeric"},
	}

	messages := map[string][]string{
		"triggerID":   {"numeric:联动触发ID必须为数字"},
		"triggerNo":   {"numeric:联动步骤号,不能重复必须为数字"},
		"name":        {"required:联动名称,根据联动触发点名+触发ID自动生成,不能重复为必填项"},
		"stationMrid": {"required:厂站ID为必填项"},
		"mridType":    {"numeric:点类型必须为数字"},
		"mrid":        {"required:点唯一标识为必填项"},
		"afterValue":  {"numeric:遥控后状态值必须为数字"},
		"ctrlMode":    {"required:控制模式,0:自动(缺省);1:手动为必填项"},
		"ctrlDelay":   {"numeric:遥控延迟时间(秒)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
