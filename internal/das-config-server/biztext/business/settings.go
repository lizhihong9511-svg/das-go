package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	SettingOtherGroup messages.Key = "config.setting.group.other"
)

var settingsDefinitions = []messages.BusinessDefinition{
	{Key: SettingOtherGroup},
}
