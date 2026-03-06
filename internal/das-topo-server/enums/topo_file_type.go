package enums

import (
	"encoding/json"
	"fmt"
)

// TopoFileTypeEnum 拓扑文件类型枚举
type TopoFileTypeEnum string

const (
	TopoFileTypeXMLCIM TopoFileTypeEnum = "XML_CIM" // cim模型
	TopoFileTypeSVG    TopoFileTypeEnum = "SVG"     // svg图形
	TopoFileTypeSIV    TopoFileTypeEnum = "SIV"     // siv图形
	TopoFileTypeUSF    TopoFileTypeEnum = "USF"     // usf文件
)

var topoFileTypeDescs = map[TopoFileTypeEnum]string{
	TopoFileTypeXMLCIM: "cim模型",
	TopoFileTypeSVG:    "svg图形",
	TopoFileTypeSIV:    "siv图形",
	TopoFileTypeUSF:    "usf文件",
}

// Desc 返回枚举值的中文描述
func (t *TopoFileTypeEnum) Desc() string {
	if desc, exists := topoFileTypeDescs[*t]; exists {
		return desc
	}
	return "未知类型"
}

func (t *TopoFileTypeEnum) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	enum := TopoFileTypeEnum(str)
	switch enum {
	case TopoFileTypeXMLCIM, TopoFileTypeSVG, TopoFileTypeSIV, TopoFileTypeUSF:
		*t = enum
		return nil
	default:
		return fmt.Errorf("无效的 TopoFileTypeEnum 值: %s", str)
	}
}
