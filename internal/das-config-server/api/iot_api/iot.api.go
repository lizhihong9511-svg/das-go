package iot_api

import "git.utapp.cn/das-go/internal/das-config-server/common"

type ListEdgeEquipmentFilterDTO struct {
	PageNumber       *int64 `json:"pageNumber" form:"pageNumber"`             // 页码
	PageSize         *int64 `json:"pageSize" form:"pageSize"`                 // 每页大小
	SubregionMrid    string `json:"subregionMrid" form:"subregionMrid"`       // 子区域ID
	StationMrid      string `json:"stationMrid" form:"stationMrid"`           // 站点ID
	IsFeeder         *bool  `json:"isFeeder" form:"isFeeder"`                 // 是否线路
	FeederMrid       string `json:"feederMrid" form:"feederMrid"`             // 线路ID
	RadioAreaMrid    string `json:"radioAreaMrid" form:"radioAreaMrid"`       // 无线电区域ID
	EquipmentType    *int64 `json:"equipmentType" form:"equipmentType"`       // 设备类型
	EquipmentSubType *int64 `json:"equipmentSubType" form:"equipmentSubType"` // 设备子类型
	Active           *int64 `json:"active" form:"active"`                     // 是否启用
	DebugState       string `json:"debugState" form:"debugState"`             // 调试状态
	IsBound          *int   `json:"isBound" form:"isBound"`                   // 是否绑定
	SnId             string `json:"snId" form:"snId"`                         // 设备序列号
	Keyword          string `json:"keyword" form:"keyword"`                   // 关键字
	RtuMrid          string `json:"rtuMrid" form:"rtuMrid"`                   // RTU ID
}

type IotEquipmentInfoVO struct {
	TotalCount       int64              `json:"totalCount"`       // 总条数
	IotEquipmentInfo []IotEquipmentInfo `json:"iotEquipmentInfo"` // 设备信息
}

type RenameDTUUnitIntervalNameReqDto struct {
	Mrid      string  `json:"mrid" form:"mrid"`
	Name      *string `json:"name" form:"name"`
	SnId      *string `json:"snId" form:"snId"`
	Esn       *string `json:"esn" form:"esn"`
	IotCardIp *string `json:"iotCardIp" form:"iotCardIp"`
}

