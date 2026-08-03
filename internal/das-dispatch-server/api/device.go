package api

// DeviceDTO 设备信息DTO（对应Java的DeviceDTO）
type DeviceDTO struct {
	RatedVoltage  *float32 // 额定电压
	RatedCurrent  *float32 // 额定电流
	RatedPower    *float32 // 额定功率
	Voltage       *float32 // 当前电压
	Current       *float32 // 当前电流
	Cos           *float32 // 功率因数
	LoadRate      *float32 // 负载率
	NowLoad       *float32 // 电压合格率
	ActivePower   *float32 // 当前有功功率
	ReactivePower *float32 // 当前无功功率
	DiffValue     *float32 // 电压差值
	DiffCurrent   *float32 // 电流差值
}

// DeviceInfoDto 设备信息DTO（对应Java的DeviceInfoDto）
type DeviceInfoDto struct {
	RatedCurrent  float32
	RatedVoltage  float32
	Voltage       float32
	Current       float32
	ActivePower   float32
	ReactivePower float32
	Cos           float32
	DiffValue     float32
	DiffCurrent   float32
}

// 主动平衡计算相关常量
const (
	CTL_VALUE = float32(100)  // 控制目标默认值
	CTL_RANGE = float32(10)   // 调节裕度
	VOL_VALUE = float32(1000) // 电压转换v-->kv
	LOW_VOL   = float32(100)  // 低电压转换v-->kv
)
