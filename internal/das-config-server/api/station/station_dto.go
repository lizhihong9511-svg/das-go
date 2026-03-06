package station

import matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"

type StationQueryDTO struct {
	matev1.PageNoAndPageSizeQuery         //分页
	SubregionMrid                 *string `json:"subregionMrid" form:"subregionMrid"`           //所属的子地理区域mrid
	SubregionChildMrid            *string `json:"subregionChildMrid" form:"subregionChildMrid"` //所属子区域的子区域(供区)
	StationType                   *int32  `json:"stationType" form:"stationType"`               //变电站类型id
	VoltageLevel                  *int64  `json:"voltageLevel" form:"voltageLevel"`             //电压等级(关联基准电压id)
	Name                          *string `json:"name" form:"name"`                             //名称(模糊查询)
	Keyword                       *string `json:"keyword" form:"keyword"`                       //关键字(模糊查询名称,别名,描述)
}
