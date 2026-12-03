// File: internal/das-config-server/api/history/unified_history_dto.go
//
// 统一历史记录 DTO（SOE 记录查询用）。
//
// SOE = Sequence Of Events（事件顺序记录）：把"告警 / 操作 / 故障"三源按时间顺序聚合成
// 单一时间序列，让前端能在一个表格里看到设备 / 线路 / 区域上发生的全部事件。
//
// 数据来源：
//   - 告警：t_history_alarm（DB 查）
//   - 操作：t_history_operate（DB 查）
//   - 故障：t_fault_recovery_record（HTTP 调 das-fault-server）
//
// 对应 Java：controller.history_alarm_controller.queryUnifiedHistory + UnifiedHistoryRecordDTO
package history

// UnifiedHistoryRecordDTO 统一历史记录（SOE 记录）。
//
// 字段命名按 Java 端 1:1 映射，保留 json tag 与前端兼容。
type UnifiedHistoryRecordDTO struct {
	// Id 记录 ID
	Id string `json:"id"`

	// SourceTypeName 来源类型名称（"告警" / "操作" / "故障"）
	SourceTypeName string `json:"sourceTypeName"`

	// Time 事件时间（毫秒时间戳）
	Time *int64 `json:"time,omitempty"`

	// TimeStr 事件时间字符串（"yyyy-MM-dd HH:mm:ss.SSS"）
	TimeStr string `json:"timeStr"`

	// EquipmentName 设备名称
	EquipmentName string `json:"equipmentName"`

	// StationName 厂站名称（Redis t_base_station:<stationMrid> 的 name 字段）
	StationName string `json:"stationName"`

	// FeederName 馈线名称（Redis t_base_feeder:<feederMrid> 的 name 字段）
	FeederName string `json:"feederName"`

	// Content 事件内容
	Content string `json:"content"`
}

// UnifiedHistoryReqDTO 统一历史记录查询请求。
//
// 与 Java HistoryOperationReqDTO 字段对齐（含 beginTime/endTime + deviceId + 4 个范围维度）。
type UnifiedHistoryReqDTO struct {
	// PageIndex 页码（1-based）
	PageIndex int `json:"pageIndex"`

	// PageSize 每页大小
	PageSize int `json:"pageSize"`

	// BeginTime 开始时间（"yyyy-MM-dd HH:mm:ss"，与 Java Timestamp.valueOf 一致）
	BeginTime string `json:"beginTime"`

	// EndTime 结束时间
	EndTime string `json:"endTime"`

	// DeviceId 设备 MRID（可选；为空时不按设备过滤）
	DeviceId string `json:"deviceId"`

	// Subregion 子区域 MRID
	Subregion string `json:"subregion"`

	// Feeder 馈线 MRID
	Feeder string `json:"feeder"`

	// Station 厂站 MRID
	Station string `json:"station"`

	// Region 区域 ID（HTTP Header 透传给 das-fault-server）
	Region string `json:"region,omitempty"`
}

// IPageUnifiedHistoryRecordVO 统一历史记录分页响应。
//
// 与 Java IPage<UnifiedHistoryRecordDTO> 兼容。
type IPageUnifiedHistoryRecordVO struct {
	Records []*UnifiedHistoryRecordDTO `json:"records"`
	// Total 当前"翻得到"的记录总数：每源最多贡献 min(命中数, 单源预取上限) 条，
	// 超出部分后端取不出来。分页器必须用它算页数，否则会出现"有页码但翻出来是空页"。
	Total int64 `json:"total"`
	// RealTotal 三源 Count 命中的真实总数（数据库里符合条件的全部记录）。
	// RealTotal > Total 说明结果集已触及单源预取上限，多出的记录无法翻到，
	// 前端可据此提示用户缩小时间范围。不参与分页器计算。
	RealTotal int64 `json:"realTotal"`
	// Truncated 是否存在单源被预取上限截断（等价于 RealTotal > Total）。
	Truncated bool `json:"truncated"`
}
