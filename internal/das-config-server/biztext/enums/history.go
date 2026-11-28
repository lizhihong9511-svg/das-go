package enumtext

import "git.utapp.cn/das-go/internal/pkg/messages"

// SOESource identifies the local source of a unified-history row. These values
// select display labels only; they are not database or external protocol codes.
type SOESource string

const (
	SOEAlarm     SOESource = "alarm"
	SOEOperation SOESource = "operation"
	SOEFault     SOESource = "fault"
)

var SOESources = messages.NewEnumLabels(map[SOESource]messages.Key{
	SOEAlarm:     "config.alarm.soe.source.alarm",
	SOEOperation: "config.alarm.soe.source.operation",
	SOEFault:     "config.alarm.soe.source.fault",
})
