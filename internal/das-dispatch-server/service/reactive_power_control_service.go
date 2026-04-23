package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// ReactivePowerControlService 无功控制服务接口
type ReactivePowerControlService interface {
	// GetCourtsInfo 查询台区统计信息
	// 通过调用外部接口获取馈线下的台区信息
	GetCourtsInfo(ctx context.Context, lineId string, token string) (*api.CourtsInfoVo, error)
}

// reactivePowerControlService 实现类
type reactivePowerControlService struct {
	// 这里可以注入外部服务客户端，如 yfkAdapter
	// yfkAdapter *adapter.YfkAdapter
}

// newReactivePowerControlService 创建无功控制服务
func newReactivePowerControlService() ReactivePowerControlService {
	return &reactivePowerControlService{}
}

// GetCourtsInfo 查询台区统计信息
// 方法作用：根据馈线ID查询该馈线下的台区统计信息
// 实现方式：调用外部接口（如 yfkAdapter）获取数据，不直接访问数据库
func (s *reactivePowerControlService) GetCourtsInfo(ctx context.Context, lineId string, token string) (*api.CourtsInfoVo, error) {
	// 常量定义
	const (
		MAX_VOL = 242.0 // 电压上限
		MIN_VOL = 198.0 // 电压下限
	)
	// 参数校验
	if lineId == "" {
		return nil, fmt.Errorf("馈线ID不能为空")
	}
	courtsList, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(&radio_area.RadioAreaQueryDTO{FeederMrid: lineId})
	if err != nil {
		return nil, err
	}
	// 提取台区ID列表和构建台区映射
	zoneIds := make([]string, 0)
	mapArea := make(map[string]string)
	for _, zone := range courtsList {
		zoneIds = append(zoneIds, zone.Mrid)
		mapArea[zone.Mrid] = zone.Name
	}

	up := 0
	down := 0
	mapList := make([]*api.MonitorInfo, 0)
	values := make([]float32, 0)

	//// 查询全部的配变设备
	//deviceInfoList, err := s.yfkAdapter.GetEquipmentList(tokenId, "", lineId, "", "10001", "")
	//if err != nil || len(deviceInfoList) == 0 || deviceInfoList[0].Id == "" {
	//	return &api.CourtsInfoVo{}, nil
	//}
	//
	//// 按照台区和配变转成map (台区MRID -> 设备ID)
	//mapDevice := make(map[string]string)
	//for _, device := range deviceInfoList {
	//	mapDevice[device.RadioAreaMrid] = device.Id
	//}
	//
	//// 遍历每个台区
	//for _, zoneId := range zoneIds {
	//	// 根据台区查配变
	//	pb := mapDevice[zoneId]
	//
	//	monitorInfo := &api.MonitorInfo{}
	//
	//	// 获取设备点值数据
	//	deviceDTO, err := s.yfkAdapter.GetPointValueDevice(pb, tokenId, "data_device")
	//	if err != nil || deviceDTO == nil {
	//		continue
	//	}
	//
	//	// 检查电压AB相
	//	if deviceDTO.VoltageAB == nil || *deviceDTO.VoltageAB == 0 {
	//		continue
	//	}
	//
	//	vol := *deviceDTO.VoltageAB
	//	monitorInfo.Vol = vol
	//	values = append(values, monitorInfo.Vol)
	//
	//	// 判断电压是否越限
	//	if vol > MAX_VOL {
	//		up++
	//	}
	//	if vol < MIN_VOL {
	//		down++
	//	}
	//
	//	// 检查功率因数
	//	if deviceDTO.Cos == nil {
	//		continue
	//	}
	//
	//	cos := *deviceDTO.Cos
	//	monitorInfo.Cos = cos
	//	monitorInfo.ID = zoneId
	//	monitorInfo.Name = mapArea[zoneId]
	//	mapList = append(mapList, monitorInfo)
	//}
	courtsInfoVo := &api.CourtsInfoVo{}
	// 设置统计信息
	courtsInfoVo.Counts = len(zoneIds)

	if len(values) > 0 {
		maxValue := values[0]
		minValue := values[0]
		for _, v := range values {
			if v > maxValue {
				maxValue = v
			}
			if v < minValue {
				minValue = v
			}
		}
		courtsInfoVo.MaxValue = maxValue
		courtsInfoVo.MinValue = minValue
	} else {
		courtsInfoVo.MaxValue = 0
		courtsInfoVo.MinValue = 0
	}

	courtsInfoVo.Up = up
	courtsInfoVo.Down = down

	// 计算合格率
	if len(zoneIds) > 0 {
		courtsInfoVo.Rate = float32(len(zoneIds)-up-down) * 1.0 / float32(len(zoneIds)) * 100
	} else {
		courtsInfoVo.Rate = 0
	}

	courtsInfoVo.Monitor = mapList

	return courtsInfoVo, nil
}
