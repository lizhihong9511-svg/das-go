package i18n

import (
	"fmt"
	"math"

	"github.com/spf13/viper"
)

// JSONTranslationLimits controls the request body and traversal of the whole-JSON endpoint.
type JSONTranslationLimits struct {
	MaxRequestBytes int
	MaxNodes        int
}

func (limits JSONTranslationLimits) normalized() (JSONTranslationLimits, error) {
	if limits.MaxRequestBytes < 0 || limits.MaxNodes < 0 {
		return limits, fmt.Errorf("JSON translation limits must be positive when specified")
	}
	if limits.MaxRequestBytes == 0 {
		limits.MaxRequestBytes = JSONTranslationMaxBody
	}
	if limits.MaxNodes == 0 {
		limits.MaxNodes = jsonTranslationMaxNodes
	}
	return limits, nil
}

func readJSONTranslationLimits(config *viper.Viper) (JSONTranslationLimits, error) {
	readLimit := func(key string, fallback int) (int, error) {
		if !config.IsSet(key) {
			return fallback, nil
		}
		value, err := modelConfigInteger(config.Get(key), key)
		if err != nil || value < 1 || value > math.MaxInt {
			return 0, fmt.Errorf("%s must be a positive integer", key)
		}
		return int(value), nil
	}
	size, err := readLimit("i18n.json-translation.max-request-bytes", JSONTranslationMaxBody)
	if err != nil {
		return JSONTranslationLimits{}, err
	}
	nodes, err := readLimit("i18n.json-translation.max-nodes", jsonTranslationMaxNodes)
	return JSONTranslationLimits{MaxRequestBytes: size, MaxNodes: nodes}, err
}
