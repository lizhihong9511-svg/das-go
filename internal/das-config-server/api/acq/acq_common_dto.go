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
	PointNo int32  `json:"pointNo" form:"pointNo"`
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

type AcqGroupDTO struct {
	Mrid          string `json:"mrid" form:"mrid"`
	Name          string `json:"name" form:"name"`
	Description   string `json:"description" form:"description"`
	Addr          *int   `json:"addr" form:"addr"`
	YxCounts      *int   `json:"yxCounts" form:"yxCounts"`
	YcCounts      *int   `json:"ycCounts" form:"ycCounts"`
	YkCounts      *int   `json:"ykCounts" form:"ykCounts"`
	DdCounts      *int   `json:"ddCounts" form:"ddCounts"`
	SetCounts     *int   `json:"setCounts" form:"setCounts"`
	FwCounts      *int   `json:"fwCounts" form:"fwCounts"`
	Master        string `json:"master" form:"master"`
	Slave1        string `json:"slave1" form:"slave1"`
	Slave2        string `json:"slave2" form:"slave2"`
	Slave3        string `json:"slave3" form:"slave3"`
	Slave4        string `json:"slave4" form:"slave4"`
	Slave5        string `json:"slave5" form:"slave5"`
	Extend        string `json:"extend" form:"extend"`
	Type          *int   `json:"type" form:"type"`
	ChildRtuFlag  int    `json:"childRtuFlag" form:"childRtuFlag"`
	ParentRtu     string `json:"parentRtu" form:"parentRtu"`
	IdentifyCode  string `json:"identifyCode" form:"identifyCode"`
	ChildRtuCount *int   `json:"childRtuCount" form:"childRtuCount"`
	RemoteIp      string `json:"remoteIp" form:"remoteIp"`
	RemotePort    *int   `json:"remotePort" form:"remotePort"`
	LocalIp       string `json:"localIp" form:"localIp"`
	LocalPort     *int   `json:"localPort" form:"localPort"`
}
