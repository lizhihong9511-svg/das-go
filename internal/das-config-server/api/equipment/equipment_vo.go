package equipment

import "git.utapp.cn/das-go/internal/das-config-server/common"

type EquipmentPageVO struct {
	Mrid                          string `json:"mrid" form:"mrid"`
	Name                          string `json:"name" form:"name"`
	AliasName                     string `json:"aliasName" form:"aliasName"`
	Description                   string `json:"description" form:"description"`
	PathName                      string `json:"pathName" form:"pathName"`
	PathAliasName                 string `json:"pathAliasName" form:"pathAliasName"`
	EquipmentType                 int    `json:"equipmentType" form:"equipmentType"`
	EquipmentTypeDescription      string `json:"equipmentTypeDescription" form:"equipmentTypeDescription"`
	EquipmentClass                int    `json:"equipmentClass" form:"equipmentClass"`
	EquipmentClassDescription     string `json:"equipmentClassDescription" form:"equipmentClassDescription"`
	Aggregate                     int    `json:"aggregate" form:"aggregate"`
	NormallyServiceFlag           int    `json:"normallyServiceFlag" form:"normallyServiceFlag"`
	Model                         string `json:"model" form:"model"`
	Manufacturer                  string `json:"manufacturer" form:"manufacturer"`
	Madein                        string `json:"madein" form:"madein"`
	ProductionNum                 string `json:"productionNum" form:"productionNum"`
	ProductionDate                string `json:"productionDate" form:"productionDate"`
	PhyassetId                    string `json:"phyassetId" form:"phyassetId"`
	PositionX                     string `json:"positionX" form:"positionX"`
	PositionY                     string `json:"positionY" form:"positionY"`
	StationMrid                   string `json:"stationMrid" form:"stationMrid"`
	StationName                   string `json:"stationName" form:"stationName"`
	StationDescription            string `json:"stationDescription" form:"stationDescription"`
	VoltageLevelMrid              string `json:"voltageLevelMrid" form:"voltageLevelMrid"`
	VoltageLevelDescription       string `json:"voltageLevelDescription" form:"voltageLevelDescription"`
	BayMrid                       string `json:"bayMrid" form:"bayMrid"`
	BayDescription                string `json:"bayDescription" form:"bayDescription"`
	RegionMrid                    string `json:"regionMrid" form:"regionMrid"`
	RegionDescription             string `json:"regionDescription" form:"regionDescription"`
	SubregionMrid                 string `json:"subregionMrid" form:"subregionMrid"`
	SubregionName                 string `json:"subregionName" form:"subregionName"`
	CabinetMrid                   string `json:"cabinetMrid" form:"cabinetMrid"`
	CabinetDescription            string `json:"cabinetDescription" form:"cabinetDescription"`
	ProfessionType                int    `json:"professionType" form:"professionType"`
	ProfessionTypeDescription     string `json:"professionTypeDescription" form:"professionTypeDescription"`
	CloneEquipmentName            string `json:"cloneEquipmentName" form:"cloneEquipmentName"`
	CloneEquipmentMrid            string `json:"cloneEquipmentMrid" form:"cloneEquipmentMrid"`
	Prefix                        string `json:"prefix" form:"prefix"`
	ParentMrid                    string `json:"parentMrid" form:"parentMrid"`
	ParentName                    string `json:"parentName" form:"parentName"`
	SystemType                    int    `json:"systemType" form:"systemType"`
	FwCheckFlag                   bool   `json:"fwCheckFlag" form:"fwCheckFlag"`
	FwMrid                        string `json:"fwMrid" form:"fwMrid"`
	FwName                        string `json:"fwName" form:"fwName"`
	EquipmentSmallType            int    `json:"equipmentSmallType" form:"equipmentSmallType" gorm:"equipment_smalltype"`
	EquipmentSmallTypeDescription string `json:"equipmentSmallTypeDescription" form:"equipmentSmallTypeDescription"`
	AreaMrid                      string `json:"areaMrid" form:"areaMrid"`
	AreaName                      string `json:"areaName" form:"areaName"`
	VoltageBaseMrid               int    `json:"voltageBaseMrid" form:"voltageBaseMrid"`
	FeederMrid                    string `json:"feederMrid" form:"feederMrid"`
	FeederName                    string `json:"feederName" form:"feederName"`
	PowerAreaMrid                 string `json:"powerAreaMrid" form:"powerAreaMrid"`
	PowerGridMrid                 string `json:"powerGridMrid" form:"powerGridMrid"`
	PowerGridUnitMrid             string `json:"powerGridUnitMrid" form:"powerGridUnitMrid"`
	RadioAreaMrid                 string `json:"radioAreaMrid" form:"radioAreaMrid"`
	RadioAreaName                 string `json:"radioAreaName" form:"radioAreaName"`
	ElectricityUserMrid           string `json:"electricityUserMrid" form:"electricityUserMrid"`
	ObjectCase                    string `json:"objectCase" form:"objectCase"`
	LedgerCase                    string `json:"ledgerCase" form:"ledgerCase"`
	ObjectCaseFlag                int    `json:"objectCaseFlag" form:"objectCaseFlag"`
	LedgerCaseFlag                int    `json:"ledgerCaseFlag" form:"ledgerCaseFlag"`
	RtuMrid                       string `json:"rtuMrid" form:"rtuMrid"`
	OperationStatus               int    `json:"operationStatus" form:"operationStatus"`
	Active                        int    `json:"active" form:"active"`
	ConvergenceModel              string `json:"convergenceModel" form:"convergenceModel"`
	OperationTime                 int64  `json:"operationTime" form:"operationTime"`
	DownTime                      int64  `json:"downTime" form:"downTime"`
	Ip                            string `json:"ip" form:"ip"`
	Master                        string `json:"master" form:"master"`
	SnId                          string `json:"snId" form:"snId"`
	Esn                           string `json:"esn" form:"esn"`
	ParentNode                    string `json:"parentNode" form:"parentNode"`
	RtuName                       string `json:"rtuName" form:"rtuName"`
	DebugState                    string `json:"debugState" form:"debugState"`
	MainTransformerId             string `json:"mainTransformerId" form:"mainTransformerId"`
	AssetId                       string `json:"assetId" form:"assetId"`
	SuperiorUnitEquipId           string `json:"superiorUnitEquipId" form:"superiorUnitEquipId"`
}

