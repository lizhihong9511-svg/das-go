package api

/**
手动下发（直接控制设备本体）相关的请求/响应结构。
与"自动平衡"不同：自动平衡走类型级/设备级分配，手动下发由用户在界面上为每台设备指定目标功率，
下发后逐台直接设定设备本体的控制属性，并落控制日志、参与回执闭环。
*/

// ManualControlReqVo 手动下发请求
type ManualControlReqVo struct {
	// AreaId 台区ID（控制日志的归属区域）
	AreaId string `json:"areaId"`

	// AreaName 台区名称（仅用于控制日志展示，可为空）
	AreaName string `json:"areaName"`

	// Items 待下发的设备清单
	Items []*ControlAreaVo `json:"items"`
}

// 手动下发单台响应码
// 与 Status 的关系：Status 是可读状态(RUN/FAIL/SKIP)，RspCode 是给前端做机器判断的数值码。
// 未取用数采回执的 YKRspResult(0失败/1成功/2超时) 体系：这里只管"下发动作"的结果，
// 设备回执是异步的，超时/失败由控制日志闭环，不在此同步返回。
const (
	RspCodeSkipped = -1 // 未下发（目标值与当前值一致、类型不支持等）
	RspCodeFailed  = 0  // 下发失败（构建失败或下游返回错误）
	RspCodeSuccess = 1  // 已下发成功，等待设备回执
)

// ManualControlItemVo 单台设备的手动下发结果
type ManualControlItemVo struct {
	// ControlId 目标设备ID（mrid）
	ControlId string `json:"controlId"`

	// ControlName 目标设备名称
	ControlName string `json:"controlName"`

	// ControlAreaType 可控区域类型
	ControlAreaType string `json:"controlAreaType"`

	// DeviceTypeName 可控区域类型名称（储能/光伏/充电桩）
	DeviceTypeName string `json:"deviceTypeName"`

	// CurActivePower 下发时设备当前有功功率(kW)
	CurActivePower float32 `json:"curActivePower"`

	// RatedPower 设备额定功率(kW)
	RatedPower float32 `json:"ratedPower"`

	// TargetPower 用户给定的目标有功功率(kW)
	TargetPower float32 `json:"targetPower"`

	// PlanValue 实际下发值：储能/充电桩为调节量(kW)，光伏为限功率百分比(%)
	PlanValue float32 `json:"planValue"`

	// PropertyName 下发使用的控制属性名
	PropertyName string `json:"propertyName"`

	// Status 下发结果：RUN-已下发等待回执 / FAIL-下发失败 / SKIP-未下发
	Status string `json:"status"`

	// RspCode 响应码：1-已下发成功 / 0-下发失败 / -1-未下发
	RspCode int `json:"rspCode"`

	// Message 结果说明（失败原因、跳过原因）
	Message string `json:"message"`
}

// ManualControlResultVo 手动下发结果
type ManualControlResultVo struct {
	// ControlManageId 本次手动下发的控制管理ID（控制日志 ControlManageID）
	ControlManageId string `json:"controlManageId"`

	// Total 请求设备总数
	Total int `json:"total"`

	// SuccessCount 下发成功台数
	SuccessCount int `json:"successCount"`

	// FailCount 下发失败台数
	FailCount int `json:"failCount"`

	// SkippedCount 未下发台数（目标值无变化/不支持等）
	SkippedCount int `json:"skippedCount"`

	// Items 逐台结果
	Items []*ManualControlItemVo `json:"items"`
}