// IotEquipmentInfo 物联网设备信息结构体
type IotEquipmentInfo struct {
	Mrid                          string `json:"mrid" form:"mrid"`                                                   // 设备id
	Name                          string `json:"name" form:"name"`                                                   // 设备名称
	RegionMrid                    string `json:"regionMrid" form:"regionMrid"`                                       // 区域mrid
	SubregionMrid                 string `json:"subregionMrid" form:"subregionMrid"`                                 // 设备子区域mrid
	StationMrid                   string `json:"stationMrid" form:"stationMrid"`                                     // 厂站mrid
	StationName                   string `json:"stationName" form:"stationName"`                                     // 厂站名称
	FeederMrid                    string `json:"feederMrid" form:"feederMrid"`                                       // 馈线mrid
	FeederName                    string `json:"feederName" form:"feederName"`                                       // 馈线名称
	Description                   string `json:"description" form:"description"`                                     // 设备详情
	EquipmentClass                *int   `json:"equipmentClass,omitempty" form:"equipmentClass"`                     // 设备类型
	EquipmentClassDescription     string `json:"equipmentClassDescription" form:"equipmentClassDescription"`         // 设备类型名称
	EquipmentType                 *int   `json:"equipmentType,omitempty" form:"equipmentType"`                       // 设备大类
	EquipmentTypeDescription      string `json:"equipmentTypeDescription" form:"equipmentTypeDescription"`           // 设备大类名称
	EquipmentSmallType            *int   `json:"equipmentSmallType,omitempty" form:"equipmentSmallType"`             // 设备小类
	EquipmentSmallTypeDescription string `json:"equipmentSmallTypeDescription" form:"equipmentSmallTypeDescription"` // 设备小类名称
	EquipmentSmallTypeAliasName   string `json:"equipmentSmallTypeAliasName" form:"equipmentSmallTypeAliasName"`     // 设备小类别名
	RtuMrid                       string `json:"rtuMrid" form:"rtuMrid"`                                             // RTUMrid
	DebugState                    string `json:"debugState" form:"debugState"`                                       // 设备调试状态
	SnId                          string `json:"snId" form:"snId"`                                                   // snId
	Active                        *bool  `json:"active,omitempty" form:"active"`                                     // 设备活跃状态
	ActiveDescription             string `json:"activeDescription" form:"activeDescription"`                         // 设备活跃状态中文
	Esn                           string `json:"esn" form:"esn"`                                                     // esn
	Ip                            string `json:"ip" form:"ip"`                                                       // ip
	LastActiveTime                string `json:"lastActiveTime" form:"lastActiveTime"`                               // 上次活跃时间
	Model                         string `json:"model" form:"model"`                                                 // 设备型号
	Manufacturer                  string `json:"manufacturer" form:"manufacturer"`                                   // 生产厂家
	Madein                        string `json:"madein" form:"madein"`                                               // 生产国家
	ProductionNum                 string `json:"productionNum" form:"productionNum"`                                 // 出厂编号
	ProductionDate                string `json:"productionDate" form:"productionDate"`                               // 出厂日期
	VoltageLevelMrid              string `json:"voltageLevelMrid" form:"voltageLevelMrid"`                           // 所属电压等级
	BayMrid                       string `json:"bayMrid" form:"bayMrid"`                                             // 所属间隔
	CreatedAt                     *int64 `json:"createdAt,omitempty" form:"createdAt"`                               // 停运时间
	UpdatedAt                     *int64 `json:"updatedAt,omitempty" form:"updatedAt"`                               // 更新时间
	Master                        string `json:"master" form:"master"`                                               // 主通道
	SuperiorUnitEquipId           string `json:"superiorUnitEquipId" form:"superiorUnitEquipId"`                     // 上级单元设备Mrid
	AssetId                       string `json:"assetId" form:"assetId"`                                             // 资产id
	MainTransformerId             string `json:"mainTransformerId" form:"mainTransformerId"`                         // 主变id
	ConvergenceModel              string `json:"convergenceModel" form:"convergenceModel"`                           // 汇聚模型
	OperationTime                 *int64 `json:"operationTime,omitempty" form:"operationTime"`                       // 投运时间
	DownTime                      *int64 `json:"downTime,omitempty" form:"downTime"`                                 // 停运时间
	CabinetMrid                   string `json:"cabinetMrid" form:"cabinetMrid"`                                     // 所属屏柜
	ProfessionType                *int   `json:"professionType,omitempty" form:"professionType"`                     // 所属业务类型id
	FwCheckFlag                   *bool  `json:"fwCheckFlag,omitempty" form:"fwCheckFlag"`                           // 防误校验标志, 0：不校验,1：校验; 默认为0
	ParentMrid                    string `json:"parentMrid" form:"parentMrid"`                                       // 所属父设备
	SystemType                    *int   `json:"systemType,omitempty" form:"systemType"`                             // 系统类型
	FwMrid                        string `json:"fwMrid" form:"fwMrid"`                                               // 防误点唯一标识
	ParentNode                    string `json:"parentNode" form:"parentNode"`                                       // 父节点（终端）
	AreaMrid                      string `json:"areaMrid" form:"areaMrid"`                                           // 所属责任区唯一标识
	VoltageBaseMrid               *int   `json:"voltageBaseMrid,omitempty" form:"voltageBaseMrid"`                   // 基准电压
	PowerAreaMrid                 string `json:"powerAreaMrid" form:"powerAreaMrid"`                                 // 所属供区
	PowerGridMrid                 string `json:"powerGridMrid" form:"powerGridMrid"`                                 // 所属网格
	PowerGridUnitMrid             string `json:"powerGridUnitMrid" form:"powerGridUnitMrid"`                         // 所属网格单元
	RadioAreaMrid                 string `json:"radioAreaMrid" form:"radioAreaMrid"`                                 // 所属台区
	RadioAreaName                 string `json:"radioAreaName" form:"radioAreaName"`                                 // 所属台区名称
	ElectricityUserMrid           string `json:"electricityUserMrid" form:"electricityUserMrid"`                     // 所属用户
	OperationStatus               *int   `json:"operationStatus,omitempty" form:"operationStatus"`                   // 投运状态
	RtuType                       string `json:"rtuType" form:"rtuType"`                                             // RTU类型
	ParentEquipmentType           *int   `json:"parentEquipmentType,omitempty" form:"parentEquipmentType"`           // 父设备类型
	RegionalAffiliation           string `json:"regionalAffiliation" form:"regionalAffiliation"`                     // 所属区域(一三区)
	PositionX                     string `json:"positionX" form:"positionX"`                                         // 通讯方式
}

