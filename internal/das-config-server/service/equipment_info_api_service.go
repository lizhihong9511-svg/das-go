package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment_info"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
)

// equipmentInfoApiImpl EquipmentInfoApi接口的实现

// equipmentInfoApiService EquipmentInfoApi接口的实现
type equipmentInfoApiService struct {
	srv srv_interface.Service
}

// NewEquipmentInfoApiService 创建EquipmentInfoApi实例的工厂函数
func NewEquipmentInfoApiService(srv srv_interface.Service) srv_interface.EquipmentInfoApi {
	return &equipmentInfoApiService{
		srv: srv,
	}
}

// GetFeederInfos 实现获取馈线信息的方法
func (e *equipmentInfoApiService) GetFeederInfos(query *equipment_info.FeederQuery) (map[string]string, error) {
	// TODO: 实现具体的业务逻辑
	result := make(map[string]string)
	// 示例：根据查询条件返回馈线信息
	for _, id := range query.FeederIds {
		// 在实际应用中，这里应该调用服务层或数据访问层来获取馈线名称
		result[id] = "馈线_" + id // 示例值
	}
	return result, nil
}

// GetStationInfos 实现获取厂站信息的方法
func (e *equipmentInfoApiService) GetStationInfos(query *equipment_info.StationQuery) (map[string]string, error) {
	// TODO: 实现具体的业务逻辑
	result := make(map[string]string)
	// 示例：根据查询条件返回厂站信息
	for _, id := range query.StationIds {
		// 在实际应用中，这里应该调用服务层或数据访问层来获取厂站名称
		result[id] = "厂站_" + id // 示例值
	}
	return result, nil
}
