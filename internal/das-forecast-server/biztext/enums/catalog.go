package enumtext

import "git.utapp.cn/das-go/internal/pkg/messages"

// Definitions collects the EnumLabels.Definitions() of each registered enum.
func Definitions() ([]messages.BusinessDefinition, error) {
	return messages.CollectEnumDefinitions()
}
