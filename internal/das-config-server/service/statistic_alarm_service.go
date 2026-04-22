package service

import (
	"errors"
	"math"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"github.com/gin-gonic/gin"
)

type StatisticAlarmService interface {
	//告警统计
	RecordStatistic(c *gin.Context, equipmenttypeId int64, subRegionMrid string) (map[string]int64, error)
	// 根据条件查询分页
	PageRecord(c *gin.Context, page, rows, equipmenttypeId int64, subRegionMrid string) ([]*api.AlarmStatisticDto, int64, int64, error)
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
	GetRealTimeAlarm(c *gin.Context, realTimeDTO *api.RealTimeDTO) (*api.PaginateVO, error)
	//查询用户实时告警统计数据
	GetRealTimeAlarmTotal(c *gin.Context, mridList []string) (*api.RealAlarmTotal, error)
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

func (s statisticAlarmService) PageRecord(c *gin.Context, page, rows, equipmenttypeId int64, subRegionMrid string) ([]*api.AlarmStatisticDto, int64, int64, error) {
	// 1. 查询设备小类列表
	equipmentTypes, err := s.equipmentSmallTypeService.ListByEquipmentType(c, equipmenttypeId, "")
	if err != nil {
		return nil, 0, 0, err
	}

	// 2. 如果equipmentTypes为空，返回错误
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return nil, 0, 0, errors.New("设备小类列表为空")
	}

	// 3. 收集所有符合条件的设备列表
	allEquipmentList := make([]*tbaseequipment.TBaseEquipment, 0)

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

		// 7. 如果设备列表不为空，添加到总列表
		if equipmentList != nil && len(equipmentList) > 0 {
			allEquipmentList = append(allEquipmentList, equipmentList...)
		}
	}

	// 8. 查询区域列表
	regionList, err := s.regionService.List(c, "", "")
	if err != nil {
		return nil, 0, 0, err
	}

	// 9. 构建区域映射 (mrid -> name)
	regionMap := make(map[string]string)
	for _, region := range regionList {
		if region != nil {
			regionMap[region.Mrid] = region.Name
		}
	}

	// 10. 构建设备映射 (mrid -> equipment) 和 mrid 列表
	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	mridList := make([]string, 0)
	for _, equip := range allEquipmentList {
		if equip != nil && equip.Mrid != "" {
			// 避免重复添加
			if _, exists := equipmentMap[equip.Mrid]; !exists {
				equipmentMap[equip.Mrid] = equip
				mridList = append(mridList, equip.Mrid)
			}
		}
	}

	// 11. 构建设备小类映射 (id -> name)
	smallTypeMap := make(map[int64]string)
	for _, equipmentSmalltypeDto := range equipmentTypes {
		if equipmentSmalltypeDto.ID != nil {
			smallTypeMap[int64(*equipmentSmalltypeDto.ID)] = equipmentSmalltypeDto.Name
		}
	}

	// 12. 如果没有设备MRID，返回空分页结果
	if len(mridList) == 0 {
		return make([]*api.AlarmStatisticDto, 0), 0, 0, nil
	}

	// 13. 分页查询历史告警（带状态条件 state=1）
	historyAlarms, total, err := s.historyAlarmService.PageByEquipmentMridsAndState(c, mridList, 1, page, rows)
	if err != nil {
		return nil, 0, 0, err
	}

	// 14. 计算总页数
	pages := total / rows
	if total%rows > 0 {
		pages++
	}

	// 15. 转换告警数据
	alarmDtoList := make([]*api.AlarmStatisticDto, 0, len(historyAlarms))
	for _, alarm := range historyAlarms {
		if alarm == nil {
			continue
		}

		alarmDto := &api.AlarmStatisticDto{}

		// 设置告警时间
		if alarm.Time != 0 {
			alarmDto.Time = &alarm.Time
		}

		// 设置告警内容
		if alarm.Content != "" {
			alarmDto.Content = &alarm.Content
		}

		// 设置区域名称
		if regionName, exists := regionMap[alarm.RegionMrid]; exists {
			alarmDto.RegionName = &regionName
		}

		// 设置设备名称和类型名称
		if equipmentVo, exists := equipmentMap[alarm.EquipmentMrid]; exists {
			if equipmentVo.Name != "" {
				alarmDto.EquipmentName = &equipmentVo.Name
			}
			if equipmentVo.EquipmentSmalltype != nil {
				if typeName, exists := smallTypeMap[*equipmentVo.EquipmentSmalltype]; exists {
					alarmDto.TypeName = &typeName
				}
			}
		}

		alarmDtoList = append(alarmDtoList, alarmDto)
	}

	// 16. 返回结果
	return alarmDtoList, total, pages, nil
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

