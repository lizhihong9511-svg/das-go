package api

type UpdateGraphIdDTO struct {
	Mrid    string `json:"mrid" form:"mrid"`       //站线台用户mrid
	Type    string `json:"type" form:"type"`       //站线台用户类型
	GraphId string `json:"graphId" form:"graphId"` //图id
}
