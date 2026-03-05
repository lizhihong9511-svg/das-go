package tscadaycglossary

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TScadaYcGlossary) TScadaYcGlossaryValidate() map[string][]string {
	rules := map[string][]string{
		"id":   {"numeric"},
		"type": {"numeric"},
		"term": {"required"},
	}

	messages := map[string][]string{
		"id":   {"numeric:ID必须为数字"},
		"type": {"numeric:Type必须为数字"},
		"term": {"required:Term为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
