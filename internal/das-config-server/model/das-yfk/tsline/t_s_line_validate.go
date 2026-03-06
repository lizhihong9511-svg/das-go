package tsline

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSLine) TSLineValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":     {"required"},
		"name":           {"required"},
		"voltagelevel":   {"required"},
		"subcontrolarea": {"required"},
	}

	messages := map[string][]string{
		"resourceid":     {"required:资源Id为必填项"},
		"name":           {"required:名称为必填项"},
		"voltagelevel":   {"required:电压等级为必填项"},
		"subcontrolarea": {"required:所属分区为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
