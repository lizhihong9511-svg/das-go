package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	ZoneErrorOccurrences     messages.Key = "config.alarm.zone_error.occurrences"
	ZoneErrorDurationMinutes messages.Key = "config.alarm.zone_error.duration_minutes"
	AlarmCategoryAllLabel    messages.Key = "config.alarm.category.all"
)

var alarmDefinitions = []messages.BusinessDefinition{
	{Key: ZoneErrorOccurrences},
	{Key: ZoneErrorDurationMinutes},
	{Key: AlarmCategoryAllLabel},
}
