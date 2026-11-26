// Package messageconfig adapts service configuration to the local immutable
// message catalogs. Loading these resources never enables response translation.
package messageconfig

import (
	"fmt"

	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"github.com/spf13/viper"
)

// Initialize must follow the service's embedded resource registration and
// precede its databases, HTTP server, consumers, and scheduled tasks.
func Initialize(config *viper.Viper) (messages.ResourceReport, error) {
	if config == nil {
		return messages.ResourceReport{}, fmt.Errorf("message resource configuration is nil")
	}
	if err := businesslang.Init(config.GetString("i18n.default-source-lang")); err != nil {
		return messages.ResourceReport{}, err
	}
	return messages.ConfigureResources(messages.ResourceOptions{
		Directory:            config.GetString("i18n.resource-dir"),
		ConfigFile:           config.ConfigFileUsed(),
		DefaultErrorLanguage: config.GetString("i18n.errors.default-language"),
		BusinessLanguage:     businesslang.Current(),
	})
}
