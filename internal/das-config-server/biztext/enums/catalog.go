// Package enumtext maps business enum values to local display labels.
package enumtext

import "git.utapp.cn/das-go/internal/pkg/messages"

// Definitions collects the enum labels validated during service startup.
func Definitions() ([]messages.BusinessDefinition, error) {
	return messages.CollectEnumDefinitions(
		AlarmTypes.Definitions(),
		IntervalUnits.Definitions(),
		ZoneErrorTypes.Definitions(),
		SOESources.Definitions(),
		SOEOperationTypes.Definitions(),
		AutoBalanceStates.Definitions(),
		AutoBalanceSOCLimits.Definitions(),
	)
}
