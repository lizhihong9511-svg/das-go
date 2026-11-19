// Package coldstartmodel 冷启动模型参数数据模型。
//
// 冷启动场景下缺少历史样本，预测改用物理 / 统计基线模型：
//   - 光伏（Photovoltaic）：采用 PVWatts 物理模型，参数含经纬度、装机容量、
//     组件倾角、方位角、大气透过率、功率温度系数、系统损耗率、基线峰值出力比；
//   - 负荷（Load）：采用负荷基线模型，参数含负荷总额定功率、同时系数、
//     工作日系数、温度敏感系数、温度基线。
//
// 两类参数共用一张表 t_cold_start_model，通过 model_type 分流，
// 两组专有列互斥（用不到的列写 NULL）。
package coldstartmodel

// TableNameColdStartModel 冷启动模型参数表名。
const TableNameColdStartModel = "t_cold_start_model"

// 表列名常量（与 gorm tag 中的 column 保持一致）。
const (
	// 通用列。
	ColId            = "id"
	ColName          = "name"
	ColModelType     = "model_type"
	ColMrid          = "mrid"
	ColRadioAreaMrid = "radio_area_mrid"
	ColDescription   = "description"
	ColAvailable     = "available"

	// 光伏（PVWatts 物理模型）专有列。
	ColLongitude                = "longitude"
	ColLatitude                 = "latitude"
	ColInstallCapacity          = "install_capacity"
	ColTiltAngle                = "tilt_angle"
	ColAzimuthAngle             = "azimuth_angle"
	ColAtmosphericTransmittance = "atmospheric_transmittance"
	ColPowerTempCoefficient     = "power_temp_coefficient"
	ColSystemLossRate           = "system_loss_rate"
	ColBaselinePeakRatio        = "baseline_peak_ratio"

	// 负荷专有列。
	ColRatedPower        = "rated_power"
	ColCoincidenceFactor = "coincidence_factor"
	ColWorkdayFactor     = "workday_factor"
	ColTempSensitivity   = "temp_sensitivity"
	ColTempBaseline      = "temp_baseline"

	// 审计列。
	ColCreateTime      = "create_time"
	ColCreateTimeStamp = "create_time_stamp"
	ColUpdateTime      = "update_time"
	ColUpdateTimeStamp = "update_time_stamp"
)

// 模型类型取值（与 t_base_forecast_model.model_type 保持一致）。
const (
	// ModelTypePhotovoltaic 光伏冷启动（PVWatts 物理模型）。
	ModelTypePhotovoltaic = "Photovoltaic"
	// ModelTypeLoad 负荷冷启动（负荷基线模型）。
	ModelTypeLoad = "Load"
)

// ColdStartModel 冷启动模型参数。
//
// 数值型业务列一律使用指针：
//   - nil   → 该类型下不适用该参数（光伏记录不写负荷列，反之亦然）；
//   - 非 nil → 有效取值（0 也是有效值，与"未设置"严格区分）。
type ColdStartModel struct {
	// 主键
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键" json:"id"`
	// 参数名称（如"XX台区负荷冷启动基线"）
	Name string `gorm:"column:name;not null;size:255;type:varchar(255);comment:参数名称" json:"name"`
	// 模型类型：Photovoltaic 光伏 / Load 负荷
	ModelType string `gorm:"column:model_type;not null;size:32;type:varchar(32);comment:模型类型(Photovoltaic光伏/Load负荷)" json:"modelType"`
	// 预测对象台账 mrid（设备 / 电站）
	Mrid string `gorm:"column:mrid;not null;size:255;type:varchar(255);comment:预测对象台账mrid" json:"mrid"`
	// 台区 mrid
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:台区mrid" json:"radioAreaMrid"`
	// 描述
	Description string `gorm:"column:description;size:512;type:varchar(512);comment:描述" json:"description"`
	// 是否可用：1 可用 / 0 不可用
	Available int32 `gorm:"column:available;not null;type:INT;comment:是否可用(1可用 0不可用)" json:"available"`

	// ---------- 光伏（PVWatts 物理模型）参数 ----------
	// 经度（度，-180 ~ 180）
	Longitude *float64 `gorm:"column:longitude;type:DOUBLE;comment:经度" json:"longitude"`
	// 纬度（度，-90 ~ 90）
	Latitude *float64 `gorm:"column:latitude;type:DOUBLE;comment:纬度" json:"latitude"`
	// 装机容量（kWp）
	InstallCapacity *float64 `gorm:"column:install_capacity;type:DOUBLE;comment:装机容量(kWp)" json:"installCapacity"`
	// 组件倾角（度，0 ~ 90）
	TiltAngle *float64 `gorm:"column:tilt_angle;type:DOUBLE;comment:组件倾角(度)" json:"tiltAngle"`
	// 方位角（度，0 ~ 360，正南为 0 或 180 视部署约定）
	AzimuthAngle *float64 `gorm:"column:azimuth_angle;type:DOUBLE;comment:方位角(度)" json:"azimuthAngle"`
	// 大气透过率（0 ~ 1）
	AtmosphericTransmittance *float64 `gorm:"column:atmospheric_transmittance;type:DOUBLE;comment:大气透过率" json:"atmosphericTransmittance"`
	// 功率温度系数（%/℃，通常为负）
	PowerTempCoefficient *float64 `gorm:"column:power_temp_coefficient;type:DOUBLE;comment:功率温度系数(%/度)" json:"powerTempCoefficient"`
	// 系统损耗率（0 ~ 1）
	SystemLossRate *float64 `gorm:"column:system_loss_rate;type:DOUBLE;comment:系统损耗率" json:"systemLossRate"`
	// 基线峰值出力比（0 ~ 1）
	BaselinePeakRatio *float64 `gorm:"column:baseline_peak_ratio;type:DOUBLE;comment:基线峰值出力比" json:"baselinePeakRatio"`

	// ---------- 负荷参数 ----------
	// 负荷总额定功率（kW）
	RatedPower *float64 `gorm:"column:rated_power;type:DOUBLE;comment:负荷总额定功率(kW)" json:"ratedPower"`
	// 同时系数（0 ~ 1）
	CoincidenceFactor *float64 `gorm:"column:coincidence_factor;type:DOUBLE;comment:同时系数" json:"coincidenceFactor"`
	// 工作日系数（相对基准日的倍数）
	WorkdayFactor *float64 `gorm:"column:workday_factor;type:DOUBLE;comment:工作日系数" json:"workdayFactor"`
	// 温度敏感系数（负荷随温度变化的敏感度，可为负）
	TempSensitivity *float64 `gorm:"column:temp_sensitivity;type:DOUBLE;comment:温度敏感系数" json:"tempSensitivity"`
	// 温度基线（℃，该温度下不作温度修正）
	TempBaseline *float64 `gorm:"column:temp_baseline;type:DOUBLE;comment:温度基线(度)" json:"tempBaseline"`

	// ---------- 审计 ----------
	CreateTime      string `gorm:"column:create_time;size:19;type:varchar(19);comment:创建时间" json:"createTime"`
	CreateTimeStamp int64  `gorm:"column:create_time_stamp;type:BIGINT;comment:创建时间戳" json:"createTimeStamp"`
	UpdateTime      string `gorm:"column:update_time;size:19;type:varchar(19);comment:更新时间" json:"updateTime"`
	UpdateTimeStamp int64  `gorm:"column:update_time_stamp;type:BIGINT;comment:更新时间戳" json:"updateTimeStamp"`
}

// TableName 返回物理表名。
func (*ColdStartModel) TableName() string {
	return TableNameColdStartModel
}
