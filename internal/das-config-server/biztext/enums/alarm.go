package enumtext

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/enums/error_type_enum"
	"git.utapp.cn/das-go/internal/pkg/messages"
)

// AlarmTypes maps stable alarm codes to local business labels. Do not replace
// this instance after startup; the original enum identities remain unchanged.
var AlarmTypes = messages.NewEnumLabels(map[string]messages.Key{
	alarm_type_enum.FREQUENT_ALARM.Code:                    "config.alarm.type.frequent_alarm",
	alarm_type_enum.GROUNDING_FAULT.Code:                   "config.alarm.type.grounding_fault",
	alarm_type_enum.LINE_DISTRIBUTION_HEAVY_LOAD.Code:      "config.alarm.type.line_distribution_heavy_load",
	alarm_type_enum.YX_JITTER.Code:                         "config.alarm.type.yx_jitter",
	alarm_type_enum.ABNORMAL_PROTECTION_ACTION_SIGNAL.Code: "config.alarm.type.abnormal_protection_action_signal",
})

// ZoneErrorTypes uses the labels persisted by radio-area errors. Legacy enum
// names and labels remain unchanged; only the returned display text is localized.
var ZoneErrorTypes = messages.NewEnumLabels(map[string]messages.Key{
	error_type_enum.POWEROFF_ALM.Label: "config.alarm.zone_error.type.power_off",
	error_type_enum.IMBNGA_ALM.Label:   "config.alarm.zone_error.type.imbalance",
	error_type_enum.PTUV_ALM.Label:     "config.alarm.zone_error.type.low_voltage",
	error_type_enum.PTOV_ALM.Label:     "config.alarm.zone_error.type.over_voltage",
})
