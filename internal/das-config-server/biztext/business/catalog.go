// Package businesstext declares keys for local business templates and prompts.
package businesstext

import (
	"slices"

	"git.utapp.cn/das-go/internal/pkg/messages"
)

// Definitions collects business keys validated during service startup.
func Definitions() []messages.BusinessDefinition {
	return slices.Concat(
		alarmDefinitions,
		historyDefinitions,
		autobalanceDefinitions,
		blackstartDefinitions,
		settingsDefinitions,
	)
}