type IotEquipmentVO struct {
	Mrid                          string `json:"mrid" form:"mrid"`                                                   // 设备id
	Name                          string `json:"name" form:"name"`                                                   // 设备名称
	RegionMrid                    string `json:"regionMrid" form:"regionMrid"`                                       // 区域mrid
	SubregionMrid                 string `json:"subregionMrid" form:"subregionMrid"`                                 // 设备子区域mrid
	StationMrid                   string `json:"stationMrid" form:"stationMrid"`                                     // 厂站mrid
	StationName                   string `json:"stationName" form:"stationName"`                                     // 厂站名称
	FeederMrid                    string `json:"feederMrid" form:"feederMrid"`                                       // 馈线mrid
	FeederName                    string `json:"feederName" form:"feederName"`                                       // 馈线名称
	Description                   string `json:"description" form:"description"`                                     // 设备详情
	EquipmentClass                *int   `json:"equipmentClass,omitempty" form:"equipmentClass"`                     // 设备类型
	EquipmentClassDescription     string `json:"equipmentClassDescription" form:"equipmentClassDescription"`         // 设备类型名称
	EquipmentType                 *int   `json:"equipmentType,omitempty" form:"equipmentType"`                       // 设备大类
	EquipmentTypeDescription      string `json:"equipmentTypeDescription" form:"equipmentTypeDescription"`           // 设备大类名称
	EquipmentSmallType            *int   `json:"equipmentSmallType,omitempty" form:"equipmentSmallType"`             // 设备小类
	EquipmentSmallTypeDescription string `json:"equipmentSmallTypeDescription" form:"equipmentSmallTypeDescription"` // 设备小类名称
	EquipmentSmallTypeAliasName   string `json:"equipmentSmallTypeAliasName" form:"equipmentSmallTypeAliasName"`     // 设备小类别名
	RtuMrid                       string `json:"rtuMrid" form:"rtuMrid"`                                             // RTUMrid
	DebugState                    string `json:"debugState" form:"debugState"`                                       // 设备调试状态
	SnId                          string `json:"snId" form:"snId"`                                                   // snId
	Active                        *bool  `json:"active,omitempty" form:"active"`                                     // 设备活跃状态
	ActiveDescription             string `json:"activeDescription" form:"activeDescription"`                         // 设备活跃状态中文
	Esn                           string `json:"esn" form:"esn"`                                                     // esn
	Ip                            string `json:"ip" form:"ip"`                                                       // ip
	IotCardIp                     string `json:"iotCardIp" form:"iotCardIp"`                                         // iot卡ip
	LastActiveTime                string `json:"lastActiveTime" form:"lastActiveTime"`                               // 上次活跃时间
	Model                         string `json:"model" form:"model"`                                                 // 设备型号
	Manufacturer                  string `json:"manufacturer" form:"manufacturer"`                                   // 生产厂家
	Madein                        string `json:"madein" form:"madein"`                                               // 生产国家
	ProductionNum                 string `json:"productionNum" form:"productionNum"`                                 // 出厂编号
	ProductionDate                string `json:"productionDate" form:"productionDate"`                               // 出厂日期
	VoltageLevelMrid              string `json:"voltageLevelMrid" form:"voltageLevelMrid"`                           // 所属电压等级
	BayMrid                       string `json:"bayMrid" form:"bayMrid"`                                             // 所属间隔
	CreatedAt                     *int64 `json:"createdAt,omitempty" form:"createdAt"`                               // 停运时间
	UpdatedAt                     *int64 `json:"updatedAt,omitempty" form:"updatedAt"`                               // 更新时间
	Master                        string `json:"master" form:"master"`                                               // 主通道
	SuperiorUnitEquipId           string `json:"superiorUnitEquipId" form:"superiorUnitEquipId"`                     // 上级单元设备Mrid
	AssetId                       string `json:"assetId" form:"assetId"`                                             // 资产id
	MainTransformerId             string `json:"mainTransformerId" form:"mainTransformerId"`                         // 主变id
	ConvergenceModel              string `json:"convergenceModel" form:"convergenceModel"`                           // 汇聚模型
	OperationTime                 *int64 `json:"operationTime,omitempty" form:"operationTime"`                       // 投运时间
	DownTime                      *int64 `json:"downTime,omitempty" form:"downTime"`                                 // 停运时间
	CabinetMrid                   string `json:"cabinetMrid" form:"cabinetMrid"`                                     // 所属屏柜
	ProfessionType                *int   `json:"professionType,omitempty" form:"professionType"`                     // 所属业务类型id
	FwCheckFlag                   *bool  `json:"fwCheckFlag,omitempty" form:"fwCheckFlag"`                           // 防误校验标志, 0：不校验,1：校验; 默认为0
	ParentMrid                    string `json:"parentMrid" form:"parentMrid"`                                       // 所属父设备
	SystemType                    *int   `json:"systemType,omitempty" form:"systemType"`                             // 系统类型
	FwMrid                        string `json:"fwMrid" form:"fwMrid"`                                               // 防误点唯一标识
	ParentNode                    string `json:"parentNode" form:"parentNode"`                                       // 父节点（终端）
	AreaMrid                      string `json:"areaMrid" form:"areaMrid"`                                           // 所属责任区唯一标识
	VoltageBaseMrid               *int   `json:"voltageBaseMrid,omitempty" form:"voltageBaseMrid"`                   // 基准电压
	PowerAreaMrid                 string `json:"powerAreaMrid" form:"powerAreaMrid"`                                 // 所属供区
	PowerGridMrid                 string `json:"powerGridMrid" form:"powerGridMrid"`                                 // 所属网格
	PowerGridUnitMrid             string `json:"powerGridUnitMrid" form:"powerGridUnitMrid"`                         // 所属网格单元
	RadioAreaMrid                 string `json:"radioAreaMrid" form:"radioAreaMrid"`                                 // 所属台区
	RadioAreaName                 string `json:"radioAreaName" form:"radioAreaName"`                                 // 所属台区名称
	ElectricityUserMrid           string `json:"electricityUserMrid" form:"electricityUserMrid"`                     // 所属用户
	OperationStatus               *int   `json:"operationStatus,omitempty" form:"operationStatus"`                   // 投运状态
	RtuType                       string `json:"rtuType" form:"rtuType"`                                             // RTU类型
	ParentEquipmentType           *int   `json:"parentEquipmentType,omitempty" form:"parentEquipmentType"`           // 父设备类型
	RegionalAffiliation           string `json:"regionalAffiliation" form:"regionalAffiliation"`                     // 所属区域(一三区)
	PositionX                     string `json:"positionX" form:"positionX"`                                         // 通讯方式
}

