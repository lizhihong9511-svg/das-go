// enums/draw_type.go
package enums

import (
	"encoding/json"
	"fmt"
)

// DrawType 表示图的绘制类型（基于字符串）
type DrawType string

// 枚举值定义
const (
	FEEDER                  DrawType = "FEEDER"
	LOWVOLTAGEAREAS         DrawType = "LOWVOLTAGEAREAS"
	SUBSTATION              DrawType = "SUBSTATION"
	SYSTEM                  DrawType = "SYSTEM"
	USERLOWVOLTAGEAREAS     DrawType = "USERLOWVOLTAGEAREAS"
	FEEDLOWVOLTAGEAREASUSER DrawType = "FEEDLOWVOLTAGEAREASUSER"
	GEO                     DrawType = "GEO"
	TIE                     DrawType = "TIE"
)

// drawTypeDescs 枚举值到其中文描述的映射
var drawTypeDescs = map[DrawType]string{
	FEEDER:                  "馈线",
	LOWVOLTAGEAREAS:         "台区",
	SUBSTATION:              "变电站",
	SYSTEM:                  "系统图",
	USERLOWVOLTAGEAREAS:     "用户图",
	FEEDLOWVOLTAGEAREASUSER: "专变台区图",
	GEO:                     "地理图",
	TIE:                     "联络图",
}

// Desc 返回枚举值的中文描述
func (d *DrawType) Desc() string {
	if desc, exists := drawTypeDescs[*d]; exists {
		return desc
	}
	return "未知类型"
}

// String 返回枚举值的字符串表示（实现Stringer接口）
func (d *DrawType) String() string {
	return string(*d)
}

// UnmarshalJSON 自定义JSON反序列化，进行严格的输入校验
func (d *DrawType) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	drawType := DrawType(str)
	switch drawType {
	case FEEDER, LOWVOLTAGEAREAS, SUBSTATION, SYSTEM,
		USERLOWVOLTAGEAREAS, FEEDLOWVOLTAGEAREASUSER, GEO, TIE:
		*d = drawType
		return nil
	default:
		return fmt.Errorf("无效的 DrawType 值: %s", str)
	}
}
