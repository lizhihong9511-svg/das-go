package tbasevoltagelevel

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseVoltageLevel) TBaseVoltageLevelValidate() map[string][]string {
	rules := map[string][]string{
		"mrid":        {"required"},
		"name":        {"required"},
		"description": {"required"},
		"voltageBase": {"numeric"},
	}

	messages := map[string][]string{
		"mrid":        {"required:唯一标识为必填项"},
		"name":        {"required:名称为必填项"},
		"description": {"required:描述为必填项"},
		"voltageBase": {"numeric:基准电压,t_base_voltage_base(id)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
