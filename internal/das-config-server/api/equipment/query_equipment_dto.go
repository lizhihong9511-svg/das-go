package equipment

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
