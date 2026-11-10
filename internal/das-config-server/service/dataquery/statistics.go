package dataquery

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// statisticsService 统计数据服务实现
type statisticsService struct {
	dasConfigSrv   srv_interface.Service
	historyService srv_interface.HistoryService

	redisCli *redis.Redis
}

// NewStatisticsService 创建统计数据服务实例
func NewStatisticsService(srv srv_interface.Service) srv_interface.StatisticsService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &statisticsService{
		dasConfigSrv:   srv,
		historyService: srv.DataQueryService().HistoryService(),
		redisCli:       redisCli,
	}
}

// GetStateOfCharge 获取馈线下储能剩余电量和时间
// 参数 feeders: 馈线MRID列表
// 返回: 剩余电量和时间VO（剩余电量 = SOC × 容量，剩余时间 = 剩余电量 / 负荷功率）
func (s *statisticsService) GetStateOfCharge(ctx context.Context, feeders []string) (*dataquery_api.ChargeTimeVO, error) {
	photovoltaicVO := &dataquery_api.ChargeTimeVO{}

	// 1. 校验参数
	if len(feeders) == 0 {
		return photovoltaicVO, nil
	}

	// 2. 查询馈线下的储能设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "ledger_case").
		Where("feeder_mrid IN ?", feeders).
		Where("equipment_type = ?", equipment_type_enum.STORAGE.GetEquipmentTypeLabel()).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return photovoltaicVO, nil
	}

	// 3. 构建Redis查询键和容量Map
	ycSet := make(map[string]bool)
	capacityMap := make(map[string]string)

	xmlModelUtil := common.NewXmlModelUtil()

	for _, equipment := range equipmentList {
		// 添加SOC查询键
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC"] = true

		// 解析台账获取额定容量
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)

			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCapacity" {
						capacityMap[equipment.Mrid] = modelXML.Mrid
					}
				}
			}
		}
	}

	// 4. 批量查询Redis SOC数据
	ycKeys := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycKeys = append(ycKeys, key)
	}

	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)

	// 5. 计算总剩余电量
	var totalChargeState float64

	for _, equipment := range equipmentList {
		// 获取容量
		capacity, exists := capacityMap[equipment.Mrid]
		if !exists || capacity == "" {
			log.Errorf("未查询到%s额定容量", equipment.Name)
			continue
		}

		// 获取SOC数据
		socKey := DT_YC_KEY + equipment.Mrid + ":SOC"
		mapData, mapExists := ycMap[socKey]
		if !mapExists || mapData == nil {
			log.Errorf("未查询到%s SOC", equipment.Name)
			continue
		}

		// 校验质量码
		quality, qualityExists := mapData["quality"]
		if !qualityExists || quality == "0" {
			log.Errorf("%s SOC，质量码为0", equipment.Name)
			continue
		}

		// 获取SOC值
		value, valueExists := mapData["value"]
		if !valueExists || value == "" {
			log.Errorf("%s SOC，值为空", equipment.Name)
			continue
		}

		// 计算剩余电量：SOC × 容量 / 100
		socValue, err := strconv.ParseFloat(value, 64)
		if err != nil {
			log.Errorf("%s SOC，值解析失败: %v", equipment.Name, err)
			continue
		}

		capacityValue, err := strconv.ParseFloat(capacity, 64)
		if err != nil {
			log.Errorf("%s 额定容量解析失败: %v", equipment.Name, err)
			continue
		}

		chargeState := socValue * capacityValue / 100.0
		totalChargeState += chargeState
	}

	// 6. 设置剩余电量
	if totalChargeState == 0 {
		log.Error("查询的馈线下计算剩余电量为空")
		return photovoltaicVO, nil
	}

	totalChargeStatePtr := &totalChargeState
	photovoltaicVO.ChargeState = totalChargeStatePtr

	// 7. 查询馈线下的负荷功率
	resultData, err := s.GetRealPowerByFeeders(ctx, feeders)
	if err != nil {
		log.Errorf("查询馈线负荷功率失败: %v", err)
		return photovoltaicVO, nil
	}

	if resultData.LoadPac == 0 {
		log.Error("查询的馈线下计算负荷为空")
		return photovoltaicVO, nil
	}

	// 8. 计算剩余时间：剩余电量 / 负荷功率
	remainingTime := totalChargeState / resultData.LoadPac
	photovoltaicVO.TimeState = &remainingTime

	return photovoltaicVO, nil
}

