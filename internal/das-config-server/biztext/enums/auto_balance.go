package enumtext

import "git.utapp.cn/das-go/internal/pkg/messages"

// These values mirror the producer's stable state values, without depending on
// the service package. They are labels, never inputs to control decisions.
var AutoBalanceStates = messages.NewEnumLabels(map[string]messages.Key{
	"free":                 "config.alarm.producer.auto_balance.state.free",
	"discharging":          "config.alarm.producer.auto_balance.state.discharging",
	"charging":             "config.alarm.producer.auto_balance.state.charging",
	"fault":                "config.alarm.producer.auto_balance.state.fault",
	"grid_soc_maintenance": "config.alarm.producer.auto_balance.state.grid_soc_maintenance",
})

var AutoBalanceSOCLimits = messages.NewEnumLabels(map[string]messages.Key{
	"low":     "config.alarm.producer.auto_balance.soc_limit.low",
	"high":    "config.alarm.producer.auto_balance.soc_limit.high",
	"mixed":   "config.alarm.producer.auto_balance.soc_limit.mixed",
	"unknown": "config.alarm.producer.auto_balance.soc_limit.unknown",
})
