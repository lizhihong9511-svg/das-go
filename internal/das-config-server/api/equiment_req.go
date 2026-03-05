package api

import (
	matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
)

type EquipmentReq struct {
	SubregionMrid                 *string `json:"subregion_mrid"`       //所属子区域
	StationMrid                   *string `json:"station_mrid"`         //所属厂站
	FeederMrid                    *string `json:"feeder_mrid"`          //所属馈线
	RadioAreaMrid                 *string `json:"radio_area_mrid"`      //所属台区
	ParentMrid                    *string `json:"parent_mrid"`          //所属父设备
	EquipmentType                 *int    `json:"equipment_type"`       // 所属设备类型
	SnId                          *string `json:"sn_id"`                //SN编码
	EquipmentSmallType            *int    `json:"equipment_small_type"` //设备小类
	Keyword                       *string `json:"keyword"`              // 关键字
	EquipmentTypes                []int32 `json:"equipment_types"`      //设备集合
	matev1.PageNoAndPageSizeQuery         //分页
}
