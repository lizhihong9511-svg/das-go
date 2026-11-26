// Package errcode owns the fixed, embedded configuration-service messages.
package errcode

import (
	"embed"
	"sync"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/messages"
)

//go:embed resources/*.json
var resources embed.FS

var loadOnce sync.Once

// Initialize before importing services can start consumers or background work.
func init() { MustLoad() }

// MustLoad validates and installs only this batch's selected business codes.
// All module definitions are installed together; no request-time mutation occurs.
func MustLoad() {
	loadOnce.Do(func() {
		zh, err := resources.ReadFile("resources/zh-CN.json")
		if err != nil {
			panic(err)
		}
		en, err := resources.ReadFile("resources/en.json")
		if err != nil {
			panic(err)
		}
		messages.MustRegisterServices(messages.ServiceResources{
			Owner: "das-config-server", Definitions: definitions, Languages: map[string][]byte{"zh-CN": zh, "en": en},
		})
	})
}

// New explicitly records the old response policy at the migrated call site.
// It never derives a code from Chinese text or a code's suggested HTTP status.
func New(value int, policy bizerr.ResponsePolicy, params ...bizerr.Params) error {
	return bizerr.WithResponsePolicy(bizerr.New(value, params...), policy)
}

// Wrap preserves a technical cause for logging and errors.Is/As.
func Wrap(cause error, value int, policy bizerr.ResponsePolicy, params ...bizerr.Params) error {
	return bizerr.WithResponsePolicy(bizerr.Wrap(cause, value, params...), policy)
}

// Migrate retains the original Error text for shared service/background callers.
func Migrate(original error, value int, policy bizerr.ResponsePolicy, params ...bizerr.Params) error {
	return bizerr.MigrateLocal(original, value, policy, params...)
}

func MigrateCause(original, cause error, value int, policy bizerr.ResponsePolicy, params ...bizerr.Params) error {
	return bizerr.MigrateWithCause(original, cause, value, policy, params...)
}