func (s statisticAlarmService) GetRealTimeAlarm(c *gin.Context, realTimeDTO *api.RealTimeDTO) (*api.PaginateVO, error) {
	// 1. 校验mridList是否为空
	if len(realTimeDTO.MridList) == 0 {
		return &api.PaginateVO{}, nil
	}

	// 2. 强制页码和页面大小合法
	page := int64(*realTimeDTO.Page)
	rows := int64(*realTimeDTO.Rows)
	if page < 1 {
		page = 1
	}
	if rows < 1 {
		rows = 1
	}

	// 3. 调用historyAlarmService分页查询（DAO层直接分页）
	pageData, total, err := s.historyAlarmService.GetRealTimeAlarm(c, realTimeDTO.MridList, page, rows)
	if err != nil {
		return nil, err
	}

	// 4. 计算总页数
	var pages int64
	if total > 0 {
		pages = int64(math.Ceil(float64(total) / float64(rows)))
	} else {
		pages = 0
	}

	// 5. 构建分页结果
	dataList := make([]interface{}, len(pageData))
	for i, alarm := range pageData {
		dataList[i] = alarm
	}

	paginateVO := &api.PaginateVO{
		Page:  int(page),
		Rows:  int(rows),
		Total: int(total),
		Pages: int(pages),
		Data:  dataList,
	}

	return paginateVO, nil
}

func (s statisticAlarmService) GetRealTimeAlarmTotal(c *gin.Context, mridList []string) (*api.RealAlarmTotal, error) {
	// 1. 校验mridList是否为空
	if len(mridList) == 0 {
		return nil, errors.New("查询用户实时告警统计数据失败, mridList为空!")
	}

	// 2. 获取默认的时间范围
	startOfDayTimestamp := utils.GetDayOfStartTimeStamp()     // 获取当天开始时间戳
	endOfDayTimestamp := utils.GetDayOfEndTimeStamp()         // 获取当天结束时间戳
	startOfWeekTimestamp := utils.GetWeekOfStartTimeStamp()   // 获取当周开始时间戳
	endOfWeekTimestamp := utils.GetWeekOfEndTimeStamp()       // 获取当周结束时间戳
	startOfMonthTimestamp := utils.GetMonthOfStartTimeStamp() // 获取当月开始时间戳
	endOfMonthTimestamp := utils.GetMonthOfEndTimeStamp()     // 获取当月结束时间戳
	startOfYearTimestamp := utils.GetYearOfStartTimeStamp()   // 获取当年开始时间戳
	endOfYearTimestamp := utils.GetYearOfEndTimeStamp()       // 获取当年结束时间戳

	// 3. 直接调用historyAlarmService批量查询
	return s.historyAlarmService.GetRealTimeAlarmTotal(
		c,
		mridList,
		startOfDayTimestamp,
		endOfDayTimestamp,
		startOfWeekTimestamp,
		endOfWeekTimestamp,
		startOfMonthTimestamp,
		endOfMonthTimestamp,
		startOfYearTimestamp,
		endOfYearTimestamp,
	)
}
