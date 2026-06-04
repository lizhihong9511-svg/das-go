package httpclient

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
)

type YfkHttpClient interface {
	BaseElectricityUserService() BaseElectricityUserService
	BaseEquipmentTypeService() BaseEquipmentTypeService
	SettingService() SettingService
	QueryEquipmentService() QueryEquipmentService
	EquipmentService() EquipmentService
	BaseRadioAreaService() BaseRadioAreaService
	BaseFeederService() BaseFeederService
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

// BaseElectricityUserService 用户配置服务
type BaseElectricityUserService interface {
	// GetUserDetailByRadioAreaMrid 根据mrid获取用户详情
	// t = 1 台区
	// t = 2 变压器
	GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error)
	GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error)
	GetAllShellBreaker(mrid string, t int) ([]*api.BreakerInfoVO, error)
	GetUserDetail(userIds []string) ([]*api.ElectricityUserGroupDTO, error)
	UserBindGraph(electricityUserId string, graphId string) (bool, error)
	ListBaseElectricityUser(*electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
}

// EquipmentService 设备服务
type EquipmentService interface {
	QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error)
	ImportEquipment(data *api.ImportEquipmentDto) error
	ListLedgerCaseByEquipmentMrid(equipmentMrid string, psrType *string) (*api.BaseEquipmentSmalltypeDto, error)
}

type BaseRadioAreaService interface {
	List(req *radio_area.RadioAreaQueryDTO) ([]*radio_area.BaseRadioAreaDTO, error)
}

type BaseFeederService interface {
	GetFeeder(mrid string) (*tbasefeeder.TBaseFeeder, error)
}
