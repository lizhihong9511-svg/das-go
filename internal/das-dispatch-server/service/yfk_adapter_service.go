package service

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// IYfkAdapterService 云辅控适配器服务接口
type IYfkAdapterService interface {
	// GetVoltageOverTime 获取电压合格率
	GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetOverLoadValue 获取过载值
	GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetTransformerById 根据ID获取配变信息
	GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error)
	// GetDeviceById 根据ID获取设备信息
	GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error)
	// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
	GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error)
}

// ==================== 以下方法待统一实现 ====================

// yfkAdapterService 云辅控适配器服务实现（待实现）
type yfkAdapterService struct {
	// 后续添加依赖
}

// NewYfkAdapterService 创建云辅控适配器服务实例
func NewYfkAdapterService() IYfkAdapterService {
	return &yfkAdapterService{}
}

// GetTransformerById 根据ID获取配变信息（从 device_repository.go 合并）
func (s *yfkAdapterService) GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error) {
	// TODO: 实现从云辅控获取配变信息
	// 目前返回模拟数据
	return &api.DeviceInfo{
		Id:          areaId,
		Name:        "配变-" + areaId,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
func (s *yfkAdapterService) GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	// TODO: 实现从云辅控获取调节范围信息
	// 目前返回模拟数据
	storageUpper := float32(500)
	storageLower := float32(-500)
	pvUpper := float32(1000)
	pvLower := float32(0)
	chargeUpper := float32(300)
	chargeLower := float32(-300)

	return &api.RangeInfo{
		StorageUpper:         &storageUpper,
		StorageLower:         &storageLower,
		PhotovoltaicUpper:    &pvUpper,
		PhotovoltaicLower:    &pvLower,
		ChargingPileGunUpper: &chargeUpper,
		ChargingPileGunLower: &chargeLower,
	}, nil
}

// GetVoltageOverTime 获取电压合格率（待实现）
func (s *yfkAdapterService) GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	// TODO: 实现从云辅控获取电压合格率
	return nil, nil
}

// GetOverLoadValue 获取过载值（待实现）
func (s *yfkAdapterService) GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	// TODO: 实现从云辅控获取过载值
	return nil, nil
}

// GetDeviceById 根据ID获取设备信息（待实现）
func (s *yfkAdapterService) GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error) {
	// TODO: 实现从云辅控获取设备信息
	return nil, nil
}
