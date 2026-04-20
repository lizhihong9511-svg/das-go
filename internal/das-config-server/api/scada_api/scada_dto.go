package scada_api

// ScadaYcTypeDTO 新增和修改遥测量测类型对象
type ScadaYcTypeDTO struct {
	ID               *int64 `json:"id" form:"id"`                             // 唯一标识
	Name             string `json:"name" form:"name"`                         // 类型名称
	Description      string `json:"description" form:"description"`           // 类型说明
	GlossarySwitch   bool   `json:"glossarySwitch" form:"glossarySwitch"`     // 遥测术语配置开关
	Over1High        string `json:"over1High" form:"over1High"`               // 越一级上限
	Over1Low         string `json:"over1Low" form:"over1Low"`                 // 越一级下限
	Over2High        string `json:"over2High" form:"over2High"`               // 越二级上限
	Over2Low         string `json:"over2Low" form:"over2Low"`                 // 越二级下限
	Over3High        string `json:"over3High" form:"over3High"`               // 越三级上限
	Over3Low         string `json:"over3Low" form:"over3Low"`                 // 越三级下限
	OverHighInReason string `json:"overHighInReason" form:"overHighInReason"` // 合理越上限
	OverLowInReason  string `json:"overLowInReason" form:"overLowInReason"`   // 合理越下限
	OverRateOfChange string `json:"overRateOfChange" form:"overRateOfChange"` // 变化率越限
}

// ScadaYcTypePageDTO 遥测量测类型对象
type ScadaYcTypePageDTO struct {
	Page    *int64 `json:"page" form:"page"`
	Rows    *int64 `json:"rows" form:"rows"`
	Keyword string `json:"keyword" form:"keyword"`
}

// ScadaYxTypeDto 遥信量类型对象
type ScadaYxTypeDto struct {
	ID                   *int64             `json:"id" form:"id"`
	Name                 string             `json:"name" form:"name"`
	Description          string             `json:"description" form:"description"`
	GlossarySwitch       bool               `json:"glossarySwitch" form:"glossarySwitch"`
	AlarmGlossaryDtoList []AlarmGlossaryDto `json:"alarmGlossaryDtoList" form:"alarmGlossaryDtoList"`
}

// ScadaYkTypeDto 遥控量类型对象
type ScadaYkTypeDto struct {
	ID             *int64 `json:"id" form:"id"`
	Name           string `json:"name" form:"name"`
	Description    string `json:"description" form:"description"`
	GlossarySwitch bool   `json:"glossarySwitch" form:"glossarySwitch"`
	PointValue1    string `json:"pointValue1" form:"pointValue1"`
	PointValue0    string `json:"pointValue0" form:"pointValue0"`
}

// AlarmGlossaryDto 遥信量术语对象
type AlarmGlossaryDto struct {
	Value int64  `json:"value" form:"value"`
	Term  string `json:"term" form:"term"`
}