type IotEquipmentConfigVO struct {
	Object                        string `json:"object,omitempty" form:"object"`                                               // 对象
	KeyRules                      string `json:"keyRules,omitempty" form:"keyRules"`                                           // 密钥规则
	GetUrl                        string `json:"getUrl,omitempty" form:"getUrl"`                                               // 获取地址
	GatewayId                     string `json:"gatewayId,omitempty" form:"gatewayId"`                                         // 网关id
	HostIp                        string `json:"hostIp,omitempty" form:"hostIp"`                                               // 主机ip
	HostPort                      *int   `json:"hostPort,omitempty" form:"hostPort"`                                           // 主机端口
	ClientId                      string `json:"clientId,omitempty" form:"clientId"`                                           // 客户端id
	Username                      string `json:"username,omitempty" form:"username"`                                           // 用户名
	Password                      string `json:"password,omitempty" form:"password"`                                           // 密码
	IotHostIp                     string `json:"iotHostIp,omitempty" form:"iotHostIp"`                                         // iot主机ip
	IotHostPort                   *int   `json:"iotHostPort,omitempty" form:"iotHostPort"`                                     // iot主机端口
	IotUsername                   string `json:"iotUsername,omitempty" form:"iotUsername"`                                     // iot用户名
	IotPassword                   string `json:"iotPassword,omitempty" form:"iotPassword"`                                     // iot密码
	IotMqttManagementChannelState *int   `json:"iotMqttManagementChannelState,omitempty" form:"iotMqttManagementChannelState"` // iot mqtt管理通道状态
	ApplyEncryptQrcode            *bool  `json:"applyEncryptQrcode,omitempty" form:"applyEncryptQrcode"`                       // 是否应用加密二维码
	LocalPort                     *int   `json:"localPort,omitempty" form:"localPort"`                                         // 本地端口
	Plaintext                     string `json:"plaintext,omitempty" form:"plaintext"`                                         // 明文
	Ciphertext                    string `json:"ciphertext,omitempty" form:"ciphertext"`                                       // 密文
}

