package alarm_rpc

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
)

// RcvHistoryAlarmInfo 历史告警返回数据
type RcvHistoryAlarmInfo struct {
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 时间
	Time *int64 `json:"time"`
	// 结果
	Result *int `json:"result"`
	// 原因
	Reason *string `json:"reason"`
	// 数据
	Data *ReturnData `json:"data"`
}

// ReturnData 返回数据结构
type ReturnData struct {
	// 告警总条数
	AllCount *int64 `json:"allCount"`
	// 查询到的值名排列,逗号分开
	Filed []*string `json:"filed"`
	// 值列表
	Value [][]interface{} `json:"value"`
	// 继承自 GetHistoryAlarmInfoConditionInfo 的字段
	// 开始时间,可为空
	BeginTime *int64 `json:"beginTime,omitempty"`
	// 结束时间, 可为空
	EndTime *int64 `json:"endTime,omitempty"`
	// 页码,可为空
	Page *int `json:"page,omitempty"`
	// 页码个数, 可为空
	PageItem *int `json:"pageItem,omitempty"`
	// 告警类型
	Type *int `json:"type,omitempty"`
	// 量测类型
	MeasureType *int `json:"measureType,omitempty"`
	// 点唯一ID列表
	PointCombo *api.GetHistoryAlarmInfoPointCombo `json:"pointCombo,omitempty"`
	// 厂站ID,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList,omitempty"`
	// 设备ID,可以为空
	EquipmentMridList []string `json:"equipmentMridList,omitempty"`
	// 业务类型, 可以为空
	ProfessionTypeList []int `json:"professionTypeList,omitempty"`
	// 区域ID
	RegionMridList []string `json:"regionMridList,omitempty"`
	// 子区域ID
	SubRegionMridList []string `json:"subRegionMridList,omitempty"`
}
