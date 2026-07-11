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

type ChannelExcelVo struct {
	Mrid          string `json:"mrid" form:"mrid"`                   //通道唯一编号
	Name          string `json:"name" form:"name"`                   //通道名称
	Des           string `json:"des" form:"des"`                     //通道描述
	Type          string `json:"type" form:"type"`                   //通道类型
	TypeName      string `json:"typeName" form:"typeName"`           //通道类型名称
	NodeMrid      string `json:"nodeMrid" form:"nodeMrid"`           //节点唯一编号
	NodeName      string `json:"nodeName" form:"nodeName"`           //节点名称
	LocalIp       string `json:"localIp" form:"localIp"`             //本地IP
	LocalPort     int    `json:"localPort" form:"localPort"`         //本地端口
	RemoteIp      string `json:"remoteIp" form:"remoteIp"`           //远程IP
	RemotePort    int    `json:"remotePort" form:"remotePort"`       //远程端口
	ComParam      string `json:"comParam" form:"comParam"`           //通信参数
	ProtocolId    int    `json:"protocolId" form:"protocolId"`       //协议ID
	ProtocolName  string `json:"protocolName" form:"protocolName"`   //协议名称
	ProtocolParam string `json:"protocolParam" form:"protocolParam"` //协议参数
	UseFlag       int    `json:"useFlag" form:"useFlag"`             //使用标志
	Extend        string `json:"extend" form:"extend"`               //扩展字段
}

type ChannelPageVo struct {
	Mrid          string `json:"mrid" form:"mrid"`                   //通道唯一编号
	Name          string `json:"name" form:"name"`                   //通道名称
	Description   string `json:"description" form:"description"`     //通道描述
	Type          int    `json:"type" form:"type"`                   //通道类型
	TypeName      string `json:"typeName" form:"typeName"`           //通道类型名称
	NodeMrid      string `json:"nodeMrid" form:"nodeMrid"`           //节点唯一编号
	NodeName      string `json:"nodeName" form:"nodeName"`           //节点名称
	LocalIp       string `json:"localIp" form:"localIp"`             //本地IP
	LocalPort     int    `json:"localPort" form:"localPort"`         //本地端口
	RemoteIp      string `json:"remoteIp" form:"remoteIp"`           //远程IP
	RemotePort    int    `json:"remotePort" form:"remotePort"`       //远程端口
	ComParam      string `json:"comParam" form:"comParam"`           //通信参数
	ProtocolId    int    `json:"protocolId" form:"protocolId"`       //协议ID
	ProtocolName  string `json:"protocolName" form:"protocolName"`   //协议名称
	ProtocolParam string `json:"protocolParam" form:"protocolParam"` //协议参数
	UseFlag       int    `json:"useFlag" form:"useFlag"`             //使用标志
	Extend        string `json:"extend" form:"extend"`               //扩展字段
	WlglFlag      int    `json:"wlglFlag" form:"wlglFlag"`           //是否正反向隔离：0-否定；1-正反向隔离
}

type AcqOnlineVO struct {
	CchId            string `json:"cchId" form:"cchId"`                       // 通道的id
	CchName          string `json:"cchName" form:"cchName"`                   // 通道名称
	RtuId            string `json:"rtuId" form:"rtuId"`                       // rtu的id
	RtuName          string `json:"rtuName" form:"rtuName"`                   // 所属RTU
	MasterFlag       *int   `json:"masterFlag" form:"masterFlag"`             // 通道类型
	RemoteIp         string `json:"remoteIp" form:"remoteIp"`                 // ip
	RemotePort       *int   `json:"remotePort" form:"remotePort"`             // 端口
	Status           *int   `json:"status" form:"status"`                     // 状态
	StatusName       string `json:"statusName" form:"statusName"`             // 状态名称
	RtuStatus        *int   `json:"rtuStatus" form:"rtuStatus"`               // RTU链路状态
	RtuStatusName    string `json:"rtuStatusName" form:"rtuStatusName"`       // RTU链路状态名称
	RecentLinkTime   string `json:"recentLinkTime" form:"recentLinkTime"`     // 上线时间
	RecentUnlinkTime string `json:"recentUnlinkTime" form:"recentUnlinkTime"` // 离线时间
	ConnectTimes     *int64 `json:"connectTimes" form:"connectTimes"`         // 连接次数
	NodeName         string `json:"nodeName" form:"nodeName"`                 // 节点名称
	NodeMrid         string `json:"nodeMrid" form:"nodeMrid"`                 // 节点id
	SubregionMrid    string `json:"subregionMrid" form:"subregionMrid"`       // 所属子区域id
	SubregionName    string `json:"subregionName" form:"subregionName"`
}

type PointCountVo struct {
	AcqYxNum       int64 `json:"acqYxNum"`
	AcqYcNum       int64 `json:"acqYcNum"`
	AcqYkNum       int64 `json:"acqYkNum"`
	AcqDdNum       int64 `json:"acqDdNum"`
	AcqSetNum      int64 `json:"acqSetNum"`
	AcqFwNum       int64 `json:"acqFwNum"`
	TransmitYxNum  int64 `json:"transmitYxNum"`
	TransmitYcNum  int64 `json:"transmitYcNum"`
	TransmitYkNum  int64 `json:"transmitYkNum"`
	TransmitDdNum  int64 `json:"transmitDdNum"`
	TransmitSetNum int64 `json:"transmitSetNum"`
	TransmitFwNum  int64 `json:"transmitFwNum"`
}

type PointPageVo struct {
	Mrid        string `json:"mrid" form:"mrid"`
	RtuMrid     string `json:"rtuMrid" form:"rtuMrid"`
	PointNo     int32  `json:"pointNo" form:"pointNo"`
	RtuName     string `json:"rtuName" form:"rtuName"`
	RtuDesc     string `json:"rtuDesc" form:"rtuDesc"`
	CollectName string `json:"collectName" form:"collectName"`
	CollectDesc string `json:"collectDesc" form:"collectDesc"`
	Prefix      string `json:"prefix" form:"prefix"`
}

type TransmitExportVo struct {
	Mrid        string `json:"mrid" form:"mrid"`
	RtuMrid     string `json:"rtuMrid" form:"rtuMrid"`
	PointNo     int32  `json:"pointNo" form:"pointNo"`
	PointPrefix string `json:"pointPrefix" form:"pointPrefix"`
	PointName   string `json:"pointName" form:"pointName"`
}