type EquipmentSimpleVO struct {
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string `json:"equipmentName" form:"equipmentName"`
}

type EquipmentVO struct {
	Mrid                string `json:"mrid" form:"mrid"`
	Name                string `json:"name" form:"name"`
	AliasName           string `json:"aliasName" form:"aliasName"`
	Prefix              string `json:"prefix" form:"prefix"`
	Description         string `json:"description" form:"description"`
	PathName            string `json:"pathName" form:"pathName"`
	PathAliasName       string `json:"pathAliasName" form:"pathAliasName"`
	EquipmentType       *int   `json:"equipmentType" form:"equipmentType"`
	EquipmentSmallType  *int   `json:"equipmentSmallType" form:"equipmentSmallType" gorm:"equipment_smalltype"`
	Aggregate           *int   `json:"aggregate" form:"aggregate"`
	NormallyServiceFlag *int   `json:"normallyServiceFlag" form:"normallyServiceFlag"`
	Model               string `json:"model" form:"model"`
	Manufacturer        string `json:"manufacturer" form:"manufacturer"`
	Madein              string `json:"madein" form:"madein"`
	ProductionNum       string `json:"productionNum" form:"productionNum"`
	ProductionDate      string `json:"productionDate" form:"productionDate"`
	PhyassetId          string `json:"phyassetId" form:"phyassetId"`
	PositionX           string `json:"positionX" form:"positionX"`
	PositionY           string `json:"positionY" form:"positionY"`
	StationMrid         string `json:"stationMrid" form:"stationMrid"`
	VoltageLevelMrid    string `json:"voltageLevelMrid" form:"voltageLevelMrid"`
	BayMrid             string `json:"bayMrid" form:"bayMrid"`
	RegionMrid          string `json:"regionMrid" form:"regionMrid"`
	SubregionMrid       string `json:"subregionMrid" form:"subregionMrid"`
	CabinetMrid         string `json:"cabinetMrid" form:"cabinetMrid"`
	ProfessionType      *int   `json:"professionType" form:"professionType"`
	FwCheckFlag         *bool  `json:"fwCheckFlag" form:"fwCheckFlag"`
	ParentMrid          string `json:"parentMrid" form:"parentMrid"`
	FwMrid              string `json:"fwMrid" form:"fwMrid"`
	FwName              string `json:"fwName" form:"fwName"`
	AreaMrid            string `json:"areaMrid" form:"areaMrid"`
	VoltageBaseMrid     *int   `json:"voltageBaseMrid" form:"voltageBaseMrid"`
	FeederMrid          string `json:"feederMrid" form:"feederMrid"`
	PowerAreaMrid       string `json:"powerAreaMrid" form:"powerAreaMrid"`
	PowerGridMrid       string `json:"powerGridMrid" form:"powerGridMrid"`
	PowerGridUnitMrid   string `json:"powerGridUnitMrid" form:"powerGridUnitMrid"`
	RadioAreaMrid       string `json:"radioAreaMrid" form:"radioAreaMrid"`
	ElectricityUserMrid string `json:"electricityUserMrid" form:"electricityUserMrid"`
	ObjectCase          string `json:"objectCase" form:"objectCase"`
	LedgerCase          string `json:"ledgerCase" form:"ledgerCase"`
	OperationStatus     *int   `json:"operationStatus" form:"operationStatus"`
	ConvergenceModel    string `json:"convergenceModel" form:"convergenceModel"`
	OperationTime       *int64 `json:"operationTime" form:"operationTime"`
	DownTime            *int64 `json:"downTime" form:"downTime"`
	Ip                  string `json:"ip" form:"ip"`
	Master              string `json:"master" form:"master"`
	SnId                string `json:"snId" form:"snId"`
	ParentNode          string `json:"parentNode" form:"parentNode"`
}