type IotFeederStaticVO struct {
	ScuPlanNum       int64 `json:"scuPlanNum" form:"scuPlanNum"`             //scu计划安装数
	FtuPlanNum       int64 `json:"ftuPlanNum" form:"ftuPlanNum"`             //ftu计划安装数
	DtuPlanNum       int64 `json:"dtuPlanNum" form:"dtuPlanNum"`             //dtu计划安装数
	Qy1683Num        int64 `json:"qy1683Num" form:"qy1683Num"`               //控制终端计划安装数
	ScuOnlineNum     int64 `json:"scuOnlineNum" form:"scuOnlineNum"`         //scu在线数
	FtuOnlineNum     int64 `json:"ftuOnlineNum" form:"ftuOnlineNum"`         //ftu在线数
	DtuOnlineNum     int64 `json:"dtuOnlineNum" form:"dtuOnlineNum"`         //dtu在线数
	ScuOfflineNum    int64 `json:"scuOfflineNum" form:"scuOfflineNum"`       //scu离线数
	FtuOfflineNum    int64 `json:"ftuOfflineNum" form:"ftuOfflineNum"`       //ftu离线数
	DtuOfflineNum    int64 `json:"dtuOfflineNum" form:"dtuOfflineNum"`       //dtu离线数
	Qy1683OnlineNum  int64 `json:"qy1683OnlineNum" form:"qy1683OnlineNum"`   //控制终端在线数
	Qy1683OfflineNum int64 `json:"qy1683OfflineNum" form:"qy1683OfflineNum"` //控制终端离线数
}

type UpdateEquipmentObjectModelLedgerDTO struct {
	EquipmentMrid        string             `json:"equipmentMrid" form:"equipmentMrid"`
	JurisdictionalUnit   string             `json:"JurisdictionalUnit,optional"`   // 管辖单位
	ChipManufacturerName string             `json:"ChipManufacturerName,optional"` // 主板厂家
	ManufactureDate      string             `json:"ManufactureDate,optional"`      // 出厂日期
	ObjectModelLedger    []*common.ModelXML `json:"objectModelLedger" form:"objectModelLedger"`
}

