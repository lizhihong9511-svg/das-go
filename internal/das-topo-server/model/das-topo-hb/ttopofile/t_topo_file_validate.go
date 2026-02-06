package ttopofile

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TTopoFile) TTopoFileValidate() map[string][]string {
	rules := map[string][]string{
		"id":       {"required"},
		"graphID":  {"required"},
		"fileName": {"required"},
	}

	messages := map[string][]string{
		"id":       {"required:文件id为必填项"},
		"graphID":  {"required:图id为必填项"},
		"fileName": {"required:存储在存储中心的名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
