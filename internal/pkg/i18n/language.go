package i18n

import "git.utapp.cn/das-go/internal/pkg/locale"

// Source languages describe stored text; they are never inferred from the
// requested display language or from the presence of particular characters.
func supportedSourceLanguage(value string) bool {
	return value == locale.Chinese || value == locale.English
}

func effectiveSourceLanguage(defaultLang, declared string) string {
	if defaultLang != "" {
		if supportedSourceLanguage(defaultLang) {
			return defaultLang
		}
		return ""
	}
	if supportedSourceLanguage(declared) {
		return declared
	}
	return ""
}

func (e *Engine) effectiveFieldLanguage(field CatalogField) string {
	return effectiveSourceLanguage(e.defaultSourceLang, field.SourceLang)
}

func translationNeeded(source, target string) bool {
	return supportedSourceLanguage(source) && supportedSourceLanguage(target) && source != target
}

func (e *Engine) rulesNeedTranslation(rules []Rule, target string) bool {
	for _, rule := range rules {
		if rule.Enabled && translationNeeded(e.ruleSourceLanguage(rule), target) {
			return true
		}
	}
	return false
}

func modelLanguageName(code string) string {
	if code == locale.Chinese {
		return "简体中文"
	}
	if code == locale.English {
		return "英语"
	}
	return ""
}

func originalResolveResult(item ResolveResult) bool {
	return item.State == "FALLBACK" && (item.Reason == "DISABLED" || item.Reason == "SAME_LANGUAGE")
}

func (e *Engine) defaultTargetLanguage() string {
	if e.defaultSourceLang == "en" {
		return "zh-CN"
	}
	return "en"
}