type IotI6183nfo struct {
	Mrid               string `json:"mrid" form:"mrid"`                             //终端编号
	Name               string `json:"name" form:"name"`                             //终端名称
	Active             int32  `json:"active" form:"active"`                         //激活状态
	DebugState         string `json:"debugState" form:"debugState"`                 //调试状态
	DebugTime          int64  `json:"debugTime" form:"debugTime"`                   //调试时间
	ControlTerminalNum int64  `json:"controlTerminalNum" form:"controlTerminalNum"` //6183数量
}

type IotTerminalEquipments struct {
	TotalCount   int64             `json:"totalCount" form:"totalCount"`     //总数
	Items        []*IotEquipmentVO `json:"items" form:"items"`               //设备列表
	OnlineCount  int64             `json:"onlineCount" form:"onlineCount"`   //在线数
	OfflineCount int64             `json:"offlineCount" form:"offlineCount"` //离线数
}

type IotEquipmentPropertiesVO struct {
	Mrid           string `json:"mrid" form:"mrid"`                     // 点mrid
	NameCn         string `json:"nameCn" form:"nameCn"`                 // 中文名
	NameEn         string `json:"nameEn" form:"nameEn"`                 // 英文名
	LatestValue    string `json:"latestValue" form:"latestValue"`       // 最新值
	Unit           string `json:"unit" form:"unit"`                     // 单位
	UpdateTs       int64  `json:"updateTs" form:"updateTs"`             // 更新时间
	FirstTag       string `json:"firstTag" form:"firstTag"`             // 第一个标签
	SecondTag      string `json:"secondTag" form:"secondTag"`           // 第二个标签
	GroupTag       string `json:"groupTag" form:"groupTag"`             // 组标签
	RemotePulseTag string `json:"remotePulseTag" form:"remotePulseTag"` // 增强标识
}

type FeederInstallPlanDTO struct {
	Index         *int64 `json:"index" form:"index"`
	Limit         *int64 `json:"limit" form:"limit"`
	Keyword       string `json:"keyword" form:"keyword"`
	OrderBy       string `json:"orderBy" form:"orderBy"`
	Ordering      string `json:"ordering" form:"ordering"`
	SubRegionMrid string `json:"subRegionMrid" form:"subRegionMrid"`
}

type UpdateFeederLineInstallationPlanRequest struct {
	FeederLineMrid string `json:"feederLineMrid" form:"feederLineMrid"`
	ScuCnt         *int64 `json:"scuCnt" form:"scuCnt"`
	FtuCnt         *int64 `json:"ftuCnt" form:"ftuCnt"`
	DtuCnt         *int64 `json:"dtuCnt" form:"dtuCnt"`
	Qy1683Cnt      *int64 `json:"qy1683Cnt" form:"qy1683Cnt"`
}
type FeederInstallPlanPageVO struct {
	Current int64                  `json:"current" form:"current"`
	Size    int64                  `json:"size" form:"size"`
	Total   int64                  `json:"total" form:"total"`
	Records []*FeederInstallPlanVO `json:"records" form:"records"`
}

type FeederInstallPlanVO struct {
	Id             int64  `json:"id" form:"id"`
	FeederLineMrid string `json:"feederLineMrid" form:"feederLineMrid"`
	FeederLineName string `json:"feederLineName" form:"feederLineName"`
	ScuCnt         int64  `json:"scuCnt" form:"scuCnt"`
	FtuCnt         int64  `json:"ftuCnt" form:"ftuCnt"`
	DtuCnt         int64  `json:"dtuCnt" form:"dtuCnt"`
	Qy1683Cnt      int64  `json:"qy1683Cnt" form:"qy1683Cnt"`
}

type CreateEquipmentReportRequest struct {
	EquipmentMrid string      `json:"equipmentMrid" form:"equipmentMrid"` //设备mrid
	Content       interface{} `json:"content" form:"content"`             //内容
}
