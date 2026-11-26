// Package businesslang selects the language of newly generated business text.
// It is independent of request preferences and the response translation engine.
package businesslang

import (
	"fmt"
	"strings"
	"sync/atomic"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"golang.org/x/text/language"
)

var configured atomic.Pointer[string]

// Init selects the deployment language before HTTP handlers, consumers and jobs
// start. Resource availability must be validated after catalog registration.
// An empty value preserves Chinese business behavior without modifying
// the configuration value or its translation-side meaning. Repeating the same
// selection is safe; changing languages requires restarting the process.
func Init(raw string) error {
	lang := raw
	if lang == "" {
		lang = locale.Chinese
	}
	tag, err := language.Parse(lang)
	base, _, _ := tag.Raw()
	if err != nil || strings.TrimSpace(lang) != lang || base.String() == "und" {
		return fmt.Errorf("business language: invalid i18n.default-source-lang %q", raw)
	}
	lang = tag.String()
	if configured.CompareAndSwap(nil, &lang) {
		return nil
	}
	if *configured.Load() != lang {
		return fmt.Errorf("business language is already initialized; changing it requires a restart")
	}
	return nil
}

// Current returns the process-wide business language, never the request locale.
// Applications must call Init during startup. Before initialization, legacy
// callers retain Chinese behavior; reads do not lock in that default.
func Current() string {
	if lang := configured.Load(); lang != nil {
		return *lang
	}
	return locale.Chinese
}
