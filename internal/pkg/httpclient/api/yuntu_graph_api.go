package api

import (
	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
)

// DrawBatchReq 绘图批处理参数
type DrawBatchReq struct {
	DrawType enums.DrawTypeEnum `json:"drawType"`
	// 绘图算法:
	// 馈线: bond-单线图(鱼骨); s_bond-单线图(S型); downbond-单线图(S型-详图); halfdrawbond-单线图(S型-缩略)
	// 台区: compress_tree-树形
	// 变电站: cim_substation-变电站
	// 联络图: cim_feeder_interconnection-联络图
	// 系统图: cim_feeder_interconnection_system-系统图
	AlgorithmType string `json:"algorithmType"`
	// 绘图算法配置
	// 布局格式: S_MAX_WIDTH: 1280.0F, 1000.0F, 1920.0F
	// MERGE_COMBINE_SWITCH: 合并控制开关, false-合并, true-不合并
	// DIVIDE_COMPOSITE_SWITCH: 拆分组合开关
	AlgorithmConfig map[string]interface{} `json:"algorithmConfig"`
	// 测量信息
	MeasurementConfigs []*MeasurementConfigArgs `json:"measurementConfigs"`
	// 模型文件
	ModelFiles []*ModelFile `json:"modelFiles"`
	// 是否入库(存入到数据库)
	Record bool `json:"record"`
	// 是否要返回源文件
	ReturnSrc bool `json:"returnSrc"`
	// 是否要返回output(usf文件流)
	ReturnOutput bool `json:"returnOutput"`
	// 是否要返回svg
	ReturnSvg bool `json:"returnSvg"`
	// 是否要返回cim
	ReturnCim bool `json:"returnCim"`
	// 是否要验证Usf文件
	VerifyUsf bool `json:"verifyUsf"`
}

// MeasurementConfigArgs 测量配置参数
type MeasurementConfigArgs struct {
	// 需要设置量测的设备Psr类型
	TargetPsrType string `json:"targetPsrType"`
	// 需要设置量测的设备的Psr名称
	TargetPsrName string `json:"targetPsrName"`
	// 设备CIM ID
	TargetCimId string `json:"targetCimId"`
	// 量测配置列表
	ConfigItems []*ConfigItem `json:"configItems"`
}

// ConfigItem 量测配置项
type ConfigItem struct {
	// 量测编号：TotW、A_phsA等
	MeasurementCode string `json:"measurementCode"`
	// 量测名称
	MeasurementName string `json:"measurementName"`
	// 量测单位
	MeasurementUnit string `json:"measurementUnit"`
	// 量测标签：P、Q、I等，显示在量测前缀
	MeasurementLabel string `json:"measurementLabel"`
	// 量测子类型
	MeasurementType string `json:"measurementType"`
	// 量测子类型名称
	MeasurementTypeName string `json:"measurementTypeName"`
	// 量测分组：YX、YC
	MeasurementTypeGroup string `json:"measurementTypeGroup"`
	// 默认值
	DefaultValue *float64 `json:"defaultValue"`
	// 小数位数
	DecDigital *int `json:"decDigital"`
	// 子类型id
	SubTypeId string `json:"subTypeId"`
}

// ModelFile 模型文件
type ModelFile struct {
	// 文件名称
	FileName string `json:"fileName"`
	// 文件内容,GZIP压缩后的Base64字符串
	FileContent string `json:"fileContent"`
	// svg文件内容,GZIP压缩后的Base64字符串
	SvgFileContent string `json:"svgFileContent"`
	// psrId
	PsrId string `json:"psrId"`
	// 台区图成图用：传入台区变压器上一级的开关信息
	ParentLowVoltageAreasBreakerInfo map[string]interface{} `json:"parentLowVoltageAreasBreakerInfo"`
	// 台区成图用：传入台区变压器ID
	LowVoltageAreasPowerTransformId string `json:"lowVoltageAreasPowerTransformId"`
	// 台区成图用：传入台区变压器名称
	LowVoltageAreasPowerTransformName string `json:"lowVoltageAreasPowerTransformName"`
	// 台区成图用：传入台区变压器容量
	LowVoltageAreasPowerTransformCapacity string `json:"lowVoltageAreasPowerTransformCapacity"`
	// 台区成图用：馈线名
	LowVoltageAreasFeederName string `json:"lowVoltageAreasFeederName"`
	// CIM ID兼容 Map，兼容旧系统,Key=模型的CIM ID Value=旧系统的ID
	CimIdCompatMap map[string]string `json:"cimIdCompatMap"`
	// 用户数据类型,如果是excel,传入xlsx或者xls
	UserInfoDataType string `json:"userInfoDataType"`
	// 用户数据,base64后
	UserInfoData string `json:"userInfoData"`
	// 用户数据，存在userInfoConfigs,优先读取userInfoConfigs,不存在则使用userInfoData解析数据
	UserInfoConfigs []*GraphicsUserInfoConfigs `json:"userInfoConfigs"`
	// 二次设备信息
	NewEnergyInfoConfigs []*NewEnergyInfoConfigs `json:"newEnergyInfoConfigs"`
	// 额外设备信息
	EquipmentConfigs []*EquipmentConfigs `json:"equipmentConfigs"`
	// 馈线台区json参数
	LowVoltageAreasInfo *LowVoltageAreasInfo `json:"lowVoltageAreasInfo"`
}

