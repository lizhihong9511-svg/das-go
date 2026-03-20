// enums/draw_type.go
package enums

import (
	"encoding/json"
	"fmt"
)

// DrawTypeEnum 表示图的绘制类型（基于字符串）
type DrawTypeEnum string

// 枚举值定义
const (
	FEEDER                  DrawTypeEnum = "FEEDER"
	LOWVOLTAGEAREAS         DrawTypeEnum = "LOWVOLTAGEAREAS"
	SUBSTATION              DrawTypeEnum = "SUBSTATION"
	SYSTEM                  DrawTypeEnum = "SYSTEM"
	USERLOWVOLTAGEAREAS     DrawTypeEnum = "USERLOWVOLTAGEAREAS"
	FEEDLOWVOLTAGEAREASUSER DrawTypeEnum = "FEEDLOWVOLTAGEAREASUSER"
	GEO                     DrawTypeEnum = "GEO"
	TIE                     DrawTypeEnum = "TIE"
)

// drawTypeDescs 枚举值到其中文描述的映射
var drawTypeDescs = map[DrawTypeEnum]string{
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
func (d *DrawTypeEnum) Desc() string {
	if desc, exists := drawTypeDescs[*d]; exists {
		return desc
	}
	return "未知类型"
}

// String 返回枚举值的字符串表示（实现Stringer接口）
func (d *DrawTypeEnum) String() string {
	return string(*d)
}

// UnmarshalJSON 自定义JSON反序列化，进行严格的输入校验
func (d *DrawTypeEnum) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	drawType := DrawTypeEnum(str)
	switch drawType {
	case FEEDER, LOWVOLTAGEAREAS, SUBSTATION, SYSTEM,
		USERLOWVOLTAGEAREAS, FEEDLOWVOLTAGEAREASUSER, GEO, TIE:
		*d = drawType
		return nil
	default:
		return fmt.Errorf("无效的 DrawTypeEnum 值: %s", str)
	}
}