type BaseEquipmentTypeVO struct {
	Id                int64  `json:"id" form:"id"`                         //设备类型ID
	Name              string `json:"name" form:"name"`                     //设备类型名称
	AliasName         string `json:"aliasName" form:"aliasName"`           //设备类型别名
	Description       string `json:"description" form:"description"`       //设备类型描述
	PathName          string `json:"pathName" form:"pathName"`             //设备类型路径名称
	PathAliasName     string `json:"pathAliasName" form:"pathAliasName"`   //设备类型路径别名
	AttributeModel    string `json:"attributeModel" form:"attributeModel"` //设备扩展属性模型
	PsrtypeId         string `json:"psrtypeId" form:"psrtypeId"`           //同源类型编号
	EquipmentClass    int64  `json:"equipmentClass" form:"equipmentClass"` //设备类型
	ShapeType         int64  `json:"shapeType" form:"shapeType"`           //设备类型形状
	common.XmlTypeDto `json:"xmlTypeDto" form:"xmlTypeDto"`
}

type EquipNameDescriptionVO struct {
	Mrid        string `json:"mrid" form:"mrid"`               //设备编号
	Name        string `json:"name" form:"name"`               //设备名称
	Description string `json:"description" form:"description"` //设备描述
}

type EquipmentRatedCurrent struct {
	EquipmentMrid    string `json:"equipmentMrid"`
	EquipmentName    string `json:"equipmentName"`
	RatedCurrent     string `json:"ratedCurrent"`
	RatedCurrentUnit string `json:"ratedCurrentUnit"`
	RatedVoltage     string `json:"ratedVoltage"`
	RatedVoltageUnit string `json:"ratedVoltageUnit"`
}
