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
