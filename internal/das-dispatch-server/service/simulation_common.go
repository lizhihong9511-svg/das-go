package service

import (
	"strconv"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// 仿真相关常数
const (
	// mRate 兆瓦转换系数（kW -> MW）
	mRate = 1000.0

	// hvRate 高压转换系数（标幺值 -> kV）
	hvRate = 10.0

	// lvRate 低压转换系数（标幺值 -> V）
	lvRate = 0.4

	// ratedVolB 开关默认额定电压（kV）
	ratedVolB = 10.0

	// ratedCurB 开关默认额定电流（A）
	ratedCurB = 200.0

	// ratedVolT 变压器默认额定电压（kV）
	ratedVolT = 0.4

	// ratedCurT 变压器默认额定电流（A）
	ratedCurT = 1000.0

	// limitVol 电压限制比例
	limitVol = 0.07

	// limitCur 电流限制比例
	limitCur = 1.0
)

// getBreakerVol 获取开关电压状态
func getBreakerVol(value, upperLimit, lowerLimit float64) string {
	if value > upperLimit {
		return string(enums.StatusOverVol)
	}
	if value < lowerLimit {
		return string(enums.StatusLowVol)
	}
	return string(enums.StatusNormal)
}

// getBreakerCurrent 获取开关电流状态
func getBreakerCurrent(value, ratedCur, limitCur float64) string {
	if value > ratedCur*limitCur {
		return string(enums.StatusOverCur)
	}
	return string(enums.StatusNormal)
}

// parseFloatSafe 安全解析浮点数
func parseFloatSafe(s string, defaultVal float64) float64 {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return defaultVal
	}
	return v
}