// GetHomePageParams 获取首页新能源参数
// 参数 subregionMrid: 子区域MRID
// 返回: 首页新能源参数VO（当日发电量、累计发电量、消纳率、绿电占比）
func (s *statisticsService) GetHomePageParams(ctx context.Context, subregionMrid string) (*dataquery_api.HomeParamsVO, error) {
	vo := &dataquery_api.HomeParamsVO{}

	// 1. 查询子区域下的所有设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type").
		Where("subregion_mrid = ?", subregionMrid).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return vo, nil
	}

	// 2. 按设备类型分组
	equipmentMap := make(map[int][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[int(*equipment.EquipmentType)] = append(equipmentMap[int(*equipment.EquipmentType)], equipment)
		}
	}

	// 3. 构建Redis查询键
	ycSet := make(map[string]bool)

	for equipType, temp := range equipmentMap {
		for _, equipment := range temp {
			switch equipType {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				// 光伏日发电量和累计发电量
				ycSet[DT_YC_KEY+equipment.Mrid+":DWh"] = true
				ycSet[DT_YC_KEY+equipment.Mrid+":TotWh"] = true
			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				// 沼气日发电量和累计发电量
				ycSet[DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Day"] = true
				ycSet[DT_YC_KEY+equipment.Mrid+":SupWh_Tm"] = true
			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				// 风电日发电量和累计发电量
				ycSet[DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Day"] = true
				ycSet[DT_YC_KEY+equipment.Mrid+":Wh_Fan"] = true
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				// 配变正向和反向电量
				ycSet[DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Day"] = true
				ycSet[DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Day"] = true
			}
		}
	}

	ycKeys := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycKeys = append(ycKeys, key)
	}

	// 4. 批量查询Redis
	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)

	// 5. 初始化累加变量
	var photovoltaicDay, biogasDay, photovoltaicTotal, biogasTotal, supWh, revWh, windDay, windTotal *float64

	// 6. 遍历Redis数据累加各项数值
	for key, data := range ycMap {
		if data == nil {
			continue
		}

		switch {
		case strings.Contains(key, ":DWh"):
			// 光伏日发电量
			photovoltaicDay = s.getDtDoubleValue(ycMap, key, photovoltaicDay)
		case strings.Contains(key, ":SupWh_Tm_Day"):
			// 沼气日发电量
			biogasDay = s.getDtDoubleValue(ycMap, key, biogasDay)
		case strings.Contains(key, ":TotWh"):
			// 光伏累计发电量
			photovoltaicTotal = s.getDtDoubleValue(ycMap, key, photovoltaicTotal)
		case strings.Contains(key, ":SupWh_Tm"):
			// 沼气累计发电量
			biogasTotal = s.getDtDoubleValue(ycMap, key, biogasTotal)
		case strings.Contains(key, ":SupWh_Day"):
			// 配变正向电量
			supWh = s.getDtDoubleValue(ycMap, key, supWh)
		case strings.Contains(key, ":RevWh_Day"):
			// 配变反向电量
			revWh = s.getDtDoubleValue(ycMap, key, revWh)
		case strings.Contains(key, ":Wh_Fan_Day"):
			// 风电日发电量
			windDay = s.getDtDoubleValue(ycMap, key, windDay)
		case strings.Contains(key, ":Wh_Fan"):
			// 风电累计发电量
			windTotal = s.getDtDoubleValue(ycMap, key, windTotal)
		}
	}

	// 7. 计算首页参数
	dayPower := converter.Float64Value(photovoltaicDay) + converter.Float64Value(biogasDay) + converter.Float64Value(windDay)
	totalPower := converter.Float64Value(photovoltaicTotal) + converter.Float64Value(biogasTotal) + converter.Float64Value(windTotal)

	// 设置当日新能源发电量
	if dayPower > 0 {
		vo.DayPower = &dayPower
	}

	// 设置累计新能源发电量
	if totalPower > 0 {
		vo.TotalPower = &totalPower
	}

	// 计算新能源本地消纳率
	// 公式：(今日新能源发电量 - 今日系统下所有台区变压器反向电量) / 今日新能源发电量 × 100
	if dayPower == 0 || dayPower < converter.Float64Value(revWh) {
		hundred := 100.0
		vo.ConsumeRate = &hundred
	} else {
		consumeRate := (dayPower - converter.Float64Value(revWh)) / dayPower * 100
		vo.ConsumeRate = &consumeRate
	}

	// 计算绿电供应占比
	// 公式：今日新能源发电量 / (今日新能源发电量 + 系统下所有台区变压器正向电量) × 100
	if dayPower == 0 {
		zero := 0.0
		vo.GreenSupplyRate = &zero
	} else {
		greenSupplyRate := dayPower / (dayPower + converter.Float64Value(supWh)) * 100
		vo.GreenSupplyRate = &greenSupplyRate
	}

	return vo, nil
}

// BiogasStationInfo 查询用户沼气电站详细信息
// 参数 userMrid: 用户MRID
// 返回: 沼气电站运行信息（状态、功率、发电量等）
func (s *statisticsService) BiogasStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error) {
	photovoltaicVO := &dataquery_api.PhotovoltaicStationVO{}

	// 1. 查询用户下的所有沼气设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("electricity_user_mrid = ? AND equipment_type = ?", userMrid, equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return photovoltaicVO, nil
	}

	// 2. 构建Redis查询键
	yxSet := make(map[string]bool)
	ycSet := make(map[string]bool)
	stsSet := make(map[string]bool)
	calcSet := make(map[string]bool)

	for _, equipment := range equipmentList {
		yxSet[DT_YX_KEY+equipment.Mrid+":Comm_Failure"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":TotW"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SupWh_Tm"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Day"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Month"] = true
		calcSet[IOT_KEY+equipment.Mrid] = true
	}

	yxKeys := make([]string, 0, len(yxSet))
	for key := range yxSet {
		yxKeys = append(yxKeys, key)
	}

	ycKeys := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycKeys = append(ycKeys, key)
	}

	stsKeys := make([]string, 0, len(stsSet))
	for key := range stsSet {
		stsKeys = append(stsKeys, key)
	}

	calcKeys := make([]string, 0, len(calcSet))
	for key := range calcSet {
		calcKeys = append(calcKeys, key)
	}

	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)
	weekMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, stsKeys)
	statusMap, _ := utils.PipGetData2Map(ctx, s.redisCli.Client, calcKeys)

	// 4. 累加各项数据
	var active, dayPower, weekPower, monthPower, sumPower *float64
	var status int
	for _, equipment := range equipmentList {
		// 有功功率
		active = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", active)

		// 日发电量
		dayPower = s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Day", dayPower)

		// 周发电量
		weekPower = s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Week", weekPower)

		// 月发电量
		monthPower = s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Month", monthPower)

		// 累计发电量
		sumPower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":SupWh_Tm", sumPower)

		// 运行状态
		status = s.getDtIntegerValuePlus(statusMap, IOT_KEY+equipment.Mrid, status)
	}
	// 5. 设置状态
	if status > 0 {
		runningStatus := 1
		photovoltaicVO.Status = runningStatus
	} else {
		stopStatus := 0
		photovoltaicVO.Status = stopStatus
	}

	// 6. 设置功率和发电量数据
	photovoltaicVO.ActivePower = converter.Float64Value(active)

	// 日发电量
	if dayPower != nil {
		photovoltaicVO.TodayPower = converter.Float64Value(dayPower)
	}

	// 月发电量 = 月发电量 + 日发电量
	if monthPower != nil && dayPower != nil {
		monthTotal := *monthPower + *dayPower
		photovoltaicVO.MonthPower = monthTotal
	} else if monthPower != nil {
		photovoltaicVO.MonthPower = converter.Float64Value(monthPower)
	} else if dayPower != nil {
		photovoltaicVO.MonthPower = converter.Float64Value(dayPower)
	}

	// 累计发电量
	photovoltaicVO.SumPower = converter.Float64Value(sumPower)

	// 周发电量 = 周发电量 + 日发电量
	if weekPower != nil && dayPower != nil {
		weekTotal := *weekPower + *dayPower
		photovoltaicVO.WeekPower = weekTotal
	} else if weekPower != nil {
		photovoltaicVO.WeekPower = converter.Float64Value(weekPower)
	} else if dayPower != nil {
		photovoltaicVO.WeekPower = converter.Float64Value(dayPower)
	}

	// 7. 数据修正：如果周发电数据大于月发电数据，将周数据置为月数据
	if photovoltaicVO.WeekPower > photovoltaicVO.MonthPower {
		photovoltaicVO.WeekPower = photovoltaicVO.MonthPower
	}

	return photovoltaicVO, nil
}

