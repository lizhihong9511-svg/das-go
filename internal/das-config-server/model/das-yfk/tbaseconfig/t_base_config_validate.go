package tbaseconfig

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseConfig) TBaseConfigValidate() map[string][]string {
	rules := map[string][]string{
		"cGroup": {"required"},
		"cKey":   {"required"},
	}

	messages := map[string][]string{
		"cGroup": {"required:分组,配置文件中的组名为必填项"},
		"cKey":   {"required:关键字为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
