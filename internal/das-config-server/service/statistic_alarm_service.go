package service

import (
	"errors"
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"

	"math"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"github.com/gin-gonic/gin"
)

type statisticAlarmService struct {
	repo                      store.AlarmStatisticVORepository
	equipmentService          srv_interface.EquipmentService
	regionService             srv_interface.RegionService
	equipmentSmallTypeService srv_interface.EquipmentSmallTypeService
	historyAlarmService       srv_interface.HistoryAlarmService
	radioAreaErrorService     srv_interface.RadioAreaErrorService
}

// These identities are seeded by config migration V1.0.2__yfk_basedata_init.sql.
// Names and aliases are editable/localizable; they must not select business data.
// Deployments with independently assigned dictionary IDs must align that contract.
const (
	alarmSmallTypeSCM1A int64 = 33
	alarmSmallTypeSCM2A int64 = 100055
	alarmSmallTypeDTU   int64 = 35
	alarmSmallTypeFTU   int64 = 100018
)

func alarmRecordGroup(smallTypeID int64) (string, bool) {
	switch smallTypeID {
	case alarmSmallTypeSCM1A:
		return "SCU", true
	case alarmSmallTypeFTU:
		return "FTU", true
	case alarmSmallTypeDTU:
		return "DTU", true
	default:
		return "", false
	}
}

func isAlarmPageSmallType(smallTypeID int64) bool {
	switch smallTypeID {
	case alarmSmallTypeSCM1A, alarmSmallTypeSCM2A, alarmSmallTypeDTU:
		return true
	default:
		return false
	}
}

func newStatisticAlarmService(srv srv_interface.Service) srv_interface.StatisticAlarmService {
	return &statisticAlarmService{
		repo:                      srv.Store().AlarmStatisticVORepository(),
		equipmentService:          srv.EquipmentService(),
		regionService:             srv.RegionService(),
		equipmentSmallTypeService: srv.EquipmentSmallTypeService(),
		historyAlarmService:       srv.HistoryAlarmService(),
		radioAreaErrorService:     srv.RadioAreaErrorService(),
	}
}

func (s statisticAlarmService) RecordStatistic(c *gin.Context, equipmenttypeId string, subRegionMrid string) (map[string]int64, error) {
	// 1. 查询设备小类列表
	equipmentTypes, err := s.equipmentSmallTypeService.ListByEquipmentType(c, equipmenttypeId, "")
	if err != nil {
		return nil, err
	}

	// 2. 如果equipmentTypes为空，返回错误
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return nil, configerr.New(configerr.AlarmErrEquipmentSmallTypesRequired, bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true})
	}

	// 3. 初始化统计结果 map
	smallTypeStatistic := make(map[string]int64)

	// Select seeded identities while preserving the public SCU/FTU/DTU group keys.
	for _, equipmentSmalltypeDto := range equipmentTypes {
		if equipmentSmalltypeDto == nil {
			continue
		}
		group, selected := alarmRecordGroup(equipmentSmalltypeDto.Id)
		if !selected {
			continue
		}

		// 获取设备类型和设备小类ID
		equipmentType := equipmentSmalltypeDto.EquipmentType
		smalltypeId := equipmentSmalltypeDto.Id

		// 初始化该设备类型的统计值为0
		smallTypeStatistic[group] = 0

		// 如果 equipmentType 或 smalltypeId 为 nil，跳过
		if equipmentType == 0 || smalltypeId == 0 {
			continue
		}

		// 转换为 int64
		equipmentTypeInt64 := equipmentType
		smalltypeIdInt64 := smalltypeId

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
		smallTypeStatistic[group] = count
	}

	// 12. 返回统计结果
	return smallTypeStatistic, nil
}