func (s *statisticsService) WindStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error) {
	photovoltaicVO := &dataquery_api.PhotovoltaicStationVO{}

	// 1. 查询用户下的所有风电设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("electricity_user_mrid = ? AND equipment_type = ?", userMrid, equipment_type_enum.WIND.GetEquipmentTypeLabel()).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return photovoltaicVO, nil
	}
	// 2. 构建Redis查询键
	yxSet := make(map[string]bool)
	ycSet := make(map[string]bool)
	stsSet := make(map[string]bool)
	clcSet := make(map[string]bool)

	for _, equipment := range equipmentList {
		clcSet[IOT_KEY+equipment.Mrid] = true
		yxSet[DT_YX_KEY+equipment.Mrid+":Running"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Out_W_Fan"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Wh_Fan"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Day"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Month"] = true
	}

	yxKeys := make([]string, 0, len(yxSet))
	for key := range yxSet {
		yxKeys = append(yxKeys, key)
	}

	ycKeys := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycKeys = append(ycKeys, key)
	}

	stsKeys := make([]string, 0, len(stsSet))
	for key := range stsSet {
		stsKeys = append(stsKeys, key)
	}

	clcKeys := make([]string, 0, len(clcSet))
	for key := range clcSet {
		clcKeys = append(clcKeys, key)
	}

	// 3. 批量查询Redis
	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)
	weekMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, stsKeys)
	clcMap, _ := utils.PipGetData2Map(ctx, s.redisCli.Client, clcKeys)
	// 4. 累加各项数据
	var active, dayPower, weekPower, monthPower, sumPower *float64
	var status int

	for _, equipment := range equipmentList {
		// 有功功率
		active = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Out_W_Fan", active)

		// 日发电量
		dayPower = s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Day", dayPower)

		// 周发电量
		weekPower = s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Week", weekPower)

		// 月发电量
		monthPower = s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Wh_Fan_Month", monthPower)

		// 累计发电量
		sumPower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Wh_Fan", sumPower)

		// 运行状态
		status = s.getDtIntegerValuePlus(clcMap, IOT_KEY+equipment.Mrid, status)
	}
	// 5. 设置状态
	if status > 0 {
		runningStatus := 1
		photovoltaicVO.Status = runningStatus
	} else {
		stopStatus := 0
		photovoltaicVO.Status = stopStatus
	}

	// 6. 设置功率和发电量数据
	photovoltaicVO.ActivePower = converter.Float64Value(active)

	// 日发电量
	if dayPower != nil {
		photovoltaicVO.TodayPower = converter.Float64Value(dayPower)
	}

	// 月发电量 = 月发电量 + 日发电量
	if monthPower != nil && dayPower != nil {
		monthTotal := *monthPower + *dayPower
		photovoltaicVO.MonthPower = monthTotal
	} else if monthPower != nil {
		photovoltaicVO.MonthPower = converter.Float64Value(monthPower)
	} else if dayPower != nil {
		photovoltaicVO.MonthPower = converter.Float64Value(dayPower)
	}

	// 累计发电量
	photovoltaicVO.SumPower = converter.Float64Value(sumPower)

	// 周发电量 = 周发电量 + 日发电量
	if weekPower != nil && dayPower != nil {
		weekTotal := *weekPower + *dayPower
		photovoltaicVO.WeekPower = weekTotal
	} else if weekPower != nil {
		photovoltaicVO.WeekPower = converter.Float64Value(weekPower)
	} else if dayPower != nil {
		photovoltaicVO.WeekPower = converter.Float64Value(dayPower)
	}

	// 7. 数据修正：如果周发电数据大于月发电数据，将周数据置为月数据
	if photovoltaicVO.WeekPower > photovoltaicVO.MonthPower {
		photovoltaicVO.WeekPower = photovoltaicVO.MonthPower
	}

	return photovoltaicVO, nil
}

// GetCourtsListByType 按设备类型获取台区列表
// 参数 feederId: 馈线MRID（可选）
// 参数 equipmentType: 设备类型（必填，对所有类型生效）
// 返回: 台区列表
func (s *statisticsService) GetCourtsListByType(ctx context.Context, feederId string, equipmentType string) ([]*tbaseradioarea.TBaseRadioArea, error) {
	areaList := make([]*tbaseradioarea.TBaseRadioArea, 0)

	// 1. 查询设备列表
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("radio_area_mrid")

	// 如果指定了馈线ID，则过滤
	if feederId != "" {
		query = query.Where("feeder_mrid = ?", feederId)
	}

	// 如果指定了设备类型，则过滤（对所有类型生效）
	if equipmentType != "" {
		query = query.Where("equipment_type = ?", equipment_type_enum.EquipmentTypeEnum(equipmentType).GetEquipmentTypeLabel())
	}

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return areaList, nil
	}

	// 2. 提取台区MRID列表（去重+过滤空值）
	radioAreaMridSet := make(map[string]bool)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			radioAreaMridSet[*equipment.RadioAreaMrid] = true
		}
	}

	// 3. 查询台区列表
	if len(radioAreaMridSet) > 0 {
		radioAreaMrids := make([]string, 0, len(radioAreaMridSet))
		for mrid := range radioAreaMridSet {
			radioAreaMrids = append(radioAreaMrids, mrid)
		}

		if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Where("mrid IN ?", radioAreaMrids).
			Find(&areaList).Error; err != nil {
			return nil, err
		}
	}

	return areaList, nil
}

// GetCourtsList 获取台区列表
// 参数 feederId: 馈线MRID（可选）
// 参数 equipmentType: 设备类型（只针对光伏类型）
// 返回: 台区列表
func (s *statisticsService) GetCourtsList(ctx context.Context, feederId string, equipmentType string) ([]*tbaseradioarea.TBaseRadioArea, error) {
	areaList := make([]*tbaseradioarea.TBaseRadioArea, 0)
	if equipmentType == "" {
		return areaList, nil
	}
	// 1. 查询设备列表
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("radio_area_mrid")

	if feederId != "" {
		query = query.Where("feeder_mrid = ?", feederId)
	}

	if equipmentType == string(equipment_type_enum.PHOTOVOLTAIC) {
		query = query.Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel())
	}

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return areaList, nil
	}

	// 2. 提取台区MRID列表（去重+过滤空值）
	radioAreaMridSet := make(map[string]bool)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			radioAreaMridSet[*equipment.RadioAreaMrid] = true
		}
	}

	// 3. 查询台区列表
	if len(radioAreaMridSet) > 0 {
		radioAreaMrids := make([]string, 0, len(radioAreaMridSet))
		for mrid := range radioAreaMridSet {
			radioAreaMrids = append(radioAreaMrids, mrid)
		}

		if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Where("mrid IN ?", radioAreaMrids).
			Find(&areaList).Error; err != nil {
			return nil, err
		}
	}

	return areaList, nil
}

func (s *statisticsService) PowerLineBySubregion(ctx context.Context, beginTime, endTime, subregionMrid, stationMrid, feederMrid, radioAreaMrid string) (*dataquery_api.HistoryPowerLineVO, error) {
	res := &dataquery_api.HistoryPowerLineVO{}

	// 定义查询任务
	type queryTask struct {
		name          string
		equipmentType equipment_type_enum.EquipmentTypeEnum
		result        *[]*dataquery_api.HistoryRecordData
	}

	tasks := []queryTask{
		{"transformer", equipment_type_enum.TRANSFORMER, &res.TransformerLine},
		{"photovoltaic", equipment_type_enum.PHOTOVOLTAIC, &res.PhotovoltaicLine},
		{"storage", equipment_type_enum.STORAGE, &res.StorageLine},
		{"charging", equipment_type_enum.CHARGING, &res.ChargingLine},
		{"biogas", equipment_type_enum.BIOGAS, &res.BiogasLine},
		{"load", equipment_type_enum.NORMAL_LOAD, &res.LoadLine},
	}

	// 并发执行查询
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, task := range tasks {
		wg.Add(1)
		go func(t queryTask) {
			defer wg.Done()

			line, err := s.PowerLineByCondition(
				ctx, beginTime, endTime, subregionMrid, feederMrid, stationMrid, radioAreaMrid,
				t.equipmentType,
			)
			if err == nil && line != nil {
				mu.Lock()
				*t.result = line
				mu.Unlock()
			}
		}(task)
	}

	wg.Wait()
	return res, nil
}

