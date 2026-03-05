package tcalculationycalarm

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TCalculationYcAlarm) TCalculationYcAlarmValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":       {"required"},
		"alarmDelay": {"numeric"},
		"joinFlag":   {"numeric"},
		"forbitTime": {"numeric"},
	}

	messages := map[string][]string{
		"mrid":       {"required:唯一标识为必填项"},
		"alarmDelay": {"numeric:报警延时,缺省为0必须为数字"},
		"joinFlag":   {"numeric:联动触发标志,是否触发联动,1触发,0不触发.缺省为0必须为数字"},
		"forbitTime": {"numeric:抑制告警时长必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
