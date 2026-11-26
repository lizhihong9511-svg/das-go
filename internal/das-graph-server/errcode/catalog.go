// Package errcode owns the fixed, embedded das-graph-server messages.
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
			Owner: "das-graph-server", Definitions: definitions, Languages: map[string][]byte{"zh-CN": zh, "en": en},
		})
	})
}

// New records the old response policy at the migrated call site.
// It never derives a code from Chinese text or a code's suggested HTTP status.
func New(value int, policy bizerr.ResponsePolicy, params ...bizerr.Params) error {
	return bizerr.WithResponsePolicy(bizerr.New(value, params...), policy)
}