// GetHistoryPowerByFeeders 按馈线查询历史功率曲线
// 参数 beginTime: 开始时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 endTime: 结束时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 feeders: 馈线MRID列表
// 参数 equipmentType: 设备类型
// 返回: 按时间排序的历史功率数据
func (s *statisticsService) GetHistoryPowerByFeeders(ctx context.Context, beginTime, endTime string, feeders []string, equipmentType equipment_type_enum.EquipmentTypeEnum) ([]*dataquery_api.HistoryRecordData, error) {
	// 1. 校验馈线参数
	if len(feeders) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}

	// 2. 校验时间格式
	if !utils.IsLegalDateTime(beginTime) {
		return nil, fmt.Errorf("开始时间格式不正确,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}

	if !utils.IsLegalDateTime(endTime) {
		return nil, fmt.Errorf("结束时间格式不正确,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}

	// 3. 时间转换为时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)

	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}

	// 4. 确定Redis键后缀和查询逻辑
	key := ":TotW"
	var mrids []string

	if equipmentType != equipment_type_enum.NORMAL_LOAD {
		// 非负荷类型：查询设备
		switch equipmentType {
		case equipment_type_enum.STORAGE:
			key = ":TotW_SE"
		case equipment_type_enum.CHARGING:
			key = ":ChaW"
		case equipment_type_enum.WIND:
			key = ":Out_W_Fan"
		default:
			key = ":TotW"
		}

		// 查询设备
		var equipmentList []*tbaseequipment.TBaseEquipment
		query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipment.TBaseEquipment{}).
			Select("mrid").
			Where("feeder_mrid IN ?", feeders)

		// 如果指定了设备类型，则过滤
		if equipmentType != "" {
			query = query.Where("equipment_type = ?", equipmentType.GetEquipmentTypeLabel())
		}

		if err := query.Find(&equipmentList).Error; err != nil {
			return nil, err
		}

		if len(equipmentList) == 0 {
			return []*dataquery_api.HistoryRecordData{}, nil
		}

		// 提取MRID列表
		mrids = make([]string, 0, len(equipmentList))
		for _, equipment := range equipmentList {
			mrids = append(mrids, equipment.Mrid)
		}
	} else {
		// 负荷单独处理：查询台区
		key = ":loadPac"

		var radioAreaList []*tbaseradioarea.TBaseRadioArea
		query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Select("mrid").
			Where("feeder_mrid IN ?", feeders)

		if err := query.Find(&radioAreaList).Error; err != nil {
			return nil, err
		}

		if len(radioAreaList) == 0 {
			return []*dataquery_api.HistoryRecordData{}, nil
		}

		// 提取MRID列表
		mrids = make([]string, 0, len(radioAreaList))
		for _, radioArea := range radioAreaList {
			mrids = append(mrids, radioArea.Mrid)
		}
	}

	// 5. 构建完整的Redis键列表
	mridList := make([]string, 0, len(mrids))
	for _, mrid := range mrids {
		mridList = append(mridList, mrid+key)
	}

	// 6. 查询历史数据
	historyYc, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	// 7. 合并所有历史数据
	data := make([]*dataquery_api.HistoryRecordData, 0)
	for _, vo := range historyYc {
		data = append(data, vo.Data...)
	}

	// 8. 按时间戳合并相同时间点的数据
	result := s.merge(data)

	// 9. 按时间排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Time < result[j].Time
	})

	return result, nil
}

// GetConvergeData 获取台区聚合数据
func (s *statisticsService) GetConvergeData(ctx context.Context, ids []string) ([]*dataquery_api.ConvergeData, error) {
	list := make([]*dataquery_api.ConvergeData, 0)
	// 1. 如果 ids 为空，直接返回
	if len(ids) == 0 {
		return list, nil
	}
	// 2. 查询设备、台区分类
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IN ?", ids)

	// 获取所有设备类型标签
	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 如果设备列表为空，直接返回
	if len(equipmentList) == 0 {
		return list, nil
	}
	// 按台区MRID分组
	listMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			listMap[*equipment.RadioAreaMrid] = append(listMap[*equipment.RadioAreaMrid], equipment)
		}
	}
	// 3. 查询实时数据，光储充分类
	ycKeys := make(map[string]struct{})
	for _, equipment := range equipmentList {
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":ChaW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":Out_W_Fan"] = struct{}{}
	}

	ycKeyList := make([]string, 0, len(ycKeys))
	for key := range ycKeys {
		ycKeyList = append(ycKeyList, key)
	}
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeyList)
	if err != nil {
		return nil, err
	}
	// 4. 按台区聚合数据
	for key, equipments := range listMap {
		data := &dataquery_api.ConvergeData{
			Mrid: key,
		}

		// 如果光储充这些类型的功率不同，可以按类型进行匹配
		// 如果有类型相同，需要按照类型分类，再进行匹配
		for _, equipment := range equipments {
			equipType := equipment.EquipmentType
			if equipType == nil {
				continue
			}

			switch int(*equipType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				// 光伏
				ycKey := DT_YC_KEY + equipment.Mrid + ":TotW"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Photovoltaic += value
				}

			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				// 沼气
				ycKey := DT_YC_KEY + equipment.Mrid + ":TotW"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Biogas += value
				}

			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				// 变压器
				ycKey := DT_YC_KEY + equipment.Mrid + ":TotW"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Transformer += value
				}

			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				// 充电枪
				ycKey := DT_YC_KEY + equipment.Mrid + ":ChaW"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Charging += value
				}

			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				// 储能
				ycKey := DT_YC_KEY + equipment.Mrid + ":TotW_SE"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Storage += value
				}

			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				// 风机
				ycKey := DT_YC_KEY + equipment.Mrid + ":Out_W_Fan"
				if value, ok := utils.ParseYcFloatValue(ycMap, ycKey); ok {
					data.Wind += value
				}
			}
		}

		// 5. 计算负荷
		photovoltaic := data.Photovoltaic
		transformerPac := data.Transformer
		storage := data.Storage
		charging := data.Charging
		biogas := data.Biogas
		wind := data.Wind

		loadValue := photovoltaic + wind + transformerPac + storage + biogas - charging
		if loadValue > 0 {
			data.NormalLoad = loadValue
		} else {
			data.NormalLoad = 0
		}

		list = append(list, data)
	}

	return list, nil
}

