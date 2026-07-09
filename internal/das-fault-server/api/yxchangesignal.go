package api

/**
 * @author wangshuo1
 * @time 2026/6/2 14:34
 * @desc
 * @version 1.0
 */

type YxChangeSignal struct {
	Code            string    `json:"code"`            // 消息类型 YXCHG
	Time            int64     `json:"time"`            // 消息时间戳
	Data            []*YxItem `json:"data"`            // 数据数组
	FromDataAdapter bool      `json:"fromDataAdapter"` // 数据源标识
	UUID            string    `json:"uuid"`            // 唯一标识
}

// YxItem 对应data数组中的子项结构体
type YxItem struct {
	Mrid          string `json:"mrid"`          // 唯一标识
	Value         int    `json:"value"`         // 值
	Quality       int    `json:"quality"`       // 质量码
	StationMrid   string `json:"stationMrid"`   // 站点标识（可为null）
	EquipmentMrid string `json:"equipmentMrid"` // 设备标识
	Type          int    `json:"type"`          // 类型
	LastTime      int64  `json:"lastTime"`      // 最后更新时间戳
}