// GraphicsUserInfoConfigs 图形用户信息配置
type GraphicsUserInfoConfigs struct {
	// 接入点ID
	PsrId string `json:"psrId"`
	// 接入点名称
	PsrName string `json:"psrName"`
	// 设备类型
	PsrType string `json:"psrType"`
	// lowVoltageAreasId
	LowVoltageAreasId string `json:"lowVoltageAreasId"`
	// 是否虚拟一个用户接入点
	IsVirtConsumer *bool `json:"isVirtConsumer"`
	// 虚拟接入点的信息
	VirConsumerInfo *VirConsumerInfo `json:"virConsumerInfo"`
	// 用户类型
	UserGroups []*UserGroup `json:"userGroups"`
}

// UserGroup 用户组
type UserGroup struct {
	// 用户类型ID
	UserTypeId string `json:"userTypeId"`
	// 用户类型名称
	UserTypeName string `json:"userTypeName"`
	// 用户
	Users []*User `json:"users"`
}

// User 用户信息
type User struct {
	// 用户ID
	Mrid string `json:"mrid"`
	// 用户名称
	Name string `json:"name"`
	// 所属表箱
	Box string `json:"box"`
	// 用户地址
	PowerAddress string `json:"powerAddress"`
	// 用户级别
	Grade string `json:"grade"`
}

// VirConsumerInfo 虚拟接入点信息
type VirConsumerInfo struct {
	// ID
	VirConsumerId string `json:"virConsumerId"`
	// 名称
	VirConsumerName string `json:"virConsumerName"`
}

// NewEnergyInfoConfigs 二次设备信息配置
type NewEnergyInfoConfigs struct {
	// 用户Id
	UserId string `json:"userId"`
	// 用户名
	UserName string `json:"userName"`
	// 接入点ID
	PsrId string `json:"psrId"`
	// 接入点名称
	PsrName string `json:"psrName"`
	// 设备类型
	PsrType string `json:"psrType"`
	// 二次设备类型
	NewEnergyGroups []*NewEnergyGroup `json:"newEnergyGroups"`
}

// NewEnergyGroup 二次设备组
type NewEnergyGroup struct {
	// 二次设备类型ID
	NewEnergyTypeId string `json:"newEnergyTypeId"`
	// 二次设备类型名称
	NewEnergyTypeName string `json:"newEnergyTypeName"`
	// 设备
	NewEnergys []*NewEnergy `json:"newEnergys"`
}

// NewEnergy 二次设备
type NewEnergy struct {
	// 二次设备ID
	Mrid string `json:"mrid"`
	// 二次设备名称
	Name             string `json:"name"`
	ChargingGunCount int    `json:"chargingGunCount"`
	// 子设备类型(用于区分不同地区，调用不同逻辑)
	NewEnergySubType int `json:"newEnergySubType"`
	// 子设备信息列表
	NewEnergySubInfos []*ChargingGunInfo `json:"newEnergySubInfos"`
}

// ChargingGunInfo 充电枪信息
type ChargingGunInfo struct {
	// ID
	Mrid string `json:"mrid"`
	// 名称
	Name string `json:"name"`
}

// EquipmentConfigs 设备配置
type EquipmentConfigs struct {
	// 设备Id
	Mrid string `json:"mrid"`
	// 设备类型名
	ShapeName string `json:"shapeName"`
	// 父节点设备id
	ParentMrid string `json:"parentMrid"`
	// 设备名称
	PointName string `json:"pointName"`
	// 电压等级
	Voltage string `json:"voltage"`
}