// 更简洁的Go风格（功能等价）
func getPage[T any](list []*T, pageNum, pageSize int) []*T {
	if pageNum < 1 || pageSize < 1 || list == nil {
		return []*T{}
	}

	offset := (pageNum - 1) * pageSize
	if offset >= len(list) {
		return []*T{}
	}

	endIndex := offset + pageSize
	if endIndex > len(list) {
		endIndex = len(list)
	}

	// 使用切片拷贝，避免修改原数据
	result := make([]*T, endIndex-offset)
	copy(result, list[offset:endIndex])

	return result
}

// UserPowerLine 用户功率曲线查询-配网
func (s *statisticsService) UserPowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error) {

	// 3. 查询用户下的光储充等设备
	// 断路器（塑壳）代表用户关口总功率，与光储充等设备同时存在时会重复计算，不参与用户功率聚合
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "equipment_type").
		Where("electricity_user_mrid = ?", mrid).
		Where("equipment_type IS NULL OR equipment_type <> ?", equipment_type_enum.BREAKER.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}

	// 4. 构建MRID列表，按设备类型取对应的有功功率测点
	// 每台设备只取一个测点，避免同一设备多个测点被重复累加
	mridList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+powerKeySuffix(equipment.EquipmentType))
	}

	// 5. 查询历史数据
	historyYc, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	// 6. 合并所有历史数据
	data := make([]*dataquery_api.HistoryRecordData, 0)
	for _, vo := range historyYc {
		data = append(data, vo.Data...)
	}

	// 7. 按时间戳合并相同时间点的数据
	result := s.merge(data)

	// 8. 按时间排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Time < result[j].Time
	})

	return result, nil
}

// PhotovoltaicRadioLine 查询区域下各台区的光伏功率曲线
// 参数 beginTime: 开始时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 endTime: 结束时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 subregionMrid: 子区域MRID
// 返回: 按台区分组的光伏功率曲线列表
func (s *statisticsService) PhotovoltaicRadioLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.PhotoRadioLineVo, error) {
	// 1. 校验时间格式
	if !utils.IsLegalDateTime(beginTime) {
		return nil, fmt.Errorf("开始时间格式不正常,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}

	if !utils.IsLegalDateTime(endTime) {
		return nil, fmt.Errorf("结束时间格式不正常,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}

	// 2. 时间转换为时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)

	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}

	// 3. 查询区域下的所有光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "radio_area_mrid").
		Where("subregion_mrid = ?", subregionMrid).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 4. 查询区域下的所有台区（排除特定类型）
	var radioAreaList []*tbaseradioarea.TBaseRadioArea
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid", "name").
		Where("subregion_mrid = ?", subregionMrid)

	// 修改：查询 type 不在 typeList 中的数据
	if len(constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds) > 0 {
		query = query.Where("type NOT IN ? OR type IS NULL", constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds)
	}

	if err := query.Find(&radioAreaList).Error; err != nil {
		return nil, err
	}

	if len(radioAreaList) == 0 || len(equipmentList) == 0 {
		return []*dataquery_api.PhotoRadioLineVo{}, nil
	}

	// 5. 将设备按台区分组
	equipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			equipmentMap[*equipment.RadioAreaMrid] = append(equipmentMap[*equipment.RadioAreaMrid], equipment)
		}
	}

	// 6. 将所有台区组装成map，便于查找
	radioAreaMap := make(map[string]*tbaseradioarea.TBaseRadioArea)
	for _, radioArea := range radioAreaList {
		radioAreaMap[radioArea.Mrid] = radioArea
	}

	// 7. 遍历所有台区，获取台区下的光伏曲线
	result := make([]*dataquery_api.PhotoRadioLineVo, 0, len(equipmentMap))

	for radioAreaMrid, equipments := range equipmentMap {
		// 构建MRID列表
		mridList := make([]string, 0, len(equipments))
		for _, equipment := range equipments {
			mridList = append(mridList, equipment.Mrid+":TotW")
		}

		// 查询历史数据
		historyYc, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
		if err != nil {
			log.Warnf("查询台区%s的光伏曲线失败: %v", radioAreaMrid, err)
			continue
		}

		// 合并所有历史数据
		data := make([]*dataquery_api.HistoryRecordData, 0)
		for _, vo := range historyYc {
			data = append(data, vo.Data...)
		}

		// 按时间戳合并相同时间点的数据
		resultData := s.merge(data)

		// 按时间排序
		sort.Slice(resultData, func(i, j int) bool {
			return resultData[i].Time < resultData[j].Time
		})

		// 构建台区光伏曲线VO
		photoRadioLineVo := &dataquery_api.PhotoRadioLineVo{
			RadioAreaMrid:         radioAreaMrid,
			HistoryRecordDataList: resultData,
		}

		// 设置台区名称
		if radioArea, exists := radioAreaMap[radioAreaMrid]; exists {
			photoRadioLineVo.RadioAreaName = radioArea.Name
		} else {
			log.Errorf("该台区不存在：%s，请检查配置是否正确！", radioAreaMrid)
			continue
		}

		result = append(result, photoRadioLineVo)
	}

	return result, nil
}

// TransformerPowerLine 配变功率曲线查询-配网
func (s *statisticsService) TransformerPowerLine(ctx context.Context, beginTime, endTime, lineId string) ([]*dataquery_api.HistoryRecordData, error) {
	if !utils.IsLegalDateTime(beginTime) {
		return nil, fmt.Errorf("开始时间格式不正确,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}
	if !utils.IsLegalDateTime(endTime) {
		return nil, fmt.Errorf("结束时间格式不正确,只支持格式为:%s", utils.NORM_DATETIME_PATTERN)
	}
	if utils.DateToDayTimestamp(beginTime) > utils.DateToDayTimestamp(endTime) {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid").
		Where("feeder_mrid = ?", lineId).
		Where("equipment_type = ?", equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	if len(equipmentList) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}

	mridList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+":TotW")
	}
	history, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}
	data := make([]*dataquery_api.HistoryRecordData, 0)
	for _, records := range history {
		data = append(data, records.Data...)
	}
	result := s.merge(data)
	sort.Slice(result, func(i, j int) bool { return result[i].Time < result[j].Time })
	return result, nil
}

// PowerLineByCondition 按条件查询功率曲线-配网
// 参数 beginTime: 开始时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 endTime: 结束时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 subregionMrid: 子区域MRID
// 参数 stationMrid: 厂站MRID
// 参数 feederMrid: 馈线MRID
// 参数 radioAreaMrid: 台区MRID
// 参数 equipmentType: 设备类型枚举
// 返回: 按时间排序的功率历史数据
func (s *statisticsService) PowerLineByCondition(ctx context.Context, beginTime, endTime, subregionMrid, stationMrid, feederMrid, radioAreaMrid string, equipmentType equipment_type_enum.EquipmentTypeEnum) ([]*dataquery_api.HistoryRecordData, error) {
	result := make([]*dataquery_api.HistoryRecordData, 0)

	// 如果设备类型为空，返回空结果
	if equipmentType == "" {
		return result, nil
	}

	// 1. 根据设备类型确定Redis键后缀和查询逻辑
	var key string
	var mrids []string

	if equipmentType != equipment_type_enum.NORMAL_LOAD {
		// 非负荷类型：查询设备
		switch equipmentType {
		case equipment_type_enum.STORAGE:
			key = ":TotW_SE" // 储能
		case equipment_type_enum.CHARGING:
			key = ":ChaW" // 充电枪
		case equipment_type_enum.WIND:
			key = ":Out_W_Fan" // 风机
		default:
			key = ":TotW" // 默认（光伏等）
		}

		// 构建设备查询条件
		query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipment.TBaseEquipment{}).
			Select("mrid")

		if subregionMrid != "" {
			query = query.Where("subregion_mrid = ?", subregionMrid)
		}
		if stationMrid != "" {
			query = query.Where("station_mrid = ?", stationMrid)
		}
		if feederMrid != "" {
			query = query.Where("feeder_mrid = ?", feederMrid)
		}
		if radioAreaMrid != "" {
			query = query.Where("radio_area_mrid = ?", radioAreaMrid)
		}

		// 添加设备类型条件
		query = query.Where("equipment_type = ?", equipmentType.GetEquipmentTypeLabel())

		// 查询设备
		var equipmentList []*tbaseequipment.TBaseEquipment
		if err := query.Find(&equipmentList).Error; err != nil {
			return nil, err
		}

		if len(equipmentList) == 0 {
			return result, nil
		}

		// 提取mrid列表
		mrids = make([]string, 0, len(equipmentList))
		for _, equipment := range equipmentList {
			mrids = append(mrids, equipment.Mrid)
		}

	} else {
		// 负荷类型：查询台区
		key = ":loadPac"

		// 构建台区查询条件
		query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Select("mrid")

		if subregionMrid != "" {
			query = query.Where("subregion_mrid = ?", subregionMrid)
		}
		if stationMrid != "" {
			query = query.Where("station_mrid = ?", stationMrid)
		}
		if feederMrid != "" {
			query = query.Where("feeder_mrid = ?", feederMrid)
		}
		if radioAreaMrid != "" {
			query = query.Where("mrid = ?", radioAreaMrid)
		}

		// 查询台区
		var radioAreaList []*tbaseradioarea.TBaseRadioArea
		if err := query.Find(&radioAreaList).Error; err != nil {
			return nil, err
		}

		if len(radioAreaList) == 0 {
			return result, nil
		}

		// 提取mrid列表
		mrids = make([]string, 0, len(radioAreaList))
		for _, area := range radioAreaList {
			mrids = append(mrids, area.Mrid)
		}
	}

	// 2. 构建完整的Redis键列表（mrid + key后缀）
	mridList := make([]string, 0, len(mrids))
	for _, mrid := range mrids {
		mridList = append(mridList, mrid+key)
	}

	// 3. 查询历史数据
	historyYc, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	// 4. 合并所有历史数据
	data := make([]*dataquery_api.HistoryRecordData, 0)
	for _, vo := range historyYc {
		data = append(data, vo.Data...)
	}

	// 5. 按时间戳合并相同时间点的数据
	result = s.merge(data)

	// 6. 按时间排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Time < result[j].Time
	})

	return result, nil
}

