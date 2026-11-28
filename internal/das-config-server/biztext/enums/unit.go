package enumtext

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/Interval_unit_enum"
	"git.utapp.cn/das-go/internal/pkg/messages"
)

// IntervalUnits uses the same string values stored by alarm rules. Do not
// replace this instance after startup.
var IntervalUnits = messages.NewEnumLabels(map[string]messages.Key{
	string(Interval_unit_enum.HOUR):    "config.alarm.interval_unit.hour",
	string(Interval_unit_enum.MINUTES): "config.alarm.interval_unit.minutes",
})
