package i18n

import "github.com/spf13/viper"

// BindEnvironment makes the Docker overlay explicit without replacing unrelated
// application configuration or writing credentials into YAML files.
func BindEnvironment(config *viper.Viper) {
	for key, name := range map[string]string{
		"i18n.enabled":                         "DAS_I18N_ENABLED",
		"i18n.datasource":                      "DAS_I18N_DATASOURCE",
		"i18n.catalog.candidate-dir":           "DAS_I18N_CATALOG_CANDIDATE_DIR",
		"i18n.catalog.sync-enabled":            "DAS_I18N_CATALOG_SYNC_ENABLED",
		"i18n.sqlite.read-pool.enabled":        "DAS_I18N_SQLITE_READ_POOL_ENABLED",
		"i18n.sqlite.read-pool.connections":    "DAS_I18N_SQLITE_READ_POOL_CONNECTIONS",
		"i18n.display.enabled":                 "DAS_I18N_DISPLAY_ENABLED",
		"i18n.redis.enabled":                   "DAS_I18N_REDIS_ENABLED",
		"i18n.redis.ttl":                       "DAS_I18N_REDIS_TTL",
		"i18n.redis.address":                   "DAS_I18N_REDIS_ADDRESS",
		"i18n.redis.password":                  "DAS_I18N_REDIS_PASSWORD",
		"i18n.internal.enabled":                "DAS_I18N_INTERNAL_ENABLED",
		"i18n.internal.allowed-cidrs":          "DAS_I18N_INTERNAL_ALLOWED_CIDRS",
		"i18n.internal.services":               "DAS_I18N_INTERNAL_SERVICES",
		"i18n.model.url":                       "DAS_I18N_MODEL_URL",
		"i18n.model.protocol":                  "DAS_I18N_MODEL_PROTOCOL",
		"i18n.model.name":                      "DAS_I18N_MODEL_NAME",
		"i18n.model.concurrency":               "DAS_I18N_MODEL_CONCURRENCY",
		"i18n.model.batch-size":                "DAS_I18N_MODEL_BATCH_SIZE",
		"i18n.model.http-concurrency":          "DAS_I18N_MODEL_HTTP_CONCURRENCY",
		"i18n.model.api-key-env":               "DAS_I18N_MODEL_API_KEY_ENV",
		"i18n.model.text-prompt-file":          "DAS_I18N_MODEL_TEXT_PROMPT_FILE",
		"i18n.model.html-prompt-file":          "DAS_I18N_MODEL_HTML_PROMPT_FILE",
		"i18n.model.generation.temperature":    "DAS_I18N_MODEL_TEMPERATURE",
		"i18n.model.generation.top-p":          "DAS_I18N_MODEL_TOP_P",
		"i18n.model.generation.top-k":          "DAS_I18N_MODEL_TOP_K",
		"i18n.model.generation.min-p":          "DAS_I18N_MODEL_MIN_P",
		"i18n.model.generation.repeat-penalty": "DAS_I18N_MODEL_REPEAT_PENALTY",
		"i18n.model.generation.max-tokens":     "DAS_I18N_MODEL_MAX_TOKENS",
		"i18n.model.generation.seed":           "DAS_I18N_MODEL_SEED",
		"i18n.remote.enabled":                  "DAS_I18N_REMOTE_ENABLED",
		"i18n.remote.base-url":                 "DAS_I18N_REMOTE_BASE_URL",
		"i18n.remote.rules-refresh-interval":   "DAS_I18N_REMOTE_RULES_REFRESH_INTERVAL",

		"i18n.json-translation.max-request-bytes": "DAS_I18N_JSON_TRANSLATION_MAX_REQUEST_BYTES",
		"i18n.json-translation.max-nodes":         "DAS_I18N_JSON_TRANSLATION_MAX_NODES",
	} {
		_ = config.BindEnv(key, name)
	}
}