func (s *statisticsService) GetConventionLoadLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.HistoryRecordData, error) {
	// 2. 时间转换为毫秒时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	if beginTimeMs == 0 {
		return nil, fmt.Errorf("开始时间格式不正常,只支持格式为:2006-01-02 15:04:05")

	}
	endTimeMs := utils.DateToDayTimestamp(endTime)
	if endTimeMs == 0 {
		return nil, fmt.Errorf("结束时间格式不正常,只支持格式为:2006-01-02 15:04:05")
	}
	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}
	// 4. 一次性查询所有设备（智能测量开关、塑壳断路器MD、塑壳断路器HD）
	var equipmentList []*tbaseequipment.TBaseEquipment
	aliasConst := constant_cache.GetAliasNameConstant()
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "equipment_smalltype", "subregion_mrid").
		Where("subregion_mrid = ?", subregionMrid).
		Where("equipment_smalltype IN ?", []int64{
			aliasConst.SmartMeasuringSwitchType,
			aliasConst.BreakerMDType,
			aliasConst.BreakerHYType,
		})

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 5. 在内存中按设备类型分组
	equipmentListSwitch := make([]*tbaseequipment.TBaseEquipment, 0)
	equipmentListBreakerMD := make([]*tbaseequipment.TBaseEquipment, 0)
	equipmentListBreakerHD := make([]*tbaseequipment.TBaseEquipment, 0)

	for _, equipment := range equipmentList {
		if equipment.EquipmentSmalltype == nil {
			continue
		}
		switch *equipment.EquipmentSmalltype {
		case aliasConst.SmartMeasuringSwitchType:
			equipmentListSwitch = append(equipmentListSwitch, equipment)
		case aliasConst.BreakerMDType:
			equipmentListBreakerMD = append(equipmentListBreakerMD, equipment)
		case aliasConst.BreakerHYType:
			equipmentListBreakerHD = append(equipmentListBreakerHD, equipment)
		}
	}
	// 合并塑壳断路器HD到MD列表
	if len(equipmentListBreakerHD) > 0 {
		equipmentListBreakerMD = append(equipmentListBreakerMD, equipmentListBreakerHD...)
	}

	// 7. 获取智能测量开关的功率曲线
	var smart []*dataquery_api.HistoryRecordData
	if len(equipmentListSwitch) > 0 {
		// 构建MRID列表
		mridListSwitch := make([]string, 0, len(equipmentListSwitch))
		for _, equipment := range equipmentListSwitch {
			mridListSwitch = append(mridListSwitch, equipment.Mrid+":TotW")
		}

		// 查询历史数据
		historyYcSwitch, err := s.historyService.GetHistoryRecordVoList(ctx, mridListSwitch, beginTime, endTime)
		if err != nil {
			log.Errorf("查询智能测量开关历史数据失败: %v", err)
		} else {
			// 合并所有数据
			dataSwitch := make([]*dataquery_api.HistoryRecordData, 0)
			for _, vo := range historyYcSwitch {
				dataSwitch = append(dataSwitch, vo.Data...)
			}

			// 合并同类时间戳的数据
			smart = s.mergeConvention(dataSwitch)

			// 按时间排序
			sort.Slice(smart, func(i, j int) bool {
				return smart[i].Time < smart[j].Time
			})
		}
	} else {
		log.Infof("未查询到智能测量开关设备")
	}

	// 8. 获取塑壳断路器的功率曲线
	var breakerMD []*dataquery_api.HistoryRecordData
	if len(equipmentListBreakerMD) > 0 {
		// 构建MRID列表
		mridListBreaker := make([]string, 0, len(equipmentListBreakerMD))
		for _, equipment := range equipmentListBreakerMD {
			mridListBreaker = append(mridListBreaker, equipment.Mrid+":TotW")
		}

		// 查询历史数据
		historyYcBreaker, err := s.historyService.GetHistoryRecordVoList(ctx, mridListBreaker, beginTime, endTime)
		if err != nil {
			log.Errorf("查询塑壳断路器历史数据失败: %v", err)
		} else {
			// 合并所有数据
			dataBreaker := make([]*dataquery_api.HistoryRecordData, 0)
			for _, vo := range historyYcBreaker {
				dataBreaker = append(dataBreaker, vo.Data...)
			}

			// 合并同类时间戳的数据
			breakerMD = s.mergeConvention(dataBreaker)

			// 按时间排序
			sort.Slice(breakerMD, func(i, j int) bool {
				return breakerMD[i].Time < breakerMD[j].Time
			})
		}
	} else {
		log.Infof("未查询到塑壳断路器设备")
	}

	// 9. 集合减法运算（智能开关 - 塑壳断路器 = 常规负荷）
	result := s.subtractWithTimeMatch(smart, breakerMD)

	return result, nil
}

