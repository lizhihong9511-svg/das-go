package api

type BatchDeleteMridsDTO struct {
	Mrid string `json:"mrid" form:"mrid"` //点唯一标识

	Mrids string `json:"mrids" form:"mrids"` //点唯一标识列表,用逗号分隔

	MridList []string `json:"mridList" form:"mridList"` //点唯一标识列表

	MridIntList []int64 `json:"mridIntList" form:"mridIntList"` //点唯一标识列表

	IdList []string `json:"idList" form:"idList"` //ID列表
}
