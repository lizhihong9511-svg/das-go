package tcalculationyxalarm

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TCalculationYxAlarm) TCalculationYxAlarmValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":          {"required"},
		"alarmDelay":    {"numeric"},
		"forbitTime":    {"numeric"},
		"d1to0AlarmCfg": {"required"},
		"d0to1AlarmCfg": {"required"},
		"joinFlag":      {"numeric"},
	}

	messages := map[string][]string{
		"mrid":          {"required:唯一标识为必填项"},
		"alarmDelay":    {"numeric:报警延时必须为数字"},
		"forbitTime":    {"numeric:抑制告警时长,超时自动解除抑制默认值0必须为数字"},
		"d1to0AlarmCfg": {"required:1->0变位报警配置,json格式为必填项"},
		"d0to1AlarmCfg": {"required:0->1变位报警配置,json格式为必填项"},
		"joinFlag":      {"numeric:联动触发标志,0不启动,1为启用, 缺省为0必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
