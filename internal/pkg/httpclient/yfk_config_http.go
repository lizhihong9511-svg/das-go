package httpclient

import (
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
)

type YfkHttpClient interface {
	BaseElectricityUserService() BaseElectricityUserService
	BaseEquipmentTypeService() BaseEquipmentTypeService
	SettingService() SettingService
	QueryEquipmentService() QueryEquipmentService
	EquipmentService() EquipmentService
}

type SettingService interface {
	Page(page, rows int, code, name, value, groups string) ([]*api.Setting, error)
}

type BaseEquipmentTypeService interface {
	QueryModel() ([]*api.BaseEquipmentTypeDto, error)
}

type QueryEquipmentService interface {
	ListAllBindSecondEquipment(params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error)
}

type BaseElectricityUserService interface {
	// GetUserDetailByRadioAreaMrid 根据mrid获取用户详情
	// t = 1 台区
	// t = 2 变压器
	GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error)
	GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error)
	GetAllShellBreaker(mrid string, t int) ([]*api.BreakerInfoVO, error)
	GetUserDetail(userIds []string) ([]*api.ElectricityUserGroupDTO, error)
	UserBindGraph(electricityUserId string, graphId string) (bool, error)
}
type EquipmentService interface {
	QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error)
	ImportEquipment(data *api.ImportEquipmentDto) error
}
