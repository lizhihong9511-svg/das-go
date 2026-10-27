package i18n

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

func readModelBatchSize(config *viper.Viper) (int, error) {
	const key = "i18n.model.batch-size"
	if !config.IsSet(key) {
		return modelBatchSize, nil
	}
	value, err := modelConfigInteger(config.Get(key), key)
	// An explicit zero is invalid; only omitted configuration or Go zero-value
	// options receive the compatibility default.
	if err != nil || value < 1 || value > modelMaxBatchSize {
		return 0, fmt.Errorf("%s must be an integer between 1 and %d", key, modelMaxBatchSize)
	}
	return int(value), nil
}

// Model transport options are read once. Only enabled/paused retain the existing
// live file refresh; a request never swaps its endpoint, template or generation policy.
func readModelClientOptions(config *viper.Viper) (ModelClientOptions, error) {
	options := DefaultModelClientOptions()
	for _, field := range []struct {
		key      string
		value    *string
		required bool
	}{
		{"protocol", &options.Protocol, true},
		{"url", &options.URL, false},
		{"name", &options.Name, true},
		{"api-key-env", &options.APIKeyEnv, false},
		{"text-prompt-file", &options.TextPromptFile, false},
		{"html-prompt-file", &options.HTMLPromptFile, false},
	} {
		key := "i18n.model." + field.key
		if !config.IsSet(key) {
			continue
		}
		value, ok := config.Get(key).(string)
		if !ok || (field.required && strings.TrimSpace(value) == "") {
			return options, fmt.Errorf("%s must be a nonempty string", key)
		}
		*field.value = strings.TrimSpace(value)
	}
	const concurrencyKey = "i18n.model.http-concurrency"
	if config.IsSet(concurrencyKey) {
		value, err := modelConfigInteger(config.Get(concurrencyKey), concurrencyKey)
		if err != nil || value < 1 || value > modelMaxHTTPConcurrency {
			return options, fmt.Errorf("%s must be an integer between 1 and %d", concurrencyKey, modelMaxHTTPConcurrency)
		}
		options.HTTPConcurrency = int(value)
	}
	for _, field := range []struct {
		key   string
		value **float64
	}{
		{"temperature", &options.Generation.Temperature},
		{"top-p", &options.Generation.TopP},
		{"min-p", &options.Generation.MinP},
		{"repeat-penalty", &options.Generation.RepeatPenalty},
	} {
		key := "i18n.model.generation." + field.key
		if !config.IsSet(key) {
			continue
		}
		value, err := modelConfigNumber(config.Get(key), key)
		if err != nil {
			return options, err
		}
		*field.value = &value
	}
	for _, field := range []struct {
		key   string
		value **int
	}{
		{"top-k", &options.Generation.TopK},
		{"max-tokens", &options.Generation.MaxTokens},
	} {
		key := "i18n.model.generation." + field.key
		if !config.IsSet(key) {
			continue
		}
		value, err := modelConfigInteger(config.Get(key), key)
		if err != nil || int64(int(value)) != value {
			return options, fmt.Errorf("%s must be an integer", key)
		}
		converted := int(value)
		*field.value = &converted
	}
	const seedKey = "i18n.model.generation.seed"
	if config.IsSet(seedKey) {
		value, err := modelConfigInteger(config.Get(seedKey), seedKey)
		if err != nil {
			return options, err
		}
		options.Generation.Seed = &value
	}
	return options, nil
}

func modelConfigInteger(value any, key string) (int64, error) {
	switch typed := value.(type) {
	case int:
		return int64(typed), nil
	case int64:
		return typed, nil
	case int32:
		return int64(typed), nil
	case string:
		if parsed, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64); err == nil {
			return parsed, nil
		}
	}
	return 0, fmt.Errorf("%s must be an integer", key)
}

func modelConfigNumber(value any, key string) (float64, error) {
	var result float64
	switch typed := value.(type) {
	case float64:
		result = typed
	case float32:
		result = float64(typed)
	case int:
		result = float64(typed)
	case int64:
		result = float64(typed)
	case string:
		var err error
		result, err = strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, fmt.Errorf("%s must be a finite number", key)
		}
	default:
		return 0, fmt.Errorf("%s must be a finite number", key)
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, fmt.Errorf("%s must be a finite number", key)
	}
	return result, nil
}