// mergeConvention 合并相同时间戳的历史数据（按时间聚合）
// 过滤掉value < 0的数据，对相同timeStr的数据进行value求和
func (s *statisticsService) mergeConvention(data []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	if len(data) == 0 {
		return []*dataquery_api.HistoryRecordData{}
	}

	// 1. 过滤掉 value < 0 的数据
	// 2. 按 timeStr 分组，相同的timeStr合并（value求和）
	timeMap := make(map[string]*dataquery_api.HistoryRecordData)

	for _, item := range data {
		// 过滤负值
		if item.Value < 0 {
			continue
		}

		// 按timeStr合并
		if existing, exists := timeMap[item.TimeStr]; exists {
			// 如果timeStr已存在，累加value
			existing.Value += item.Value
		} else {
			// 如果timeStr不存在，创建新记录
			newItem := dataquery_api.HistoryRecordData{
				Mrid:    item.Mrid,
				Time:    item.Time,
				TimeStr: item.TimeStr,
				Value:   item.Value,
			}
			timeMap[item.TimeStr] = &newItem
		}
	}

	// 3. 转换为结果列表
	result := make([]*dataquery_api.HistoryRecordData, 0, len(timeMap))
	for _, item := range timeMap {
		result = append(result, item)
	}

	return result
}

// subtractWithTimeMatch 两个时间序列的匹配运算（集合加法运算输出常规负荷）
// 如果list1为空返回list2，如果list2为空返回list1
// 对list1中的每个数据，查找list2中相同时间戳的数据进行value相加
// 如果相加结果<0，则设置为0
func (s *statisticsService) subtractWithTimeMatch(list1 []*dataquery_api.HistoryRecordData, list2 []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	// 1. 空列表处理
	if len(list1) == 0 {
		return list2
	}
	if len(list2) == 0 {
		return list1
	}

	// 2. 将list2转换为以time为Key的Map（重复时间戳取第一个）
	list2ByTime := make(map[int64]*dataquery_api.HistoryRecordData)
	for _, data := range list2 {
		if _, exists := list2ByTime[data.Time]; !exists {
			// 只保留第一个出现的数据
			list2ByTime[data.Time] = data
		}
	}

	// 3. 遍历list1，进行时间戳匹配和value计算
	result := make([]*dataquery_api.HistoryRecordData, 0, len(list1))

	for _, data1 := range list1 {
		newData := &dataquery_api.HistoryRecordData{
			Mrid:    data1.Mrid,
			Time:    data1.Time,
			TimeStr: data1.TimeStr,
		}

		// 检查时间戳是否匹配
		if data2, exists := list2ByTime[data1.Time]; exists {
			// 时间戳匹配，进行value相加
			temp := data1.Value + data2.Value

			// 如果相加结果<0，避免负数情况，赋值为0
			if temp < 0 {
				newData.Value = 0
			} else {
				newData.Value = temp
			}
		} else {
			// 不匹配时保留原值
			newData.Value = data1.Value
			log.Infof("时间戳 %d 未匹配到数据", data1.Time)
		}

		result = append(result, newData)
	}

	return result
}

// getDtDoubleValue 查询实时数据Double值并累加
// 参数 dtMap: Redis数据Map
// 参数 key: Redis键
// 参数 result: 当前累加结果（如果为nil则初始化）
// 返回: 累加后的结果
func (s *statisticsService) getDtDoubleValue(dtMap map[string]map[string]string, key string, result *float64) *float64 {
	// 使用已有的parseYcFloatValue函数（包含质量码校验）
	if value, ok := utils.ParseYcFloatValue(dtMap, key); ok {
		if result == nil {
			return &value
		}
		*result += value
		return result
	}

	return result
}

// getDtIntegerValuePlus 查询实时数据Integer值并累加
// 参数 dtMap: Redis数据Map（String类型值）
// 参数 key: Redis键
// 参数 result: 当前累加结果
// 返回: 累加后的结果
func (s *statisticsService) getDtIntegerValuePlus(dtMap map[string]string, key string, result int) int {
	if valueStr, exists := dtMap[key]; exists && valueStr != "" {
		if value, err := strconv.Atoi(valueStr); err == nil {
			result += value
		} else {
			log.Errorf("解析Integer值失败, key=%s, value=%s, err=%v", key, valueStr, err)
		}
	}

	return result
}

// getDtValue 从Redis数据中获取Double值并累加（通用版本）
// 参数 dtMap: Redis数据Map
// 参数 key: Redis键
// 参数 result: 当前累加结果
// 返回: 累加后的结果
func (s *statisticsService) getDtValue(dtMap map[string]map[string]string, key string, result *float64) *float64 {
	if data, exists := dtMap[key]; exists && data != nil {
		if valueStr, ok := data["value"]; ok && valueStr != "" {
			if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
				if result == nil {
					return &value
				}
				*result += value
				return result
			}
		}
	}

	return result
}