// LowVoltageAreasInfo 台区信息
type LowVoltageAreasInfo struct {
	//EquipmentContainer []*EquipmentContainer `json:"equipmentContainer"`
	//BaseVoltage        []*BaseVoltage        `json:"baseVoltage"`
	//Equipment          []*Equipment          `json:"equipment"`
	// 所属变压器id
	BelongToPowerTransformer string `json:"belongToPowerTransformer"`
	// 所属变压器名称
	BelongToPowerTransformerName string `json:"belongToPowerTransformerName"`
	// 所属变压器类型
	BelongToPowerTransformerType string `json:"belongToPowerTransformerType"`
	// 台区id
	LowVoltageAreaId string `json:"lowVoltageAreaId"`
	// 存量变压器id
	CompatId string `json:"compatId"`
	// 变压器上面的断路器信息
	BreakerInfoMap map[string]string `json:"breakerInfoMap"`
}

// LowVoltageAreaUserInfo 低压台区用户信息
type LowVoltageAreaUserInfo struct {
	// 用户ID
	PsrId string `json:"psrId"`
	// 用户名称
	PsrName string `json:"psrName"`
	// 用户类型
	PsrType string `json:"psrType"`
	// 用户ID列表
	UserIds []string `json:"userIds"`
}

// EquipmentContainer 设备容器
type EquipmentContainer struct {
	// 名称
	Name string `json:"name"`
	// ID
	Id string `json:"id"`
	// 设备类型
	PsrType string `json:"psrType"`
	// 变电站ID
	SubstationId string `json:"substationId"`
	// 正常供电馈线
	NormalEnergizingFeeder string `json:"normalEnergizingFeeder"`
	// 是否当前馈线
	IsCurrentFeeder *bool `json:"isCurrentFeeder"`
	// 基准电压
	BaseVoltage string `json:"baseVoltage"`
	// 标签
	Tag string `json:"tag"`
	// 父节点ID
	ParentId string `json:"parentId"`
}

// BaseVoltage 基准电压
type BaseVoltage struct {
	// ID
	Id string `json:"id"`
	// 值
	Value string `json:"value"`
}

// Equipment 设备
type Equipment struct {
	// ID
	Id string `json:"id"`
	// 父节点ID
	ParentId string `json:"parentId"`
	// 名称
	Name string `json:"name"`
	// 标签
	Tag string `json:"tag"`
	// 设备容器ID
	EquipmentContainerId string `json:"equipmentContainerId"`
	// 正常供电馈线
	NormalEnergizingFeeder string `json:"normalEnergizingFeeder"`
	// 设备类型
	PsrType string `json:"psrType"`
	// 电压等级
	VoltageLevel string `json:"voltageLevel"`
	// 基准电压
	BaseVoltage string `json:"baseVoltage"`
	// 馈线ID
	FeederId string `json:"feederId"`
	// 变电站ID
	SubstationId string `json:"substationId"`
	// 台区ID
	LowVoltageAreasId string `json:"lowVoltageAreasId"`
	// 变压器ID
	PowerTransformerId string `json:"powerTransformerId"`
	// 属性
	Attribute *Attribute `json:"attribute"`
	// 扩展属性
	ExtendAttribute []map[string]interface{} `json:"extendAttribute"`
}

// Attribute 属性
type Attribute struct {
	// 额定容量
	RatedMVA string `json:"ratedMVA"`
	// 是否打开
	Open *bool `json:"open"`
	// 是否正常打开
	NormalOpen *bool `json:"normalOpen"`
}

// DrawBatchResp 成图记录
type DrawBatchResp struct {
	// ID
	Id int64 `json:"id"`
	// 源文件名
	SrcName string `json:"srcName"`
	// 绘图方式：FEEDER=馈线  LOWVOLTAGEAREAS=台区  SUBSTATION=变电站 SYSTEM=系统图  TIE=联络图
	DrawType enums.DrawTypeEnum `json:"drawType"`
	// 源文件类型
	SrcType string `json:"srcType"`
	// 绘图时间(Unix时间戳)
	DrawTime int64 `json:"drawTime"`
	// 绘图算法
	AlgorithmType string `json:"algorithmType"`
	// 文件psrId
	PsrId string `json:"psrId"`
	// 算法配置参数
	AlgorithmConfigs string `json:"algorithmConfigs"`
	//
	SrcSuffix string `json:"srcSuffix"`
	// 子图的相关联的主图psrId
	PpsrId string `json:"ppsrId"`
	// 地理位置id
	GeographicalId string `json:"geographicalId"`
	// 地理位置名称
	GeographicalName string `json:"geographicalName"`
	// 子地理位置id
	SubGeographicalId string `json:"subGeographicalId"`
	// 子地理位置名称
	SubGeographicalName string `json:"subGeographicalName"`
	// usf文件，需先经过base64 decode,再经过Unzip
	Output string `json:"output"`
	// SVG文件，需先经过base64 decode,再经过Unzip
	SvgGzipBase64 string `json:"svgGzipBase64"`
	// 源文件
	Src string `json:"src"`
	// cim文件，需先经过base64 decode,再经过Unzip
	CimGzipBase64 string `json:"cimGzipBase64"`
	// 错误信息
	Message string `json:"message"`
	// 图形验证信息
	VerifyMessage []*VerifyMsg `json:"verifyMessage"`
}