func (s statisticAlarmService) PageRecord(c *gin.Context, page, rows int64, equipmenttypeId string, subRegionMrid string) ([]*api.AlarmStatisticDto, int64, int64, error) {
	// 1. 查询设备小类列表
	equipmentTypes, err := s.equipmentSmallTypeService.ListByEquipmentType(c, equipmenttypeId, "")
	if err != nil {
		return nil, 0, 0, err
	}

	// 2. 如果equipmentTypes为空，返回错误
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return nil, 0, 0, configerr.New(configerr.AlarmErrEquipmentSmallTypesRequired, bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true})
	}

	// 3. 收集所有符合条件的设备列表
	allEquipmentList := make([]*tbaseequipment.TBaseEquipment, 0)

	for _, equipmentSmalltypeDto := range equipmentTypes {
		if equipmentSmalltypeDto == nil || !isAlarmPageSmallType(equipmentSmalltypeDto.Id) {
			continue
		}

		// 获取设备类型和设备小类ID
		equipmentType := equipmentSmalltypeDto.EquipmentType
		smalltypeId := equipmentSmalltypeDto.Id

		// 如果 equipmentType 或 smalltypeId 为 nil，跳过
		if equipmentType == 0 || smalltypeId == 0 {
			continue
		}

		// 转换为 int64
		equipmentTypeInt64 := equipmentType
		smalltypeIdInt64 := smalltypeId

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
		if equipmentSmalltypeDto.Id != 0 {
			smallTypeMap[equipmentSmalltypeDto.Id] = equipmentSmalltypeDto.Name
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
		if equipmentVo, exists := equipmentMap[alarm.SecondEquipmentMrid]; exists {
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

func (s statisticAlarmService) AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error) {
	return s.repo.AlarmStatistic(c)
}

func (s statisticAlarmService) AlarmStatisticQuery(c *gin.Context, request *api.AlarmRequest) (*alarm_statistic.AlarmStatisticVO, error) {
	// 1. 解析时间参数
	var startTime, endTime int64
	var err error

	if request.StartTime != "" {
		startTime, err = utils.ParseDateTimeStringToLong(request.StartTime)
		if err != nil {
			return nil, configerr.Wrap(err, configerr.HistoryErrStartTimeInvalid, bizerr.ResponsePolicy{HTTPStatus: http.StatusBadRequest, Success: true})
		}
	}

	if request.EndTime != "" {
		endTime, err = utils.ParseDateTimeStringToLong(request.EndTime)
		if err != nil {
			return nil, configerr.Wrap(err, configerr.HistoryErrEndTimeInvalid, bizerr.ResponsePolicy{HTTPStatus: http.StatusBadRequest, Success: true})
		}
	}

	if request.StartTime != "" && request.EndTime != "" && startTime > endTime {
		return nil, configerr.New(configerr.HistoryErrTimeOrderInvalid, bizerr.ResponsePolicy{HTTPStatus: http.StatusBadRequest, Success: true})
	}

	// 2. 调用仓储层查询
	return s.repo.AlarmStatisticQuery(c, request.SubregionMrid, request.StationMrid, request.FeederMrid, request.RadioAreaMrid, startTime, endTime)
}

func (s statisticAlarmService) GetZoneAreaErrors(c *gin.Context, zoneAreaId string) ([]*alarm_statistic.ZoneAreaErrorVO, error) {
	return s.radioAreaErrorService.GetZoneAreaErrors(c, zoneAreaId)
}

func (s statisticAlarmService) GetZoneErrorStaticsByTime(c *gin.Context, dto *api.ZoneErrorDTO) ([]*alarm_statistic.ZoneAreaErrorVO, error) {
	return s.radioAreaErrorService.GetZoneErrorStaticsByTime(c, dto)
}

func (s statisticAlarmService) GetZoneAreaErrorsByTime(c *gin.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error) {
	return s.radioAreaErrorService.GetZoneAreaErrorsByTime(c, zoneAreaIds, startTime, endTime, errorType)
}

func (s statisticAlarmService) GetRealTimeAlarm(c *gin.Context, realTimeDTO *api.RealTimeDTO) (*api.PaginateVO, error) {
	// 1. 校验mridList是否为空
	if len(realTimeDTO.MridList) == 0 {
		return &api.PaginateVO{}, nil
	}

	// 2. 强制页码和页面大小合法
	page, rows := int64(1), int64(10)
	if realTimeDTO.Page != nil {
		page = max(1, int64(*realTimeDTO.Page))
	}
	if realTimeDTO.Rows != nil {
		rows = max(1, int64(*realTimeDTO.Rows))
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
