// enums/graph_status_string.go
package enums

import (
	"encoding/json"
	"fmt"
)

// GraphStatus 表示图的生成状态（基于字符串）
type GraphStatus string

// 枚举值定义
const (
	UN_GEN              GraphStatus = "UN_GEN"
	CLEANING            GraphStatus = "CLEANING"
	IN_CHANGING_VERSION GraphStatus = "IN_CHANGING_VERSION"
	GENERATING          GraphStatus = "GENERATING"
	GENERATED_SUCCEED   GraphStatus = "GENERATED_SUCCEED"
	GENERATED_FAIL      GraphStatus = "GENERATED_FAIL"
)

// graphStatusDescs 枚举值到其中文描述的映射
var graphStatusDescs = map[GraphStatus]string{
	UN_GEN:              "模型未生成",
	CLEANING:            "模型清理中",
	IN_CHANGING_VERSION: "切换版本中",
	GENERATING:          "正在生成模型",
	GENERATED_SUCCEED:   "生成模型成功",
	GENERATED_FAIL:      "生成模型失败",
}

// Desc 返回枚举值的中文描述
func (s GraphStatus) Desc() string {
	if desc, exists := graphStatusDescs[s]; exists {
		return desc
	}
	return "未知状态"
}

// MarshalJSON 和 UnmarshalJSON 对于字符串枚举通常无需自定义，
// 因为 JSON 库天然支持 string 类型的序列化与反序列化。
// 但如果您需要严格的校验，可以在 UnmarshalJSON 中实现。
func (s *GraphStatus) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	status := GraphStatus(str)
	switch status {
	case UN_GEN, CLEANING, IN_CHANGING_VERSION, GENERATING, GENERATED_SUCCEED, GENERATED_FAIL:
		*s = status
		return nil
	default:
		return fmt.Errorf("无效的 GraphStatus 值: %s", str)
	}
}