// merge 同一批多条测点历史数据聚合合并
// 1. 先按Mrid拆分成多条独立时序数组
// 2. 选出长度最短的时序作为时间基准列表
// 3. 只保留基准存在的TimeStr，所有测点同时间值累加
// 4. 返回顺序与最短基准时序完全一致
func (s *statisticsService) merge(data []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	if len(data) == 0 {
		return []*dataquery_api.HistoryRecordData{}
	}

	// 第一步：按Mrid分组，并且每组内部先按TimeStr去重求和（复用原有逻辑）
	groupMap := make(map[string][]*dataquery_api.HistoryRecordData)
	for _, item := range data {
		groupMap[item.Mrid] = append(groupMap[item.Mrid], item)
	}

	// 每组内部先合并相同时间戳
	var groups [][]*dataquery_api.HistoryRecordData
	for _, g := range groupMap {
		groups = append(groups, s.mergeSingleGroup(g))
	}

	if len(groups) == 0 {
		return []*dataquery_api.HistoryRecordData{}
	}

	// 第二步：找到条目数最短的一组作为时间基准
	baseIdx := 0
	minLen := len(groups[0])
	for i, g := range groups {
		if len(g) < minLen {
			minLen = len(g)
			baseIdx = i
		}
	}
	baseList := groups[baseIdx]

	// 第三步：把其他所有组构建 timeStr => value 映射
	type timeValueMap map[string]float64
	otherMaps := make([]timeValueMap, 0, len(groups)-1)
	for i, g := range groups {
		if i == baseIdx {
			continue
		}
		tm := make(timeValueMap)
		for _, v := range g {
			tm[v.TimeStr] = v.Value
		}
		otherMaps = append(otherMaps, tm)
	}

	// 第四步：遍历基准时间点，累加所有组对应value，保持基准顺序
	res := make([]*dataquery_api.HistoryRecordData, 0, len(baseList))
	for _, baseItem := range baseList {
		totalVal := baseItem.Value
		// 累加其他所有测点同一时间的值
		for _, m := range otherMaps {
			if val, ok := m[baseItem.TimeStr]; ok {
				totalVal += val
			}
		}

		res = append(res, &dataquery_api.HistoryRecordData{
			Mrid:    baseItem.Mrid, // 沿用基准测点编号，也可以固定为空/自定义
			Time:    baseItem.Time,
			TimeStr: baseItem.TimeStr,
			Value:   totalVal,
		})
	}

	return res
}

// mergeSingleGroup 单一组内相同TimeStr求和（原逻辑抽成私有方法）
func (s *statisticsService) mergeSingleGroup(data []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	timeMap := make(map[string]*dataquery_api.HistoryRecordData)
	for _, item := range data {
		if exist, ok := timeMap[item.TimeStr]; ok {
			exist.Value += item.Value
		} else {
			copyItem := &dataquery_api.HistoryRecordData{
				Mrid:    item.Mrid,
				Time:    item.Time,
				TimeStr: item.TimeStr,
				Value:   item.Value,
			}
			timeMap[item.TimeStr] = copyItem
		}
	}
	list := make([]*dataquery_api.HistoryRecordData, 0, len(timeMap))
	for _, v := range timeMap {
		list = append(list, v)
	}
	return list
}

func (s *statisticsService) GetRealPowerByFeeders(ctx context.Context, feeders []string) (*dataquery_api.StatisticsDataVO, error) {
	statisticsDataVO := &dataquery_api.StatisticsDataVO{}

	// 1. 查询馈线下的所有设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "radio_area_mrid").
		Where("feeder_mrid IN ?", feeders)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return statisticsDataVO, nil
	}
	// 2. 按台区分组设备
	areaMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			areaMap[*equipment.RadioAreaMrid] = append(areaMap[*equipment.RadioAreaMrid], equipment)
		}
	}
	// 3. 初始化累加变量
	var genPac, photovoltaicPac, storagePac, chargingPac, loadPac, biogasPac, transformerPac float64
	// 4. 遍历每个台区计算功率
	for _, equipments := range areaMap {
		vo := &dataquery_api.StatisticsDataVO{}

		// 构建Redis查询键
		ycSet := make(map[string]bool)
		for _, equipment := range equipments {
			// 光伏、配变、沼气
			ycSet[DT_YC_KEY+equipment.Mrid+":TotW"] = true
			// 充电枪
			ycSet[DT_YC_KEY+equipment.Mrid+":ChaW"] = true
			// 储能
			ycSet[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = true
		}

		ycKeys := make([]string, 0, len(ycSet))
		for key := range ycSet {
			ycKeys = append(ycKeys, key)
		}

		// 批量查询Redis
		ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)

		// 按设备类型分组
		typeMap := make(map[int][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range equipments {
			if equipment.EquipmentType != nil {
				typeMap[int(*equipment.EquipmentType)] = append(typeMap[int(*equipment.EquipmentType)], equipment)
			}
		}

		// 按类型聚合数据
		for equipmentType := range typeMap {
			var powerValue float64
			switch equipmentType {
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				powerValue = s.getValue(equipmentType, typeMap, ycMap)
				vo.TransformerPac = powerValue
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				powerValue = s.getValue(equipmentType, typeMap, ycMap)
				vo.PhotovoltaicPac = powerValue
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				powerValue = s.getValue(equipmentType, typeMap, ycMap)
				vo.StoragePac = powerValue
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				powerValue = s.getValue(equipmentType, typeMap, ycMap)
				vo.ChargingPac = powerValue
			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				powerValue = s.getValue(equipmentType, typeMap, ycMap)
				vo.BiogasPac = powerValue
			}
		}

		// 计算总发电功率
		genPacValue := vo.PhotovoltaicPac + vo.BiogasPac
		vo.GenPac = genPacValue

		// 计算负荷功率
		loadValue := vo.GenPac + vo.StoragePac + vo.TransformerPac - vo.ChargingPac
		if loadValue > 0 {
			vo.LoadPac = loadValue
		} else {
			zero := 0.0
			vo.LoadPac = zero
		}

		// 累加到总计
		genPac += vo.GenPac
		photovoltaicPac += vo.PhotovoltaicPac
		storagePac += vo.StoragePac
		biogasPac += vo.BiogasPac
		chargingPac += vo.ChargingPac
		transformerPac += vo.TransformerPac
		loadPac += vo.LoadPac
	}

	// 5. 设置聚合结果
	statisticsDataVO.LoadPac = loadPac
	statisticsDataVO.BiogasPac = biogasPac
	statisticsDataVO.ChargingPac = chargingPac
	statisticsDataVO.GenPac = genPac
	statisticsDataVO.StoragePac = storagePac
	statisticsDataVO.PhotovoltaicPac = photovoltaicPac
	statisticsDataVO.TransformerPac = transformerPac

	return statisticsDataVO, nil
}

// getValue 获取指定类型设备的功率值
// 参数 equipmentType: 设备类型
// 参数 typeMap: 按类型分组的设备Map
// 参数 ycMap: Redis数据Map
// 返回: 累加后的功率值
func (s *statisticsService) getValue(equipmentType int, typeMap map[int][]*tbaseequipment.TBaseEquipment, ycMap map[string]map[string]string) float64 {
	result := 0.0

	// 根据设备类型确定Redis键后缀
	identify := ":TotW"
	if equipmentType == equipment_type_enum.STORAGE.GetEquipmentTypeLabel() {
		identify = ":TotW_SE"
	} else if equipmentType == equipment_type_enum.CHARGING.GetEquipmentTypeLabel() {
		identify = ":ChaW"
	}

	// 遍历该类型的所有设备
	if equipments, exists := typeMap[equipmentType]; exists {
		for _, equipment := range equipments {
			key := DT_YC_KEY + equipment.Mrid + identify

			if data, dataExists := ycMap[key]; dataExists {
				// 判断质量码
				if quality, ok := data["quality"]; ok && quality == "0" {
					continue
				}

				// 获取功率值
				if valueStr, ok := data["value"]; ok && valueStr != "" {
					if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
						result += value
					}
				}
			}
		}
	}

	return result
}