// VerifyMsg 验证消息
type VerifyMsg struct {
	// 设备分类
	DeviceType string `json:"deviceType"`
	// 设备psrType
	PsrType string `json:"psrType"`
	// 设备id
	DeviceId string `json:"deviceId"`
	// 设备名称
	DeviceName string `json:"deviceName"`
	// 错误类型
	ErrType string `json:"errType"`
	// 错误信息
	ErrMsg string `json:"errMsg"`
}

// RebindAnalogsDTO 重新绑定模拟量请求
// @Description 重新绑定模拟量到USF的请求参数
type RebindAnalogsDTO struct {
	// 测量信息
	// @Description 测量信息列表
	MeasurementConfigs []*MeasurementConfigArgs `json:"measurementConfigs"`
	// usf文件 先压缩再base64
	// @Description USF文件内容（先压缩再base64编码）
	Usf string `json:"usf"`
	// 是否要获取svg文件
	// @Description 是否要获取svg文件
	GetSvg bool `json:"getSvg"`
	// 是否重置字体
	// @Description 是否重置字体
	RefreshFontSize bool `json:"refreshFontSize"`
}

// RebindAnalogsVO 重新绑定遥测响应
type RebindAnalogsVO struct {
	// usf 先压缩再base64后的字符串
	Usf string `json:"usf"`
	// svg 先压缩再base64后的字符串
	Svg string `json:"svg"`
}

// DrawLowVoltageAreas 低压台区绘图参数
// @Description 低压台区自动成图请求参数
type DrawLowVoltageAreas struct {
	// 模型文件
	// @Description 模型文件（包含CIM和USF）
	ModelFile *ModelFileWithUSF `json:"modelFile"`
	// 配置信息
	// @Description 配置信息
	Configs map[string]interface{} `json:"configs"`
	// 量测信息
	// @Description 量测信息列表
	MeasurementConfigs []*MeasurementConfigArgs `json:"measurementConfigs"`
	// 错误信息
	// @Description 错误信息
	ErrorMsg string `json:"errorMsg"`
}

// ModelFileWithUSF 带USF的模型文件
// @Description 包含USF文件内容的模型文件
type ModelFileWithUSF struct {
	ModelFile
	// 原usf文件内容,GZIP压缩后的Base64字符串
	// @Description USF文件内容（GZIP压缩后的Base64字符串）
	UsfContent string `json:"usfContent"`
}

// DrawLowVoltageAreasVO 低压台区绘图响应
// @Description 低压台区自动成图返回结果
type DrawLowVoltageAreasVO struct {
	// 文件名
	// @Description 文件名
	FileName string `json:"fileName"`
	// usf文件，需先经过base64 decode,再经过Unzip
	// @Description USF文件内容（Base64编码+Gzip压缩）
	Output string `json:"output"`
	// SVG文件，需先经过base64 decode,再经过Unzip
	// @Description SVG文件内容（Base64编码+Gzip压缩）
	SvgGzipBase64 string `json:"svgGzipBase64"`
	// 错误信息
	// @Description 错误信息
	ErrorMsg string `json:"errorMsg"`
}

type UsfConvertRequest struct {
	Compress         bool   `json:"compress"`
	GzipAndBase64Usf string `json:"gzipAndBase64Usf"`
	ReturnCim        bool   `json:"returnCim"`
	ReturnSvg        bool   `json:"returnSvg"`
}
type UsfConvertData struct {
	CimStr string `json:"cimStr"`
	SvgStr string `json:"svgStr"`
}

// AutoDrawForActiveBalanceReq 馈线平衡成图请求参数
type AutoDrawForActiveBalanceReq struct {
	BusinessType string                          `json:"businessType"`
	Json         *das_config_api.ActiveBalanceVO `json:"json"`
}
type UsfGraphCheckResult struct {
	Label    string                 `json:"label"`
	Children []*UsfGraphCheckResult `json:"children,omitempty"`
}
