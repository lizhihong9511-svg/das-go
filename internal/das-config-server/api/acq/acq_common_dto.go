package acq

type BatchAcqPoint struct {
	RtuMrid string `json:"rtuMrid"`

	AcqPointList []*AcqPoint `json:"acqPointList"`
}

type AcqPoint struct {
	Mrid        string `json:"mrid" form:"mrid"`
	Prefix      string `json:"prefix" form:"prefix"`
	Name        string `json:"name" form:"name"`
	Description string `json:"description" form:"description"`
	PointNo     int32  `json:"pointNo" form:"pointNo"`
}

type AcqPointKeyDTO struct {
	RtuMrid string `json:"rtuMrid" form:"rtuMrid"`
	PointNo string `json:"pointNo" form:"pointNo"`
}

type AcqPointPageQueryDTO struct {
	Page     *int64  `json:"page" form:"page"`
	Rows     *int64  `json:"rows" form:"rows"`
	RtuMrids string  `json:"rtuMrids" form:"rtuMrids"` //rtuMrids,逗号分割
	Keyword  string  `json:"keyword" form:"keyword"`
	Quality  *string `json:"quality" form:"quality"`
}

type AcqExcelDTO struct {
	RtuMrid  []string `json:"rtuMrid" form:"rtuMrid"`
	FileName string   `json:"fileName" form:"fileName"`
	FileType string   `json:"fileType" form:"fileType"`
}

type ReplaceAcqDTO struct {
	Mrid              string `json:"mrid" form:"mrid"`
	RtuMrid           string `json:"rtuMrid" form:"rtuMrid"`
	PointNo           int32  `json:"pointNo" form:"pointNo"`
	PrefixBefore      string `json:"prefixBefore" form:"prefixBefore"`
	PrefixAfter       string `json:"prefixAfter" form:"prefixAfter"`
	NameBefore        string `json:"nameBefore" form:"nameBefore"`
	NameAfter         string `json:"nameAfter" form:"nameAfter"`
	DescriptionBefore string `json:"descriptionBefore" form:"descriptionBefore"`
	DescriptionAfter  string `json:"descriptionAfter" form:"descriptionAfter"`
	ReplaceType       bool   `json:"replaceType" form:"replaceType"`
}
