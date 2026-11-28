package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	SOEOperationSummary messages.Key = "config.alarm.soe.operation_summary"
)

var historyDefinitions = []messages.BusinessDefinition{
	{Key: SOEOperationSummary},
}
