package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	httpclientApi "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// ReactivePowerControlService 无功控制服务接口
type ReactivePowerControlService interface {
	// GetCourtsInfo 查询台区统计信息
	// 通过调用外部接口获取馈线下的台区信息
	GetCourtsInfo(ctx context.Context, lineId string, token string) (*api.CourtsInfoVo, error)
}

// 常量定义
const (
	MAX_VOL = 420.0 // 电压上限
	MIN_VOL = 380.0 // 电压下限
)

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
	// 参数校验
	if lineId == "" {
		return nil, fmt.Errorf("馈线ID不能为空")
	}

	courtsInfoVo := &api.CourtsInfoVo{}

	// 1. 查询线路下的台区
	radioAreas, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(ctx, &radio_area.RadioAreaQueryDTO{FeederMrid: lineId})
	if err != nil {
		return nil, err
	}

	// 如果台区为空，直接返回
	if len(radioAreas) == 0 {
		return courtsInfoVo, nil
	}

	// 提取台区ID列表和构建台区映射
	zoneIds := make([]string, 0)
	mapArea := make(map[string]string)
	for _, zone := range radioAreas {
		zoneIds = append(zoneIds, zone.Mrid)
		mapArea[zone.Mrid] = zone.Name
	}

	// 2. 查询全部的配变设备（类型10001）
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		FeederMrid: lineId,
		Types:      []string{"10001"},
	})
	if err != nil {
		return nil, err
	}

	// 如果没有配变设备，直接返回
	if len(equipments) == 0 || equipments[0] == nil || equipments[0].Mrid == "" {
		return courtsInfoVo, nil
	}

	// 3. 按照台区和配变转成map (台区MRID -> 设备MRID)
	mapDevice := make(map[string]string)
	for _, device := range equipments {
		if device != nil && device.RadioAreaMrid != "" {
			mapDevice[device.RadioAreaMrid] = device.Mrid
		}
	}

	up := 0
	down := 0
	mapList := make([]*api.MonitorInfo, 0)
	values := make([]float32, 0)

	// 4. 遍历每个台区
	for _, zoneId := range zoneIds {
		// 根据台区查配变
		pb := mapDevice[zoneId]
		if pb == "" {
			// 该台区没有配变，跳过
			continue
		}

		// 5. 获取设备点值数据
deviceDTO, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListPointInfoByDevices(ctx, &httpclientApi.ObjectDataDTO{
		Type: "data_device",
		Data: []*httpclientApi.DevicesObjectDTO{
				{
					Mrid:    pb,
					Analogs: []string{"LinV_phsAB", "PhV_phsA", "TotPF"},
				},
			},
		})
		if err != nil || len(deviceDTO) == 0 {
			continue
		}

		monitorInfo := &api.MonitorInfo{}
		device := deviceDTO[0]

		// 6. 检查电压AB相（优先使用线电压，不存在则使用相电压*1.732）
		var vol float32 = 0
		lineVoltageFound := false
		phaseVoltageFound := false
		var lineVoltage float32 = 0
		var phaseVoltage float32 = 0

		for _, analog := range device.Analogs {
			if analog.AttrName == "LinV_phsAB" {
				lineVoltage = float32(analog.Value)
				lineVoltageFound = true
			}
			if analog.AttrName == "PhV_phsA" {
				phaseVoltage = float32(analog.Value)
				phaseVoltageFound = true
			}
		}

		// 优先使用线电压
		if lineVoltageFound && lineVoltage != 0 {
			vol = lineVoltage
		} else if phaseVoltageFound && phaseVoltage != 0 {
			// 线电压不存在，使用相电压 * 1.732 (√3)
			vol = phaseVoltage * 1.732
		}

		//if vol == 0 {
		//	continue
		//}

		monitorInfo.Vol = vol
		values = append(values, monitorInfo.Vol)

		// 7. 判断电压是否越限
		if vol > MAX_VOL {
			up++
		}
		if vol < MIN_VOL {
			down++
		}

		// 8. 检查功率因数
		var cos float32 = 0
		for _, analog := range device.Analogs {
			if analog.AttrName == "TotPF" {
				cos = float32(analog.Value)
				break
			}
		}

		monitorInfo.Cos = cos
		monitorInfo.ID = zoneId
		monitorInfo.Name = mapArea[zoneId]
		mapList = append(mapList, monitorInfo)
	}

	// 9. 设置统计信息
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

	// 10. 计算合格率
	if len(zoneIds) > 0 {
		courtsInfoVo.Rate = float32(len(zoneIds)-up-down) * 1.0 / float32(len(zoneIds)) * 100
	} else {
		courtsInfoVo.Rate = 0
	}

	courtsInfoVo.Monitor = mapList

	return courtsInfoVo, nil
}
