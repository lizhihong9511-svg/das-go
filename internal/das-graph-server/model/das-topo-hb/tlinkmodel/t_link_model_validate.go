package tlinkmodel

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TLinkModel) TLinkModelValidate() map[string][]string {
	rules := map[string][]string{
		"subregionID":   {"required"},
		"subregionName": {"required"},
	}

	messages := map[string][]string{
		"subregionID":   {"required:子区域id为必填项"},
		"subregionName": {"required:子区域名称为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
