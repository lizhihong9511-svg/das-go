package tstapchanger

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSTapchanger) TSTapchangerValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid": {"required"},
		"name":       {"required"},
		"tapmin":     {"numeric"},
		"tapmax":     {"numeric"},
		"tapnom":     {"numeric"},
		"tapneutral": {"numeric"},
		"tapstep":    {"required"},
	}

	messages := map[string][]string{
		"resourceid": {"required:资源Id为必填项"},
		"name":       {"required:名称为必填项"},
		"tapmin":     {"numeric:最小档位必须为数字"},
		"tapmax":     {"numeric:最大档位必须为数字"},
		"tapnom":     {"numeric:正常档位必须为数字"},
		"tapneutral": {"numeric:中间档位必须为数字"},
		"tapstep":    {"required:档距为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
