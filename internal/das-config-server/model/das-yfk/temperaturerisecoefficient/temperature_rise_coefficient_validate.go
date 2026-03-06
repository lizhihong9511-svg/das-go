package temperaturerisecoefficient

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TemperatureRiseCoefficient) TemperatureRiseCoefficientValidate() map[string][]string {
	rules := map[string][]string{
		"id":                   {"required"},
		"calculateCoefficient": {"required"},
		"stationID":            {"required"},
		"deviceID":             {"required"},
	}

	messages := map[string][]string{
		"id":                   {"required:ID为必填项"},
		"calculateCoefficient": {"required:计算系数为必填项"},
		"stationID":            {"required:厂站id为必填项"},
		"deviceID":             {"required:设备id为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}
