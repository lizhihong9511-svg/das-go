// Package biztext owns config-server business text resources. It does not
// translate input data or select a request's presentation language.
package biztext

import (
	"embed"

	businesstext "git.utapp.cn/das-go/internal/das-config-server/biztext/business"
	enumtext "git.utapp.cn/das-go/internal/das-config-server/biztext/enums"
	"git.utapp.cn/das-go/internal/pkg/messages"
)

//go:embed resources
var resources embed.FS

var register = messages.NewBusinessRegistrar("das-config-server", resources, enumtext.Definitions, businesstext.Definitions)

// Register loads and validates the service's complete bundle once. Call it
// during application startup, before HTTP handlers, consumers or jobs run.
func Register() error {
	return register()
}
