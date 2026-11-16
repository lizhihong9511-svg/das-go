package equipment

import "git.utapp.cn/das-go/internal/das-config-server/common"

type SwitchQueryVO struct {
	FeederMrid        string `json:"feederMrid" form:"feederMrid"`
	FilterSecondEmpty bool   `json:"filterSecondEmpty" form:"filterSecondEmpty"`
}

type BindSecondFeederDTO struct {
	FeederMrids []string `json:"feederMrids" form:"feederMrids"`
}

type QueryEquipmentDTO struct {
	Page               *int64 `json:"page" form:"page"`
	Rows               *int64 `json:"rows" form:"rows"`
	SubregionMrid      string `json:"subregionMrid" form:"subregionMrid"`           //子区域
	StationMrid        string `json:"stationMrid" form:"stationMrid"`               //所属厂站
	FeederMrid         string `json:"feederMrid" form:"feederMrid"`                 //馈线
	RadioAreaMrid      string `json:"radioAreaMrid" form:"radioAreaMrid"`           //台区域
	ParentMrid         string `json:"parentMrid" form:"parentMrid"`                 //父设备
	EquipmentType      *int64 `json:"equipmentType" form:"equipmentType"`           //设备类型
	SnId               string `json:"snId" form:"snId"`                             //设备编号
	EquipmentSmallType *int64 `json:"equipmentSmallType" form:"equipmentSmallType"` //设备小类
	Equclassid         *int64 `json:"equclassid" form:"equclassid"`                 //电气类型
	Keyword            string `json:"keyword" form:"keyword"`                       //关键字
	RegionMrid         string `json:"regionMrid" form:"regionMrid"`                 //区域

}

type DeleteEquipmentPartPointDTO struct {
	EquipmentMrids            []string                  `json:"equipmentMrids" form:"equipmentMrids"`
	BaseEquipmentSmalltypeDTO BaseEquipmentSmalltypeDTO `json:"baseEquipmentSmalltypeDTO" form:"baseEquipmentSmalltypeDTO"`
}

type GetListByTypesDTO struct {
	StationMrid   string   `json:"stationMrid" form:"stationMrid"`
	FeederMrid    string   `json:"feederMrid" form:"feederMrid"`
	RadioAreaMrid string   `json:"radioAreaMrid" form:"radioAreaMrid"`
	Types         []string `json:"types" form:"types"`
	SelectFields  []string `json:"selectFields" form:"selectFields"` // 自定义查询字段列表
}

type BatchUpdateLedgerCaseDTO struct {
	Mrids []string `json:"mrids" form:"mrids"`
	common.XmlTypeDto
}

type QueryBoundEquipmentListDTO struct {
	Page               *int64 `json:"page" form:"page"`
	Rows               *int64 `json:"rows" form:"rows"`
	StationMrid        string `json:"stationMrid" form:"stationMrid"`
	FeederMrid         string `json:"feederMrid" form:"feederMrid"`
	RadioAreaMrid      string `json:"radioAreaMrid" form:"radioAreaMrid"`
	VoltageBaseMrid    string `json:"voltageBaseMrid" form:"voltageBaseMrid"`
	BayMrid            string `json:"bayMrid" form:"bayMrid"`
	RtuMrid            string `json:"rtuMrid" form:"rtuMrid"`
	EquipmentType      *int64 `json:"equipmentType" form:"equipmentType"`
	EquipmentSmallType *int64 `json:"equipmentSmallType" form:"equipmentSmallType"`
	OperationStatus    *int64 `json:"operationStatus" form:"operationStatus"`
	Active             *bool  `json:"active" form:"active"`
	IsBound            *int64 `json:"isBound" form:"isBound"`
	Keyword            string `json:"keyword" form:"keyword"`
	SnId               string `json:"snId" form:"snId"`
	ParentMrid         string `json:"parentMrid" form:"parentMrid"`
}

type ListByBaysDTO struct {
	StationMrid        string `json:"stationMrid" form:"stationMrid"`
	FeederMrid         string `json:"feederMrid" form:"feederMrid"`
	RadioAreaMrid      string `json:"radioAreaMrid" form:"radioAreaMrid"`
	EquipmentType      *int64 `json:"equipmentType" form:"equipmentType"`
	EquipmentSmallType *int64 `json:"equipmentSmallType" form:"equipmentSmallType"`
	BayMrids           string `json:"bayMrids" form:"bayMrids"`
	Keyword            string `json:"keyword" form:"keyword"`
	ReturnMaxCount     *int64 `json:"returnMaxCount" form:"returnMaxCount"`
}

type SpecificPowerTransformer struct {
	PowerTransformerId   string `json:"powerTransformerId" form:"powerTransformerId"`
	PowerTransformerName string `json:"powerTransformerName" form:"powerTransformerName"`
	RadioAreaMrid        string `json:"radioAreaMrid" form:"radioAreaMrid"`
}

// SpecificPTFInfo 具备上级单元设备的专变，及其上级单元设备、下属台区信息
type SpecificPTFInfo struct {
	PowerTransformerId       string `json:"powerTransformerId" gorm:"column:mrid" form:"powerTransformerId"`
	PowerTransformerName     string `json:"powerTransformerName" gorm:"column:name" form:"powerTransformerName"`
	PowerTransformerCapacity string `json:"powerTransformerCapacity" gorm:"-" form:"powerTransformerCapacity"`
	SuperiorUnitEquipId      string `json:"superiorUnitEquipId" gorm:"column:superior_unit_equip_id" form:"superiorUnitEquipId"`
	SuperiorUnitEquipName    string `json:"superiorUnitEquipName" gorm:"column:superior_unit_equip_name" form:"superiorUnitEquipName"`
	RadioAreaMrid            string `json:"radioAreaMrid" gorm:"column:radio_area_mrid" form:"radioAreaMrid"`
	RadioAreaName            string `json:"radioAreaName" gorm:"column:radio_area_name" form:"radioAreaName"`
	LedgerCase               string `json:"ledgerCase,omitempty" gorm:"column:ledger_case" form:"ledgerCase"`
}
