package api

type UpdateGraphIdDTO struct {
	Mrid                      string `json:"mrid" form:"mrid"`                                           //站线台用户mrid
	Type                      string `json:"type" form:"type"`                                           //站线台用户类型
	GraphId                   string `json:"graphId" form:"graphId"`                                     //图id
	ActiveBalanceGraph        string `json:"activeBalanceGraph" form:"activeBalanceGraph"`               //主动平衡图
	ReactivePowerControlGraph string `json:"reactivePowerControlGraph" form:"reactivePowerControlGraph"` //无功控制图
}

type ActiveBalanceDTO struct {
	FeederMrid   string `json:"feederMrid" form:"feederMrid"`     //馈线mrid
	BusinessType string `json:"businessType" form:"businessType"` //成图类型（馈线主动）KXZDPH、WGKZ
}
type ActiveBalanceVO struct {
	StationName string           `json:"stationName" form:"stationName"` //站名
	StationId   string           `json:"stationId" form:"stationId"`     //站id
	Datas       []ActiveFeederVO `json:"datas" form:"datas"`             //数据
}

type ActiveFeederVO struct {
	FeederLineName string          `json:"feederLineName" form:"feederLineName"` //馈线名称
	FeederLineId   string          `json:"feederLineId" form:"feederLineId"`     //馈线id
	Datas          []ActiveRadioVO `json:"datas" form:"datas"`                   //数据
}

type ActiveRadioVO struct {
	TqName          string         `json:"tqName" form:"tqName"`                   //台区名称
	TqId            string         `json:"tqId" form:"tqId"`                       //台区id
	TransformerId   string         `json:"transformerId" form:"transformerId"`     //台变id
	TransformerName string         `json:"transformerName" form:"transformerName"` //台变名称
	Datas           []*DataTypeDTO `json:"datas" form:"datas"`                     //数据
}

type DataTypeDTO struct {
	Key    string  `json:"key" form:"key"`       //数据类型名称
	Value  float64 `json:"value" form:"value"`   //默认值
	Unit   string  `json:"unit" form:"unit"`     //单位
	Suffix string  `json:"suffix" form:"suffix"` //后缀，用于参数绑定的后缀,比如Totw
}
