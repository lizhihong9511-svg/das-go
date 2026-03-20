package electricity_user

type ElectricityUserGroupVO struct {
	Mrid         string `json:"mrid"`         //用户id
	Name         string `json:"name"`         //用户名称
	PowerAddress string `json:"powerAddress"` //用户描述
	Box          string `json:"box"`          //电能表条形码
	Grade        int64  `json:"grade"`        //用户等级
	Type         int64  `json:"type"`         //用户类型
	TypeName     string `json:"typeName"`     //用户类型名称
	PureEnergy   string `json:"pureEnergy"`   //纯能用户标识
	PsrId        string `json:"psrId"`        //用户上级设备
	PsrName      string `json:"psrName"`      //用户上级设备名
	PsrType      *int64 `json:"psrType"`      //用户上级设备类型
}

type NewEnergyInfoConfigVO struct {
	UserId          string            `json:"userId"`
	UserName        string            `json:"userName"`
	PsrId           string            `json:"psrId"`
	PsrName         string            `json:"psrName"`
	PsrType         string            `json:"psrType"`
	NewEnergyGroups []*NewEnergyGroup `json:"newEnergyGroups"`
}

type NewEnergyGroup struct {
	NewEnergyTypeId   string       `json:"newEnergyTypeId"`
	NewEnergyTypeName string       `json:"newEnergyTypeName"`
	NewEnergys        []*NewEnergy `json:"newEnergys"` // 新能源设备列表
}

type NewEnergy struct {
	Mrid             string `json:"mrid"`
	Name             string `json:"name"`
	ChargingGunCount int64  `json:"chargingGunCount"`
}

type NewEnergyInfo struct {
	UserId            string `json:"userId" gorm:"column:user_id"`                         //用户Id
	UserName          string `json:"userName" gorm:"column:user_name"`                     //用户名
	PsrId             string `json:"psrId" gorm:"column:psr_id"`                           //接入点ID
	PsrName           string `json:"psrName" gorm:"column:psr_name"`                       //接入点名称
	PsrType           string `json:"psrType" gorm:"column:psr_type"`                       //设备类型
	NewEnergyTypeId   string `json:"newEnergyTypeId" gorm:"column:new_energy_type_id"`     //二次设备类型ID
	NewEnergyTypeName string `json:"newEnergyTypeName" gorm:"column:new_energy_type_name"` //二次设备类型名称
	NewEnergyMrid     string `json:"newEnergyMrid" gorm:"column:new_energy_mrid"`          //新能源设备ID
	NewEnergyName     string `json:"newEnergyName" gorm:"column:new_energy_name"`          //新能源设备名称
}

type BreakerInfoVO struct {
	Mrid       string `json:"mrid"`
	PointName  string `json:"pointName"`
	ParentMrid string `json:"parentMrid"`
	ShapeName  string `json:"shapeName"`
	Voltage    string `json:"voltage"`
}
