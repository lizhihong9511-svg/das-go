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
	Page            *int64  `json:"page" form:"page"`
	Rows            *int64  `json:"rows" form:"rows"`
	RtuMrids        string  `json:"rtuMrids" form:"rtuMrids"` //rtuMrids,逗号分割
	TransmitRtuMrid string  `json:"transmitRtuMrid" form:"transmitRtuMrid"`
	Keyword         string  `json:"keyword" form:"keyword"`
	Quality         *string `json:"quality" form:"quality"`
}

type AcqExcelDTO struct {
	RtuMrid     []string `json:"rtuMrid" form:"rtuMrid"`
	RtuMridList []string `json:"rtuMridList" form:"rtuMridList"`
	FileName    string   `json:"fileName" form:"fileName"`
	FileType    string   `json:"fileType" form:"fileType"`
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

type AddRtuDTO struct {
	Mrid         string  `json:"mrid" form:"mrid"`                 //唯一编码
	Name         string  `json:"name" form:"name"`                 //名称
	Description  string  `json:"description" form:"description"`   //描述
	Addr         *int32  `json:"addr" form:"addr"`                 //地址
	YxCounts     *int32  `json:"yxCounts" form:"yxCounts"`         //遥信个数
	YcCounts     *int32  `json:"ycCounts" form:"ycCounts"`         //遥测个数
	YkCounts     *int32  `json:"ykCounts" form:"ykCounts"`         //遥控个数
	DdCounts     *int32  `json:"ddCounts" form:"ddCounts"`         //电度个数
	SetCounts    *int32  `json:"setCounts" form:"setCounts"`       //设置个数
	FwCounts     *int32  `json:"fwCounts" form:"fwCounts"`         //防误个数
	Master       *string `json:"master" form:"master"`             //主通道
	Slave1       *string `json:"slave1" form:"slave1"`             //从通道1
	Slave2       *string `json:"slave2" form:"slave2"`             //从通道2
	Slave3       *string `json:"slave3" form:"slave3"`             //从通道3
	Slave4       *string `json:"slave4" form:"slave4"`             //从通道4
	Slave5       *string `json:"slave5" form:"slave5"`             //从通道5
	Extend       *string `json:"extend" form:"extend"`             //扩展
	Type         *int32  `json:"type" form:"type"`                 //类型RTU类型,0:61850;1:物联网;2:其他
	ChildRtuFlag int32   `json:"childRtuFlag" form:"childRtuFlag"` //是否为子RTU（0-不是子RTU，1是子RTU，默认为0）
	ParentRtu    *string `json:"parentRtu" form:"parentRtu"`       //所属RTU组
	IdentifyCode *string `json:"identifyCode" form:"identifyCode"` //终端识别码
}

type AcqRTUPageDTO struct {
	Page    *int64 `json:"page" form:"page"`
	Rows    *int64 `json:"rows" form:"rows"`
	Keyword string `json:"keyword" form:"keyword"`
	Mrid    string `json:"mrid" form:"mrid"` //唯一编码
}
type AcqCchPageDTO struct {
	Page     *int64 `json:"page" form:"page"`
	Rows     *int64 `json:"rows" form:"rows"`
	NodeMrid string `json:"nodeMrid" form:"nodeMrid"`
	Ip       string `json:"ip" form:"ip"`                               //IP地址
	Port     string `json:"port" form:"port"`                           //端口
	UseFlag  *int   `json:"useFlag,omitempty" form:"useFlag,omitempty"` //使用标志
	Keyword  string `json:"keyword" form:"keyword"`
}

type AcqDTO struct {
	Page                  *int64 `json:"page" form:"page"`
	Rows                  *int64 `json:"rows" form:"rows"`
	RemoteIp              string `json:"remoteIp" form:"remoteIp"`
	RemotePort            *int   `json:"remotePort" form:"remotePort"`
	Status                *int   `json:"status" form:"status"`
	StatusName            string `json:"statusName" form:"statusName"`
	RecentLinkTimeBegin   string `json:"recentLinkTimeBegin" form:"recentLinkTimeBegin"`
	RecentLinkTimeEnd     string `json:"recentLinkTimeEnd" form:"recentLinkTimeEnd"`
	RecentUnLinkTimeBegin string `json:"recentUnLinkTimeBegin" form:"recentUnLinkTimeBegin"`
	RecentUnLinkTimeEnd   string `json:"recentUnLinkTimeEnd" form:"recentUnLinkTimeEnd"`
	NodeMrid              string `json:"nodeMrid" form:"nodeMrid"`
	ConnectTimes          *int64 `json:"connectTimes" form:"connectTimes"`
	RtuName               string `json:"rtuName" form:"rtuName"`
	CchName               string `json:"cchName" form:"cchName"`
	MasterFlag            string `json:"masterFlag" form:"masterFlag"`
}

type StatusCount struct {
	OnlineCount  int64 `json:"onlineCount"`
	OfflineCount int64 `json:"offlineCount"`
}

type UpdateSysTableDTO struct {
	TableNames []string `json:"tableNames" form:"tableNames"`
}

type UpdateTransmitRtuDTO struct {
	Mrid         string `json:"mrid" form:"mrid"`
	Name         string `json:"name" form:"name"`
	Description  string `json:"description" form:"description"`
	Addr         *int   `json:"addr" form:"addr"`
	MasterBefore string `json:"masterBefore" form:"masterBefore"`
	MasterAfter  string `json:"masterAfter" form:"masterAfter"`
}

type TransmitRtuKeyDTO struct {
	Mrid   string `json:"mrid" form:"mrid"`
	Master string `json:"master" form:"master"`
}

type ChannelExcelVO struct {
	Mrid          string `json:"mrid" form:"mrid"`
	Name          string `json:"name" form:"name"`
	Des           string `json:"des" form:"des"`
	Type          int    `json:"type" form:"type"`
	TypeName      string `json:"typeName" form:"typeName"`
	NodeMrid      string `json:"nodeMrid" form:"nodeMrid"`
	NodeName      string `json:"nodeName" form:"nodeName"`
	LocalIp       string `json:"localIp" form:"localIp"`
	LocalPort     int    `json:"localPort" form:"localPort"`
	RemoteIp      string `json:"remoteIp" form:"remoteIp"`
	RemotePort    int    `json:"remotePort" form:"remotePort"`
	ComParam      string `json:"comParam" form:"comParam"`
	ProtocolId    int    `json:"protocolId" form:"protocolId"`
	ProtocolName  string `json:"protocolName" form:"protocolName"`
	ProtocolParam string `json:"protocolParam" form:"protocolParam"`
	UseFlag       int    `json:"useFlag" form:"useFlag"`
	Extend        string `json:"extend" form:"extend"`
}

type AddTransmitPointDTO struct {
	RtuMrid         string              `json:"rtuMrid" form:"rtuMrid"`                 //采集RTU号(多个用逗号分隔)
	AddPointDTOList []*AddPointNoRtuDTO `json:"addPointDTOList" form:"addPointDTOList"` //转发点列表
	TransmitRtuMrid string              `json:"transmitRtuMrid" form:"transmitRtuMrid"` //转发RTU号
}
type AddPointNoRtuDTO struct {
	Mrid    string `json:"mrid" form:"mrid"`       //mrid不能为空
	PointNo int32  `json:"pointNo" form:"pointNo"` //点序号不能为空
}

type DeleteTransmitByIdDTO struct {
	Mrid    string `json:"mrid" form:"mrid"`
	RtuMrid string `json:"rtuMrid" form:"rtuMrid"`
}

type TransmitPointPageDTO struct {
	Page    *int64 `json:"page" form:"page"`
	Rows    *int64 `json:"rows" form:"rows"`
	RtuMrid string `json:"rtuMrid" form:"rtuMrid"` //所属RTU列表,逗号分割
	Keyword string `json:"keyword" form:"keyword"` //关键字（点名称、点前缀模糊查询）
}
