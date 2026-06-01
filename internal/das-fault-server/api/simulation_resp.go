package api

/**
 * @author yangdingming
 * @description 故障模拟RespDTO
 * @date 2024/7/23 11:23
 */

// SimulationRespDTO 故障模拟响应DTO
type SimulationRespDTO struct {
	FaultOccur                 *SimulationItemDTO          `json:"faultOccur"`                 // 故障发生
	Isolation                  *SimulationItemDTO          `json:"isolation"`                  // 故障隔离
	AbnormalCondition          []*SimulationItemDTO        `json:"abnormalCondition"`          // 异常工况
	AllLoadShift               []*SimulationItemDTO        `json:"allLoadShift"`               // 完整负荷转供路径
	LoadShift                  *SimulationItemDTO          `json:"loadShift"`                  // 负荷转供
	FaultRecovery              *SimulationItemDTO          `json:"faultRecovery"`              // 故障恢复
	IndependentPowerSupplyList *SimulationItemDTO          `json:"independentPowerSupplyList"` // 独立供电
	FaultID                    string                      `json:"faultId"`                    // 故障id
	LineID                     string                      `json:"lineId"`                     // 线路id
	LineName                   string                      `json:"lineName"`                   // 线路名称
	OutLineSwitchID            string                      `json:"outLineSwitchId"`            // 出线开关id
	IsolationAndLoadShift      []*IsolationAndLoadShiftDTO `json:"isolationAndLoadShift"`      // 隔离方案和转供方案的对应关系
}

// SimulationItemDTO 故障模拟子项DTO
type SimulationItemDTO struct {
	Desc           string               `json:"desc,omitempty"`           // 描述
	FaultDesc      string               `json:"faultDesc,omitempty"`      // 故障描述
	ID             string               `json:"id,omitempty"`             // 设备ID
	Status         int                  `json:"status,omitempty"`         // 状态
	Children       []*SimulationItemDTO `json:"children,omitempty"`       // 子节点
	FaultAreaIds   []string             `json:"faultAreaIds,omitempty"`   // 故障区间id集合
	BranchSwitchID string               `json:"branchSwitchId,omitempty"` // 分支开关id
	Number         int                  `json:"number,omitempty"`         // 分支开关序号
}

// IsolationAndLoadShiftDTO 隔离方案与转供方案对应关系DTO
type IsolationAndLoadShiftDTO struct {
	IsolationSchema *SimulationItemDTO   `json:"isolationSchema,omitempty"` // 隔离方案
	LoadShiftSchema []*SimulationItemDTO `json:"loadShiftSchema,omitempty"` // 转供方案
}
