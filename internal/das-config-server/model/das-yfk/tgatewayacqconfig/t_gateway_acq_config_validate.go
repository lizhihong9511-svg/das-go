package tgatewayacqconfig

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TGatewayAcqConfig) TGatewayAcqConfigValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"numeric"},
	}

	messages := map[string][]string{
		"id": {"numeric:唯一id必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
