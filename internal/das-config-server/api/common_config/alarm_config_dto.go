package common_config

type AlarmCategoryDTO struct {
	Id            int32  `json:"id" form:"id"`                       // 唯一标识,告警类别ID
	MridType      string `json:"mridType" form:"mridType"`           // MRID类型
	AlarmType     string `json:"alarmType" form:"alarmType"`         // 告警类型
	MeasureType   string `json:"measureType" form:"measureType"`     // 测量类型
	ClientUseFlag int32  `json:"clientUseFlag" form:"clientUseFlag"` // 客户端使用标志
	WebUseFlag    int32  `json:"webUseFlag" form:"webUseFlag"`       // WEB端使用标志
}

type UpdateAlarmCategoryWebUserFlagDTO struct {
	Id         int32 `json:"id" form:"id"`                 // 唯一标识,告警类别ID
	WebUseFlag int32 `json:"webUseFlag" form:"webUseFlag"` // WEB端使用标志,0：不启动,1：启动
}

type UpdateAlarmCategoryClientUserFlagDTO struct {
	Id            int32 `json:"id" form:"id"`                       // 唯一标识,告警类别ID
	ClientUseFlag int32 `json:"clientUseFlag" form:"clientUseFlag"` // 客户端使用标志,0：不启动,1：启动
}

type SettingDeleteByIdDTO struct {
	Code  string `json:"code" form:"code"`
	Codes string `json:"codes" form:"codes"`
}

type SettingPageDTO struct {
	Page   *int64 `json:"page" form:"page"`
	Rows   *int64 `json:"rows" form:"rows"`
	Code   string `json:"code" form:"code"`
	Name   string `json:"name" form:"name"`
	Value  string `json:"value" form:"value"`
	Groups string `json:"groups" form:"groups"`
}
