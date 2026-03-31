package substationrelatesectiond

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *SubstationRelateSectiond) SubstationRelateSectiondValidate() map[string][]string {
	rules := map[string][]string{
		"id":       {"required"},
		"graphID":  {"required"},
		"fileName": {"required"},
	}

	messages := map[string][]string{
		"id":       {"required:ID为必填项"},
		"graphID":  {"required:GraphID为必填项"},
		"fileName": {"required:FileName为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
