package api

/**
 * @author wangshuo1
 * @time 2026/6/1 15:10
 * @desc
 * @version 1.0
 */

// SimulationRespDTO 故障模拟响应 DTO
type SimulationRespDTO struct {
	FaultOccur                 *SimulationRespItemDTO      `json:"faultOccur,omitempty"`
	Isolation                  *SimulationRespItemDTO      `json:"isolation,omitempty"`
	AbnormalCondition          []*SimulationRespItemDTO    `json:"abnormalCondition,omitempty"`
	AllLoadShift               []*SimulationRespItemDTO    `json:"allLoadShift,omitempty"`
	LoadShift                  *SimulationRespItemDTO      `json:"loadShift,omitempty"`
	FaultRecovery              *SimulationRespItemDTO      `json:"faultRecovery,omitempty"`
	IndependentPowerSupplyList *SimulationRespItemDTO      `json:"independentPowerSupplyList,omitempty"`
	FaultID                    string                      `json:"faultId,omitempty"`
	LineID                     string                      `json:"lineId,omitempty"`
	LineName                   string                      `json:"lineName,omitempty"`
	OutLineSwitchID            string                      `json:"outLineSwitchId,omitempty"`
	IsolationAndLoadShift      []*IsolationAndLoadShiftDTO `json:"isolationAndLoadShift,omitempty"`
}

// SimulationRespItemDTO 子项
// 注意：ID / Status / Number 在 Java 中为包装类型且可能显式置 null，Go 中用指针表示
type SimulationRespItemDTO struct {
	Desc           string                   `json:"desc,omitempty"`
	FaultDesc      string                   `json:"faultDesc,omitempty"`
	ID             string                   `json:"id,omitempty"`
	Status         int                      `json:"status,omitempty"`
	Children       []*SimulationRespItemDTO `json:"children,omitempty"`
	FaultAreaIDs   []string                 `json:"faultAreaIds,omitempty"`
	BranchSwitchID string                   `json:"branchSwitchId,omitempty"`
	Number         int                      `json:"number,omitempty"`
}

// IsolationAndLoadShiftDTO 隔离方案与转供方案的对应关系
type IsolationAndLoadShiftDTO struct {
	IsolationSchema *SimulationRespItemDTO   `json:"isolationSchema,omitempty"`
	LoadShiftSchema []*SimulationRespItemDTO `json:"loadShiftSchema,omitempty"`
}
