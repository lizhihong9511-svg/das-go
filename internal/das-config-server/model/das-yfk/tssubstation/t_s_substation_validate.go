package tssubstation

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSSubstation) TSSubstationValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":     {"required"},
		"name":           {"required"},
		"company":        {"required"},
		"subcontrolarea": {"required"},
	}

	messages := map[string][]string{
		"resourceid":     {"required:资源Id为必填项"},
		"name":           {"required:名称为必填项"},
		"company":        {"required:所属电力公司为必填项"},
		"subcontrolarea": {"required:所属电力分区为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
