package api

type BatchDeleteMridsDTO struct {
	Mrids string `json:"mrids" form:"mrids"` //点唯一标识列表,用逗号分隔
}
