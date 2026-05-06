package acq

type AcqVO struct {
	Mrid          string `json:"mrid" form:"mrid"`
	RtuMrid       string `json:"rtuMrid" form:"rtuMrid"`         //遥信RTU唯一编号
	RtuName       string `json:"rtuName" form:"rtuName"`         //RTU名称
	PointNo       int32  `json:"pointNo" form:"pointNo"`         //遥信点序号
	Prefix        string `json:"prefix" form:"prefix"`           //遥信点前缀
	Name          string `json:"name" form:"name"`               //遥信点名称
	Description   string `json:"description" form:"description"` //遥信点描述
	DtValue       string `json:"dtValue" form:"dtValue"`
	DtQuality     string `json:"dtQuality" form:"dtQuality"`
	UpdateTime    string `json:"updateTime" form:"updateTime"`
	UpdateTimeStr string `json:"updateTimeStr" form:"updateTimeStr"`
}
