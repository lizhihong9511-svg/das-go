package tbasefeederlineinstallationplan

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseFeederLineInstallationPlan) TBaseFeederLineInstallationPlanValidate() map[string][]string {
	rules := map[string][]string{
		"id": {"required"},
	}

	messages := map[string][]string{
		"id": {"required:ID为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
