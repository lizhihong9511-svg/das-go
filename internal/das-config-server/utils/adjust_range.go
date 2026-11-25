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

// GetDieselAdjustRange 油机（柴油发电机）可调范围
// 油机是发电装置，出力区间恒为 [0, 额定容量]：
//   - 上调 = 额定 - 当前出力（增发）
//   - 下调 = -当前出力（降出力，最低到 0 即停机）
//
// 与储能的区别：储能既可作为负荷充电（下限可为负），油机不能吸收有功，故下限不会比 -当前出力 更负。
func GetDieselAdjustRange(totW, ratedPower float64) RangeDO {
	if ratedPower == 0 && totW == 0 {
		return RangeDO{}
	}

	// 遥测异常（如停机瞬间反向计量）按 0 处理，避免算出正的下调能力
	if totW < 0 {
		totW = 0
	}
	// 台账缺额定容量时，只承认当前出力为上限，避免凭空放大可调能力
	if ratedPower < totW {
		ratedPower = totW
	}

	upValue := ratedPower - totW
	downValue := -totW
	return RangeDO{DownValue: &downValue, UpValue: &upValue}
}
