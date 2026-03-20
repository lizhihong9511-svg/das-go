package equipment

type EquipmentQueryOneDTO struct {
	EquipmentType          int64   `json:"equipmentType" form:"equipmentType"`                   //设备类型
	RadioAreaMrid          string  `json:"radioAreaMrid" form:"radioAreaMrid"`                   //台区mrid
	EquipmentTypeList      []int64 `json:"equipmentTypeList" form:"equipmentTypeList"`           //设备类型列表
	EquipmentSmallTypeList []int64 `json:"equipmentSmallTypeList" form:"equipmentSmallTypeList"` //设备小类型列表
}
