package tmapinfo

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TMapInfo) TMapInfoValidate() map[string][]string {
	rules := map[string][]string{
		"adcode": {"required"},
	}

	messages := map[string][]string{
		"adcode": {"required:地图编码为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
