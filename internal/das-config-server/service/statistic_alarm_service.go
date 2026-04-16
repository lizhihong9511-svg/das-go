package service

import (
	"errors"

	"github.com/gin-gonic/gin"
)

type StatisticAlarmService interface {
	//告警统计
	RecordStatistic(c *gin.Context, equipmenttypeId int64, subRegionMrid string) (map[string]int64, error)
	// 根据条件查询分页
	PageRecord(c *gin.Context, page, rows, equipmenttypeId int64, subRegionMrid string)
	// 告警统计-配网
	AlarmStatistic(c *gin.Context)
	// 根据条件统计告警-配网
	AlarmStatisticQuery(c *gin.Context)
	// 查询台区异常数据
	GetZoneAreaErrors(c *gin.Context, zoneAreaId string)
	//查询指定时间内台区异常数据
	GetZoneErrorStaticsByTime(c *gin.Context)
	//查询台区异常数据
	GetZoneAreaErrorsByTime(c *gin.Context)
	//查询用户实时告警数据
	GetRealTimeAlarm(c *gin.Context)
	//查询用户实时告警统计数据
	GetRealTimeAlarmTotal(c *gin.Context)
}

type statisticAlarmService struct {
	//repo           store.StatisticAlarmRepository
	equipmentService          EquipmentService
	regionService             RegionService
	equipmentSmallTypeService EquipmentSmallTypeService
	historyAlarmService       HistoryAlarmService
}

func newStatisticAlarmService(equipmentService EquipmentService, regionService RegionService, equipmentSmallTypeService EquipmentSmallTypeService, historyAlarmService HistoryAlarmService) StatisticAlarmService {
	return &statisticAlarmService{
		equipmentService:          equipmentService,
		regionService:             regionService,
		equipmentSmallTypeService: equipmentSmallTypeService,
		historyAlarmService:       historyAlarmService,
	}
}

func (s statisticAlarmService) RecordStatistic(c *gin.Context, equipmenttypeId int64, subRegionMrid string) (map[string]int64, error) {
	// 1. 查询设备小类列表
	equipmentTypes, err := s.equipmentSmallTypeService.ListByEquipmentType(c, equipmenttypeId, "")
	if err != nil {
		return nil, err
	}

	// 2. 如果equipmentTypes为空，返回错误
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return nil, errors.New("设备小类列表为空")
	}

	// 3. 初始化统计结果 map
	smallTypeStatistic := make(map[string]int64)

	// 4. 定义需要统计的设备小类名称
	smalltypeNames := map[string]bool{
		"SCU": true,
		"FTU": true,
		"DTU": true,
	}

	// 5. 遍历设备小类列表
	for _, equipmentSmalltypeDto := range equipmentTypes {
		// 检查名称是否为空或不在指定列表中
		if equipmentSmalltypeDto.Name == "" || !smalltypeNames[equipmentSmalltypeDto.Name] {
			continue
		}

		// 获取设备类型和设备小类ID
		equipmentType := equipmentSmalltypeDto.EquipmentType
		smalltypeId := equipmentSmalltypeDto.ID

		// 初始化该设备类型的统计值为0
		smallTypeStatistic[equipmentSmalltypeDto.Name] = 0

		// 如果 equipmentType 或 smalltypeId 为 nil，跳过
		if equipmentType == nil || smalltypeId == nil {
			continue
		}

		// 转换为 int64
		equipmentTypeInt64 := int64(*equipmentType)
		smalltypeIdInt64 := int64(*smalltypeId)

		// 6. 查询设备列表（只传必要的参数：设备类型、设备小类型、子区域）
		// 参数顺序: stationMrid, bayMrid, equclassid, equipmentType, equipmentSmallType,
		//          voltageBaseMrid, professionType, keyword, regionMrid, subregionMrid, feederMrid,
		//          areaMrid, gridMrid, gridUnitMrid, radioAreaMrid, electricityUserMrid, ip
		equipmentList, err := s.equipmentService.List(c, "", "", nil, &equipmentTypeInt64, &smalltypeIdInt64,
			"", nil, "", "", subRegionMrid, "", "", "", "", "", "", "")
		if err != nil {
			// 查询失败，继续下一个
			continue
		}

		// 7. 如果设备列表为空，继续下一个
		if equipmentList == nil || len(equipmentList) == 0 {
			continue
		}

		// 8. 提取设备MRID列表
		equipmentMrids := make([]string, 0, len(equipmentList))
		for _, equip := range equipmentList {
			if equip.Mrid != "" {
				equipmentMrids = append(equipmentMrids, equip.Mrid)
			}
		}

		// 9. 如果没有有效的设备MRID，继续下一个
		if len(equipmentMrids) == 0 {
			continue
		}

		// 10. 统计告警数量（state=1）
		count, err := s.historyAlarmService.CountByEquipmentMridsAndState(c, equipmentMrids, 1)
		if err != nil {
			// 统计失败，继续下一个
			continue
		}

		// 11. 更新统计结果
		smallTypeStatistic[equipmentSmalltypeDto.Name] = count
	}

	// 12. 返回统计结果
	return smallTypeStatistic, nil
}

func (s statisticAlarmService) PageRecord(c *gin.Context, page, rows, equipmenttypeId int64, subRegionMrid string) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) AlarmStatistic(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) AlarmStatisticQuery(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) GetZoneAreaErrors(c *gin.Context, zoneAreaId string) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) GetZoneErrorStaticsByTime(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) GetZoneAreaErrorsByTime(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) GetRealTimeAlarm(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}

func (s statisticAlarmService) GetRealTimeAlarmTotal(c *gin.Context) {
	//TODO implement me
	panic("implement me")
}
