package utils

import "git.utapp.cn/das-go/internal/pkg/converter"

type RangeDO struct {
	DownValue *float64
	UpValue   *float64
}

func GetStorageAdjustRange(totW, ratedPower float64) RangeDO {
	if ratedPower == 0 && totW == 0 {
		return RangeDO{}
	}

	var downValue, upValue float64
	if totW == 0 {
		downValue = -ratedPower
		upValue = ratedPower
	} else if totW > 0 {
		upValue = ratedPower - totW
		downValue = -(ratedPower + totW)
	} else {
		downValue = -ratedPower + totW
		upValue = ratedPower + totW
	}
	return RangeDO{DownValue: &downValue, UpValue: &upValue}
}

func GetPvAdjustRange(totW, ratedPower float64) RangeDO {
	if ratedPower == 0 && totW == 0 {
		return RangeDO{}
	}

	return RangeDO{
		DownValue: converter.Float64Ptr(-totW),
		UpValue:   converter.Float64Ptr(0),
	}
}

func GetChargingPileAdjustRange(totW, ratedPower float64) RangeDO {
	if ratedPower == 0 && totW == 0 {
		return RangeDO{}
	}

	var downValue, upValue float64
	if totW > 0 {
		upValue = ratedPower - totW
		downValue = -totW
	} else {
		upValue = ratedPower
	}
	return RangeDO{DownValue: &downValue, UpValue: &upValue}
}
