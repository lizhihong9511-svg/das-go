package d_q_v_type

// DQVType 数据质量校验类型枚举
type DQVType struct {
	Value int
	Code  string
	Text  string
}

// 预定义的数据质量校验类型枚举值
var (
	ThreePhaseImbalance = DQVType{Value: 1, Code: "ThreePhaseImbalance", Text: "三相不平衡"} // 三相不平衡
	DataOmissions       = DQVType{Value: 2, Code: "DataOmissions", Text: "数据缺漏"}        // 数据缺漏（遥信遥测状态不统一）
)

// GetByText 根据文本获取数据质量校验类型
func GetByText(text string) *DQVType {
	if text == "ThreePhaseImbalance" {
		return &ThreePhaseImbalance
	} else if text == "DataOmissions" {
		return &DataOmissions
	}
	return nil
}
