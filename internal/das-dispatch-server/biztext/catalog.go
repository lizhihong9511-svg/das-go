// Package biztext registers this service's local enum labels and business templates.
package biztext

import (
	"embed"

	businesstext "git.utapp.cn/das-go/internal/das-dispatch-server/biztext/business"
	enumtext "git.utapp.cn/das-go/internal/das-dispatch-server/biztext/enums"
	"git.utapp.cn/das-go/internal/pkg/messages"
)

//go:embed resources
var resources embed.FS

var register = messages.NewBusinessRegistrar("das-dispatch-server", resources, enumtext.Definitions, businesstext.Definitions)

// Register validates the embedded catalog before message configuration and consumers start.
func Register() error {
	return register()
}
