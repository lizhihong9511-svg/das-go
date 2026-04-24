package common_config

type AlarmCategoryVO struct {
	Id                int32         `json:"id" form:"id"`
	AlarmCategoryList []*CategoryVO `json:"alarmCategoryList" form:"alarmCategoryList"`
}

type CategoryVO struct {
	Category        string `json:"category" form:"category"`
	CategoryName    string `json:"categoryName" form:"categoryName"`
	MridType        string `json:"mridType" form:"mridType"`
	AlarmType       string `json:"alarmType" form:"alarmType"`
	MeasureType     string `json:"measureType" form:"measureType"`
	MridTypeName    string `json:"mridTypeName" form:"mridTypeName"`
	AlarmTypeName   string `json:"alarmTypeName" form:"alarmTypeName"`
	MeasureTypeName string `json:"measureTypeName" form:"measureTypeName"`
}
