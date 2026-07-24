package dataquery

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"math"
	"strconv"
	"time"
)

type conventionLoadService struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

// NewConventionLoadService 创建常规负荷监视服务实例
func NewConventionLoadService(srv srv_interface.Service) srv_interface.ConventionLoadService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &conventionLoadService{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// equipmentTypeConfig 设备类型配置
type equipmentTypeConfig struct {
	storageType              int64
	windType                 int64
	biogasType               int64
	solarType                int64
	smartMeasuringSwitchType int64
	powerTransformerType     int64
	breakerHYType            int64
	breakerMDType            int64
}

// areaMetrics 台区指标
type areaMetrics struct {
	totalLoad               float64
	conventionLoad          float64
	todayUserLoad           float64
	todayNewEnergyPowerLoad float64
}

// areaMetricsInternal 内部计算指标
type areaMetricsInternal struct {
	totalLoad               float64
	conventionLoad          float64
	greenEnergyCapacity     float64
	totalNewEnergyPower     float64
	totalNewEnergyPowerLoad float64
	todayNewEnergyPowerLoad float64
	totalOffline            float64
	todayOffline            float64
	totalStorage            float64
	todayStorage            float64
}

// GetStaticsData 查看统计数据
func (s *conventionLoadService) GetStaticsData(ctx context.Context, subregionMrid string) (*dataquery_api.ConventionLoadDTO, error) {
	// 1. 获取设备类型常量
	aliasConst := constant_cache.GetAliasNameConstant()
	typeConfig := &equipmentTypeConfig{
		storageType:              aliasConst.StorageType,
		windType:                 aliasConst.WindType,
		biogasType:               aliasConst.BiogasPowerType,
		solarType:                aliasConst.SolarType,
		smartMeasuringSwitchType: aliasConst.SmartMeasuringSwitchType,
		powerTransformerType:     aliasConst.PowerTransformerType,
		breakerHYType:            aliasConst.BreakerHYType,
		breakerMDType:            aliasConst.BreakerMDType,
	}
	// 2. 查询子区域下的所有台区
	baseRadioAreas, err := s.getBaseRadioAreasBySubregion(ctx, subregionMrid)
	if err != nil {
		return nil, err
	}
	if len(baseRadioAreas) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该子区域下无台区")
	}

	// 3. 遍历台区计算各项指标
	var allTotalLoad, allConventionLoad, todayElectricity, todayGreenElectricity float64
	radioAreaLoadDTOS := make([]*dataquery_api.RadioAreaLoadDTO, 0, len(baseRadioAreas))

	for _, baseRadioArea := range baseRadioAreas {
		radioAreaLoadDTO, areaMetrics, err := s.processRadioArea(ctx, baseRadioArea, typeConfig)
		if err != nil {
			log.Errorf("处理台区%s失败: %v", baseRadioArea.Mrid, err)
			continue
		}
		if radioAreaLoadDTO == nil {
			continue
		}

		radioAreaLoadDTOS = append(radioAreaLoadDTOS, radioAreaLoadDTO)
		allTotalLoad += areaMetrics.totalLoad
		allConventionLoad += areaMetrics.conventionLoad
		todayElectricity += areaMetrics.todayUserLoad
		todayGreenElectricity += areaMetrics.todayNewEnergyPowerLoad
	}

	// 4. 构建返回结果
	conventionLoadDTO := s.buildConventionLoadDTO(
		subregionMrid,
		radioAreaLoadDTOS,
		allTotalLoad,
		allConventionLoad,
		todayElectricity,
		todayGreenElectricity,
	)

	return conventionLoadDTO, nil
}

// processRadioArea 处理单个台区
func (s *conventionLoadService) processRadioArea(
	ctx context.Context,
	baseRadioArea *tbaseradioarea.TBaseRadioArea,
	typeConfig *equipmentTypeConfig,
) (*dataquery_api.RadioAreaLoadDTO, *areaMetrics, error) {
	// 查询设备列表
	equipmentList, err := s.getEquipmentByRadioAreaMrid(ctx, baseRadioArea.Mrid)
	if err != nil {
		return nil, nil, errors.WithCode(code.ErrBusinessCode, "查询台区设备失败")
	}
	if len(equipmentList) == 0 {
		log.Infof("该台区%s无设备", baseRadioArea.Name)
		return nil, nil, nil
	}

	// 构建设备映射
	equipmentMap := s.buildEquipmentMap(equipmentList, baseRadioArea.Name, typeConfig)
	if len(equipmentMap) == 0 {
		return nil, nil, nil
	}

	// 构建 Redis Keys
	equipmentKeys := s.buildRedisKeys(equipmentMap, typeConfig)

	// 批量获取 Redis 数据
	equipmentMapString, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)
	if err != nil {
		return nil, nil, errors.WithCode(code.ErrBusinessCode, "批量获取Redis数据失败")
	}

	// 计算台区指标
	metrics := s.calculateAreaMetrics(equipmentMap, equipmentMapString, typeConfig)

	// 处理年度最大负荷
	radioAreaLoadDTO := s.processYearMaxLoad(ctx, baseRadioArea, metrics.totalLoad, metrics.conventionLoad)

	// 计算用电量
	todayUserLoad := metrics.todayOffline + metrics.todayStorage + metrics.todayNewEnergyPowerLoad
	totalUserLoad := metrics.totalStorage + metrics.totalOffline + metrics.totalNewEnergyPowerLoad

	// 填充 DTO
	s.fillRadioAreaLoadDTO(radioAreaLoadDTO, baseRadioArea, metrics, todayUserLoad, totalUserLoad)

	areaMetrics := &areaMetrics{
		totalLoad:               math.Max(metrics.totalLoad, metrics.conventionLoad),
		conventionLoad:          metrics.conventionLoad,
		todayUserLoad:           todayUserLoad,
		todayNewEnergyPowerLoad: metrics.todayNewEnergyPowerLoad,
	}

	return radioAreaLoadDTO, areaMetrics, nil
}

// buildEquipmentMap 构建设备映射
func (s *conventionLoadService) buildEquipmentMap(
	equipmentList []*tbaseequipment.TBaseEquipment,
	radioAreaName string,
	typeConfig *equipmentTypeConfig,
) map[int64][]*tbaseequipment.TBaseEquipment {
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)

	// 按设备大类分组
	for _, e := range equipmentList {
		if e.EquipmentType != nil {
			equipmentMap[*e.EquipmentType] = append(equipmentMap[*e.EquipmentType], e)
		}
	}

	// 筛选特殊设备小类
	var smartSwitchList, breakerHYList, breakerMDList []*tbaseequipment.TBaseEquipment
	for _, e := range equipmentList {
		if e.EquipmentSmalltype == nil {
			continue
		}
		smallType := converter.Int64Value(e.EquipmentSmalltype)
		if typeConfig.smartMeasuringSwitchType != 0 && smallType == typeConfig.smartMeasuringSwitchType {
			smartSwitchList = append(smartSwitchList, e)
		}
		if typeConfig.breakerHYType != 0 && smallType == typeConfig.breakerHYType {
			breakerHYList = append(breakerHYList, e)
		}
		if typeConfig.breakerMDType != 0 && smallType == typeConfig.breakerMDType {
			breakerMDList = append(breakerMDList, e)
		}
	}

	// 将设备小类加入映射
	if len(smartSwitchList) > 0 {
		equipmentMap[typeConfig.smartMeasuringSwitchType] = smartSwitchList
	} else {
		log.Infof("该台区%s未查询到智能开关设备类型：%d", radioAreaName, typeConfig.smartMeasuringSwitchType)
	}
	if len(breakerHYList) > 0 {
		equipmentMap[typeConfig.breakerHYType] = breakerHYList
	}
	if len(breakerMDList) > 0 {
		equipmentMap[typeConfig.breakerMDType] = breakerMDList
	}

	return equipmentMap
}

// buildRedisKeys 构建 Redis Keys
func (s *conventionLoadService) buildRedisKeys(
	equipmentMap map[int64][]*tbaseequipment.TBaseEquipment,
	typeConfig *equipmentTypeConfig,
) []string {
	equipmentKeys := make([]string, 0)

	for equipmentType, equipList := range equipmentMap {
		for _, equipment := range equipList {
			mrid := equipment.Mrid
			equipmentKeys = s.appendKeysByType(equipmentKeys, mrid, equipmentType, typeConfig)
		}
	}

	return equipmentKeys
}

// appendKeysByType 根据设备类型添加 Redis Keys
func (s *conventionLoadService) appendKeysByType(
	keys []string,
	mrid string,
	equipmentType int64,
	typeConfig *equipmentTypeConfig,
) []string {
	if typeConfig.storageType != 0 && equipmentType == typeConfig.storageType {
		keys = append(keys,
			DT_YC_KEY+mrid+":"+energy_storage_totw_se,
			DT_YC_KEY+mrid+":"+energy_storage_dis_chad_wh_tot,
			DT_YC_KEY+mrid+":"+energy_storage_dis_chad_wh_day,
		)
	}
	// todo 风机暂未接入
	// todo 生态发电暂未接入

	if typeConfig.breakerHYType != 0 && equipmentType == typeConfig.breakerHYType {
		keys = append(keys, DT_YC_KEY+mrid+":"+shell_breaker_totw) // 塑壳开关总功率
	}
	if typeConfig.breakerMDType != 0 && equipmentType == typeConfig.breakerMDType {
		keys = append(keys, DT_YC_KEY+mrid+":"+shell_breaker_totw) // 塑壳断路器总功率
	}

	if typeConfig.solarType != 0 && equipmentType == typeConfig.solarType {
		keys = append(keys,
			DT_YC_KEY+mrid+":"+solar_power_dwh,
			DT_YC_KEY+mrid+":"+solar_power_totwh,
			DT_YC_KEY+mrid+":"+solar_power_totw,
		)
	}
	if typeConfig.smartMeasuringSwitchType != 0 && equipmentType == typeConfig.smartMeasuringSwitchType {
		keys = append(keys,
			DT_YC_KEY+mrid+":"+smart_measuring_switch_totw,
			DT_YC_KEY+mrid+":"+smart_measuring_switch_sup_wh,
			T_DAY_YC+mrid+":"+smart_measuring_switch_totw,
		)
	}
	if typeConfig.powerTransformerType != 0 && equipmentType == typeConfig.powerTransformerType {
		keys = append(keys,
			DT_YC_KEY+mrid+":"+totw,
			DT_YC_KEY+mrid+":"+transformer_sup_wh,
			DT_STATISTICS_KEY+mrid+":"+rev_wh_day,
		)
	}

	return keys
}

// calculateAreaMetrics 计算台区指标
func (s *conventionLoadService) calculateAreaMetrics(
	equipmentMap map[int64][]*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	typeConfig *equipmentTypeConfig,
) *areaMetricsInternal {
	metrics := &areaMetricsInternal{}

	for equipmentType, eqList := range equipmentMap {
		switch {
		case typeConfig.storageType != 0 && equipmentType == typeConfig.storageType:
			s.processStorageMetrics(eqList, equipmentMapString, metrics)
		case typeConfig.solarType != 0 && equipmentType == typeConfig.solarType:
			s.processSolarMetrics(eqList, equipmentMapString, metrics)
		case typeConfig.smartMeasuringSwitchType != 0 && equipmentType == typeConfig.smartMeasuringSwitchType:
			s.processSmartSwitchMetrics(eqList, equipmentMapString, metrics)
		case typeConfig.breakerHYType != 0 && equipmentType == typeConfig.breakerHYType:
			s.processBreakerMetrics(eqList, equipmentMapString, metrics)
		case typeConfig.breakerMDType != 0 && equipmentType == typeConfig.breakerMDType:
			s.processBreakerMetrics(eqList, equipmentMapString, metrics)
		case typeConfig.powerTransformerType != 0 && equipmentType == typeConfig.powerTransformerType:
			s.processTransformerMetrics(eqList, equipmentMapString, metrics)
		}
	}

	return metrics
}

// processStorageMetrics 处理储能指标
func (s *conventionLoadService) processStorageMetrics(
	eqList []*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	metrics *areaMetricsInternal,
) {
	for _, equipment := range eqList {
		mrid := equipment.Mrid
		powerKey := DT_YC_KEY + mrid + ":" + energy_storage_totw_se
		totalKey := DT_YC_KEY + mrid + ":" + energy_storage_dis_chad_wh_tot
		dailyKey := DT_YC_KEY + mrid + ":" + energy_storage_dis_chad_wh_day

		if value := s.parseRedisValue(equipmentMapString, powerKey); value > 0 {
			metrics.totalLoad += value // 储能放电功率大于0才加入总负荷
		}
		metrics.totalStorage += s.parseRedisValue(equipmentMapString, totalKey)
		metrics.todayStorage += s.parseRedisValue(equipmentMapString, dailyKey)
	}
}

// processSolarMetrics 处理光伏指标
func (s *conventionLoadService) processSolarMetrics(
	eqList []*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	metrics *areaMetricsInternal,
) {
	xmlUtil := common.NewXmlModelUtil()

	for _, equipment := range eqList {
		mrid := equipment.Mrid

		// 解析台账获取额定容量
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			if ratedCapacity := s.extractRatedCapacity(*equipment.LedgerCase, xmlUtil, equipment.Name); ratedCapacity > 0 {
				metrics.greenEnergyCapacity += ratedCapacity
			}
		}

		powerKey := DT_YC_KEY + mrid + ":" + solar_power_totw
		totalKey := DT_YC_KEY + mrid + ":" + solar_power_totwh
		dailyKey := DT_YC_KEY + mrid + ":" + solar_power_dwh

		if value := s.parseRedisValue(equipmentMapString, powerKey); value != 0 {
			metrics.totalLoad += value           // 光伏功率加入总负荷
			metrics.totalNewEnergyPower += value // 绿电功率加入总绿电功率
		}
		metrics.todayNewEnergyPowerLoad += s.parseRedisValue(equipmentMapString, dailyKey)
		metrics.totalNewEnergyPowerLoad += s.parseRedisValue(equipmentMapString, totalKey)
	}
}

// processSmartSwitchMetrics 处理智能开关指标
func (s *conventionLoadService) processSmartSwitchMetrics(
	eqList []*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	metrics *areaMetricsInternal,
) {
	for _, equipment := range eqList {
		mrid := equipment.Mrid
		powerKey := DT_YC_KEY + mrid + ":" + smart_measuring_switch_totw

		if value := s.parseRedisValue(equipmentMapString, powerKey); value > 0 {
			metrics.conventionLoad += value
		}
	}
}

// processBreakerMetrics 处理塑壳开关指标
func (s *conventionLoadService) processBreakerMetrics(
	eqList []*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	metrics *areaMetricsInternal,
) {
	for _, equipment := range eqList {
		mrid := equipment.Mrid
		powerKey := DT_YC_KEY + mrid + ":" + shell_breaker_totw

		if value := s.parseRedisValue(equipmentMapString, powerKey); value > 0 {
			metrics.conventionLoad += value
		}
	}
}

// processTransformerMetrics 处理配变指标
func (s *conventionLoadService) processTransformerMetrics(
	eqList []*tbaseequipment.TBaseEquipment,
	equipmentMapString map[string]map[string]string,
	metrics *areaMetricsInternal,
) {
	for _, equipment := range eqList {
		mrid := equipment.Mrid
		powerKey := DT_YC_KEY + mrid + ":" + totw
		totalKey := DT_YC_KEY + mrid + ":" + transformer_sup_wh
		dailyKey := DT_STATISTICS_KEY + mrid + ":" + rev_wh_day

		metrics.totalLoad += s.parseRedisValue(equipmentMapString, powerKey) // 台区实时功率
		metrics.todayOffline += s.parseRedisValue(equipmentMapString, dailyKey)
		metrics.totalOffline += s.parseRedisValue(equipmentMapString, totalKey)
	}
}

// parseRedisValue 解析 Redis 值
func (s *conventionLoadService) parseRedisValue(equipmentMapString map[string]map[string]string, key string) float64 {
	data, exists := equipmentMapString[key]
	if !exists || data == nil {
		return 0
	}
	// 判断质量码，没有 quality 字段直接返回 0
	quality, ok := data["quality"]
	if !ok {
		return 0
	}

	// 质量码不是 "1" 返回 0
	if quality != "1" {
		return 0
	}

	valueStr, ok := data["value"]
	if !ok || valueStr == "" {
		return 0
	}

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0
	}

	return value
}

// extractRatedCapacity 从台账中提取额定容量
func (s *conventionLoadService) extractRatedCapacity(ledgerCase string, xmlUtil *common.XmlModelUtil, equipmentName string) float64 {
	var baseEquipmentSmalltypeDto common.XmlTypeDto
	if err := xmlUtil.ParseXMLToModel(ledgerCase, &baseEquipmentSmalltypeDto); err != nil {
		log.Infof("台账不存在%s", equipmentName)
		return 0
	}

	if baseEquipmentSmalltypeDto.ObjectModelLedger == nil {
		return 0
	}

	for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedCapacity" && modelXML.Mrid != "" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				return val
			}
		}
	}

	return 0
}

// processYearMaxLoad 处理年度最大负荷
func (s *conventionLoadService) processYearMaxLoad(
	ctx context.Context,
	baseRadioArea *tbaseradioarea.TBaseRadioArea,
	totalLoad, conventionLoad float64,
) *dataquery_api.RadioAreaLoadDTO {
	yearKey := T_YEAR_YC + baseRadioArea.Mrid + ":" + totw
	yearMap := utils.HScanAllToMap(ctx, s.redisCli.Client, yearKey)
	radioAreaLoadDTO := &dataquery_api.RadioAreaLoadDTO{}
	maxLoad := math.Max(totalLoad, conventionLoad)

	if len(yearMap) > 0 {
		if yearLoad := s.parseRedisValue(map[string]map[string]string{"value": {"value": yearMap["value"], "quality": "1"}}, "value"); yearLoad > 0 {
			timeStr := yearMap["time"]
			isThisYear := utils.IsThisYearSimple(timeStr)

			if !isThisYear || yearLoad < maxLoad {
				radioAreaLoadDTO.RadioMaxLoadOfYear = maxLoad
				yearMap["value"] = strconv.FormatFloat(maxLoad, 'f', -1, 64)
				yearMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
				utils.HMSet(ctx, s.redisCli.Client, yearKey, yearMap)
			} else {
				radioAreaLoadDTO.RadioMaxLoadOfYear = yearLoad
			}
		}
	} else {
		radioAreaLoadDTO.RadioMaxLoadOfYear = maxLoad
		yearMap["mrid"] = baseRadioArea.Mrid
		yearMap["name"] = baseRadioArea.Name
		yearMap["value"] = strconv.FormatFloat(maxLoad, 'f', -1, 64)
		yearMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
		utils.HMSet(ctx, s.redisCli.Client, yearKey, yearMap)
	}

	return radioAreaLoadDTO
}

// fillRadioAreaLoadDTO 填充台区负荷 DTO
func (s *conventionLoadService) fillRadioAreaLoadDTO(
	dto *dataquery_api.RadioAreaLoadDTO,
	baseRadioArea *tbaseradioarea.TBaseRadioArea,
	metrics *areaMetricsInternal,
	todayUserLoad, totalUserLoad float64,
) {
	dto.RadioAreaMrid = baseRadioArea.Mrid
	dto.RadioAreaName = baseRadioArea.Name
	dto.RadioConventionLoad = metrics.conventionLoad
	//dto.RadioTotalLoad = math.Max(metrics.totalLoad, metrics.conventionLoad)
	dto.RadioTotalLoad = metrics.totalLoad
	dto.RadioLoadTotalElectricity = totalUserLoad
	dto.RadioGreenEnergyPowerSum = metrics.totalNewEnergyPowerLoad
	dto.RadioTodayTotalElectricity = todayUserLoad
	dto.RadioTodayTotalPower = metrics.todayNewEnergyPowerLoad
	dto.RadioGreenEnergyPower = metrics.totalNewEnergyPower
	dto.RadioGreenEnergyCapacity = metrics.greenEnergyCapacity

	// 计算绿电占比
	if todayUserLoad == 0 {
		dto.RadioGreenEnergyRatio = 0
	} else {
		dto.RadioGreenEnergyRatio = metrics.todayNewEnergyPowerLoad / todayUserLoad * 100
	}

	if totalUserLoad == 0 {
		dto.RadioGreenEnergyRatioSum = 0
	} else {
		dto.RadioGreenEnergyRatioSum = metrics.totalNewEnergyPowerLoad / totalUserLoad * 100
	}
}

// buildConventionLoadDTO 构建返回 DTO
func (s *conventionLoadService) buildConventionLoadDTO(
	subregionMrid string,
	radioAreaLoadDTOS []*dataquery_api.RadioAreaLoadDTO,
	allTotalLoad, allConventionLoad, todayElectricity, todayGreenElectricity float64,
) *dataquery_api.ConventionLoadDTO {
	conventionLoadDTO := &dataquery_api.ConventionLoadDTO{
		RadioAreaLoads:        radioAreaLoadDTOS,
		AllConventionLoad:     allConventionLoad,
		AllTotalLoad:          allTotalLoad,
		TodayElectricity:      todayElectricity,
		TodayGreenElectricity: todayGreenElectricity,
	}

	// 计算今日绿电占比
	if todayElectricity == 0 {
		conventionLoadDTO.TodayGreenElectricityRatio = 0
	} else {
		conventionLoadDTO.TodayGreenElectricityRatio = todayGreenElectricity / todayElectricity * 100
	}

	// 处理日最大负荷和历史最大负荷
	s.processDayAndHistoryMaxLoad(
		context.Background(),
		subregionMrid,
		allTotalLoad,
		conventionLoadDTO,
	)

	return conventionLoadDTO

}

// processDayAndHistoryMaxLoad 处理日最大负荷和历史最大负荷
func (s *conventionLoadService) processDayAndHistoryMaxLoad(
	ctx context.Context,
	subregionMrid string,
	allTotalLoad float64,
	conventionLoadDTO *dataquery_api.ConventionLoadDTO,
) {
	// 处理日最大负荷
	dayKey := T_DAY_YC + subregionMrid + ":" + totw
	dayMap := utils.HScanAllToMap(ctx, s.redisCli.Client, dayKey)

	if len(dayMap) > 0 {
		// 检查缓存记录的时间
		if cachedTime, ok := dayMap["time"]; ok && cachedTime != "" {
			isTodayData := utils.IsToday(cachedTime)

			if !isTodayData {
				// 不是今天的数据，直接覆盖
				conventionLoadDTO.DayMaxLoad = allTotalLoad
				dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
				dayMap["mrid"] = subregionMrid
				dayMap["name"] = subregionMrid + "日最大负荷"
				dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
				utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
			} else {
				// 是今天的数据，比较负荷值
				if dayLoadStr, ok := dayMap["value"]; ok && dayLoadStr != "" {
					if dayLoad, err := strconv.ParseFloat(dayLoadStr, 64); err == nil {
						if dayLoad < allTotalLoad {
							conventionLoadDTO.DayMaxLoad = allTotalLoad
							dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
							dayMap["mrid"] = subregionMrid
							dayMap["name"] = subregionMrid + "日最大负荷"
							dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
							utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
						} else {
							conventionLoadDTO.DayMaxLoad = dayLoad
						}
					}
				}
			}
		}
	} else {
		conventionLoadDTO.DayMaxLoad = allTotalLoad
		dayMap["mrid"] = subregionMrid
		dayMap["name"] = subregionMrid + "日最大负荷"
		dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
		dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
		utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
	}

	// 处理历史最大负荷
	historyKey := T_HISTORY_YC + subregionMrid + ":" + totw
	historyMap := utils.HScanAllToMap(ctx, s.redisCli.Client, historyKey)

	if len(historyMap) > 0 {
		if historyLoadStr, ok := historyMap["value"]; ok && historyLoadStr != "" {
			if historyLoad, err := strconv.ParseFloat(historyLoadStr, 64); err == nil {
				if historyLoad < allTotalLoad {
					conventionLoadDTO.HistoryMaxLoad = allTotalLoad
					historyMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
					historyMap["mrid"] = subregionMrid
					historyMap["name"] = subregionMrid + "历史最大负荷"
					historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
					utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
				} else {
					conventionLoadDTO.HistoryMaxLoad = historyLoad
				}
			}
		}
	} else {
		conventionLoadDTO.HistoryMaxLoad = allTotalLoad
		historyMap["mrid"] = subregionMrid
		historyMap["name"] = subregionMrid + "历史最大负荷"
		historyMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
		historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
		utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
	}
}

// processMaxLoad 处理最大负荷
func (s *conventionLoadService) processMaxLoad(
	ctx context.Context,
	key string,
	loadMap map[string]string,
	currentLoad float64,
	name string,
	result *float64,
	isDayMax bool,
	subregionMrid string,
) {
	if len(loadMap) > 0 {
		if cachedTime, ok := loadMap["time"]; ok && cachedTime != "" {
			if cachedLoadStr, ok := loadMap["value"]; ok && cachedLoadStr != "" {
				if cachedLoad, err := strconv.ParseFloat(cachedLoadStr, 64); err == nil && cachedLoad > 0 {
					// 对于日最大负荷，需要检查是否为今天的数据
					if isDayMax && !utils.IsToday(cachedTime) {
						// 不是今天的数据，直接覆盖
						*result = currentLoad
						s.updateMaxLoad(ctx, key, loadMap, currentLoad, name, subregionMrid)
						return
					}

					// 比较负荷值
					if cachedLoad < currentLoad {
						*result = currentLoad
						s.updateMaxLoad(ctx, key, loadMap, currentLoad, name, subregionMrid)
					} else {
						*result = cachedLoad
					}
					return
				}
			}
		}
	}

	// 无缓存数据或数据无效
	*result = currentLoad
	s.updateMaxLoad(ctx, key, loadMap, currentLoad, name, subregionMrid)
}

// updateMaxLoad 更新最大负荷到 Redis
func (s *conventionLoadService) updateMaxLoad(
	ctx context.Context,
	key string,
	loadMap map[string]string,
	currentLoad float64,
	name string,
	subregionMrid string,
) {
	loadMap["value"] = strconv.FormatFloat(currentLoad, 'f', -1, 64)
	loadMap["mrid"] = subregionMrid
	loadMap["name"] = name
	loadMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
	utils.HMSet(ctx, s.redisCli.Client, key, loadMap)
}

func (s *conventionLoadService) GetStaticsDat_old(ctx context.Context, subregionMrid string) (*dataquery_api.ConventionLoadDTO, error) {
	conventionLoadDTO := &dataquery_api.ConventionLoadDTO{}
	var radioAreaLoadDTOS []*dataquery_api.RadioAreaLoadDTO
	var allTotalLoad float64
	var allConventionLoad float64
	var todayElectricity float64
	var todayGreenElectricity float64

	// 获取设备类型常量
	aliasConst := constant_cache.GetAliasNameConstant()
	storageType := aliasConst.StorageType
	windType := aliasConst.WindType
	biogasType := aliasConst.BiogasPowerType
	solarType := aliasConst.SolarType
	smartMeasuringSwitchType := aliasConst.SmartMeasuringSwitchType
	powerTransformerType := aliasConst.PowerTransformerType
	breakerHYType := aliasConst.BreakerHYType
	breakerMDType := aliasConst.BreakerMDType
	// 查询子区域下的所有台区
	baseRadioAreas, err := s.getBaseRadioAreasBySubregion(ctx, subregionMrid)
	if err != nil {
		return nil, err
	}

	if len(baseRadioAreas) == 0 {
		return nil, fmt.Errorf("该子区域下无台区")
	}

	for _, baseRadioArea := range baseRadioAreas {
		equipmentList, err := s.getEquipmentByRadioAreaMrid(ctx, baseRadioArea.Mrid)
		if err != nil {
			log.Errorf("查询台区下的设备报错:%+v", err)
			continue
		}
		if len(equipmentList) == 0 {
			log.Infof("该台区下无设备:%s", baseRadioArea.Name)
			continue
		}
		// 筛选特殊设备小类
		var equipmentListSmartMeasuringSwitch []*tbaseequipment.TBaseEquipment
		var equipmentBreakerHY []*tbaseequipment.TBaseEquipment
		var equipmentBreakerMD []*tbaseequipment.TBaseEquipment
		for _, e := range equipmentList {
			if e.EquipmentSmalltype != nil {
				if smartMeasuringSwitchType != 0 && converter.Int64Value(e.EquipmentSmalltype) == smartMeasuringSwitchType {
					equipmentListSmartMeasuringSwitch = append(equipmentListSmartMeasuringSwitch, e)
				}
				if breakerHYType != 0 && converter.Int64Value(e.EquipmentSmalltype) == breakerHYType {
					equipmentBreakerHY = append(equipmentBreakerHY, e)
				}
				if breakerMDType != 0 && converter.Int64Value(e.EquipmentSmalltype) == breakerMDType {
					equipmentBreakerMD = append(equipmentBreakerMD, e)
				}
			}
		}
		// 按设备大类分组
		equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
		for _, e := range equipmentList {
			if e.EquipmentType != nil {
				equipmentMap[*e.EquipmentType] = append(equipmentMap[*e.EquipmentType], e)
			}
		}

		// 将设备小类加入映射
		if len(equipmentListSmartMeasuringSwitch) > 0 {
			equipmentMap[smartMeasuringSwitchType] = equipmentListSmartMeasuringSwitch
		} else {
			log.Infof("该台区%s未查询到智能开关设备类型：%d", baseRadioArea.Name, smartMeasuringSwitchType)
		}
		if len(equipmentBreakerHY) > 0 {
			equipmentMap[breakerHYType] = equipmentBreakerHY
		}
		if len(equipmentBreakerMD) > 0 {
			equipmentMap[breakerMDType] = equipmentBreakerMD
		}
		// 构建 Redis 查询 keys
		equipmentKeys := make([]string, 0)
		for equipmentType, equipList := range equipmentMap {
			for _, equipment := range equipList {
				mrid := equipment.Mrid

				if storageType != 0 && equipmentType == storageType {
					equipmentKeys = append(equipmentKeys,
						DT_YC_KEY+mrid+":"+energy_storage_totw_se,         // 储能出力
						DT_YC_KEY+mrid+":"+energy_storage_dis_chad_wh_tot, // 储能总放电量
						DT_YC_KEY+mrid+":"+energy_storage_dis_chad_wh_day, // 储能日放电量
					)
				}
				if windType != 0 && equipmentType == windType {
					// todo 风机暂未接入
				}
				if biogasType != 0 && equipmentType == biogasType {
					// todo 生态发电暂未接入
				}
				// 塑壳开关
				if breakerHYType != 0 && equipmentType == int64(breakerHYType) {
					equipmentKeys = append(equipmentKeys, DT_YC_KEY+mrid+":"+shell_breaker_totw) // 总功率
				}
				// 塑壳断路器
				if breakerMDType != 0 && equipmentType == int64(breakerMDType) {
					equipmentKeys = append(equipmentKeys, DT_YC_KEY+mrid+":"+shell_breaker_totw) // 总功率
				}

				if solarType != 0 && equipmentType == solarType {
					equipmentKeys = append(equipmentKeys,
						DT_YC_KEY+mrid+":"+solar_power_dwh,   // 日发电量
						DT_YC_KEY+mrid+":"+solar_power_totwh, // 累计发电量
						DT_YC_KEY+mrid+":"+solar_power_totw,  // 总有功
					)
				}
				if smartMeasuringSwitchType != 0 && equipmentType == smartMeasuringSwitchType {
					equipmentKeys = append(equipmentKeys,
						DT_YC_KEY+mrid+":"+smart_measuring_switch_totw,   // 总功率
						DT_YC_KEY+mrid+":"+smart_measuring_switch_sup_wh, // 累计用电量
						T_DAY_YC+mrid+":"+smart_measuring_switch_totw,    // 昨日累计用电量
					)
				}
				if powerTransformerType != 0 && equipmentType == powerTransformerType {
					equipmentKeys = append(equipmentKeys,
						DT_YC_KEY+mrid+":"+totw,               // 变压器有功
						DT_YC_KEY+mrid+":"+transformer_sup_wh, // 累计正向用电
						DT_STATISTICS_KEY+mrid+":"+rev_wh_day, // 今日累计用电量
					)
				}
			}
		}
		// 批量从 Redis 获取数据
		equipmentMapString, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)
		if err != nil {
			log.Errorf("台区%s批量获取Redis数据失败: %v", baseRadioArea.Mrid, err)
			continue
		}

		// 台区各项指标
		var radioAreaTotalLoad float64               // 台区总负荷
		var radioAreaConventionLoad float64          // 台区常规负荷
		var radioAreaGreenEnergyCapacity float64     // 台区绿电容量
		var radioAreaTotalNewEnergyPower float64     // 台区新能源总功率（实时）
		var radioAreaTotalNewEnergyPowerLoad float64 // 台区新能源累计总发电量
		var radioAreaTodayNewEnergyPowerLoad float64 // 台区新能源今日发电量
		var radioAreaTotalOffline float64            // 台区总下网量
		var radioAreaTodayOffline float64            // 台区今日下网量
		var radioAreaTotalStorage float64            // 台区储能累计总放电量
		var radioAreaTodayStorage float64            // 台区储能今日放电量
		// 遍历设备Map，计算各项指标
		for equipmentType, eqList := range equipmentMap {
			// 获取储能数据，储能作为负荷加到总负荷
			if storageType != 0 && equipmentType == storageType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid
					powerKey := DT_YC_KEY + mrid + ":" + energy_storage_totw_se
					totalKey := DT_YC_KEY + mrid + ":" + energy_storage_dis_chad_wh_tot
					dailyKey := DT_YC_KEY + mrid + ":" + energy_storage_dis_chad_wh_day

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if storagePac, err := strconv.ParseFloat(valueStr, 64); err == nil {
								if storagePac > 0 { // 如果储能放电功率大于0，则加到总负荷中
									radioAreaTotalLoad += storagePac
								}
							}
						}
					}
					if data, exists := equipmentMapString[totalKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTotalStorage += value // 总储能放电量
							}
						}
					}
					if data, exists := equipmentMapString[dailyKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTodayStorage += value // 今日储能放电量
							}
						}
					}
				}
			}

			// 获取光伏数据
			if solarType != 0 && equipmentType == solarType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid

					// 解析台账获取额定容量
					ratedPower := ""
					if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
						var baseEquipmentSmalltypeDto common.XmlTypeDto
						xmlUtil := common.NewXmlModelUtil()
						if err := xmlUtil.ParseXMLToModel(*equipment.LedgerCase, &baseEquipmentSmalltypeDto); err == nil {
							if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
								for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
									if modelXML.Name == "RatedCapacity" {
										ratedPower = modelXML.Mrid
									}
								}
								if ratedPower != "" {
									if val, err := strconv.ParseFloat(ratedPower, 64); err == nil {
										radioAreaGreenEnergyCapacity += val
									}
								}
							}
						} else {
							log.Infof("台账不存在%s", equipment.Name)
						}
					}

					powerKey := DT_YC_KEY + mrid + ":" + solar_power_totw
					totalKey := DT_YC_KEY + mrid + ":" + solar_power_totwh
					dailyKey := DT_YC_KEY + mrid + ":" + solar_power_dwh

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTotalLoad += value // 光伏功率加入总负荷
								// radioAreaConventionLoad += value    // 常规负荷需加入光伏功率应该光伏功率是正值
								radioAreaTotalNewEnergyPower += value // 绿电功率加入总绿电功率
							}
						}
					}
					if data, exists := equipmentMapString[dailyKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTodayNewEnergyPowerLoad += value
							}
						}
					}
					if data, exists := equipmentMapString[totalKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTotalNewEnergyPowerLoad += value
							}
						}
					}
				}
			}

			// 智能开关数据
			if smartMeasuringSwitchType != 0 && equipmentType == smartMeasuringSwitchType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid
					powerKey := DT_YC_KEY + mrid + ":" + smart_measuring_switch_totw

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								if value > 0 {
									radioAreaConventionLoad += value
								}
							}
						}
					}
				}
			}

			// 塑壳开关HY
			if breakerHYType != 0 && equipmentType == breakerHYType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid
					powerKey := DT_YC_KEY + mrid + ":" + shell_breaker_totw

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								if value > 0 {
									radioAreaConventionLoad += value
								}
							}
						}
					}
				}
			}

			// 塑壳开关MD
			if breakerMDType != 0 && equipmentType == breakerMDType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid
					powerKey := DT_YC_KEY + mrid + ":" + shell_breaker_totw

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								if value > 0 {
									radioAreaConventionLoad += value
								}
							}
						}
					}
				}
			}

			// 配变数据
			if powerTransformerType != 0 && equipmentType == powerTransformerType {
				for _, equipment := range eqList {
					mrid := equipment.Mrid
					powerKey := DT_YC_KEY + mrid + ":" + totw
					totalKey := DT_YC_KEY + mrid + ":" + transformer_sup_wh
					dailyKey := DT_STATISTICS_KEY + mrid + ":" + rev_wh_day

					if data, exists := equipmentMapString[powerKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								// 台区实时功率
								radioAreaTotalLoad += value
							}
						}
					}
					if data, exists := equipmentMapString[dailyKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTodayOffline += value
							}
						}
					}
					if data, exists := equipmentMapString[totalKey]; exists && data != nil {
						if valueStr, ok := data["value"]; ok && valueStr != "" {
							if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
								radioAreaTotalOffline += value
							}
						}
					}
				}
			}
		}
		// 查询年度最大负荷
		yearKey := T_YEAR_YC + baseRadioArea.Mrid + ":" + totw
		yearMap := utils.HScanAllToMap(ctx, s.redisCli.Client, yearKey)

		radioAreaLoadDTO := &dataquery_api.RadioAreaLoadDTO{}

		if len(yearMap) > 0 {
			if yearLoadStr, ok := yearMap["value"]; ok && yearLoadStr != "" {
				if yearLoad, err := strconv.ParseFloat(yearLoadStr, 64); err == nil {
					timeStr := yearMap["time"]
					isThisYear := utils.IsThisYearSimple(timeStr)

					maxLoad := math.Max(radioAreaTotalLoad, radioAreaConventionLoad)
					if !isThisYear || yearLoad < maxLoad {
						radioAreaLoadDTO.RadioMaxLoadOfYear = maxLoad
						yearMap["value"] = strconv.FormatFloat(maxLoad, 'f', -1, 64)
						yearMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
						utils.HMSet(ctx, s.redisCli.Client, yearKey, yearMap)
					} else {
						radioAreaLoadDTO.RadioMaxLoadOfYear = yearLoad
					}
				}
			}
		} else {
			maxLoad := math.Max(radioAreaTotalLoad, radioAreaConventionLoad)
			radioAreaLoadDTO.RadioMaxLoadOfYear = maxLoad
			yearMap["mrid"] = baseRadioArea.Mrid
			yearMap["name"] = baseRadioArea.Name
			yearMap["value"] = strconv.FormatFloat(maxLoad, 'f', -1, 64)
			yearMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
			utils.HMSet(ctx, s.redisCli.Client, yearKey, yearMap)
		}

		// 计算用电量
		radioAreaTodayUserLoad := radioAreaTodayOffline + radioAreaTodayStorage + radioAreaTodayNewEnergyPowerLoad // 今日累计用电量
		radioAreaTotalUserLoad := radioAreaTotalStorage + radioAreaTotalOffline + radioAreaTotalNewEnergyPowerLoad // 总累计用电量

		// 累加到总量
		allTotalLoad += math.Max(radioAreaTotalLoad, radioAreaConventionLoad) // 由于台区下还有很多发电设备没接如果总负荷过小暂时先取常规负荷数据
		allConventionLoad += radioAreaConventionLoad
		todayGreenElectricity += radioAreaTodayNewEnergyPowerLoad
		todayElectricity += radioAreaTodayUserLoad

		// 设置 DTO 字段
		radioAreaLoadDTO.RadioAreaMrid = baseRadioArea.Mrid
		radioAreaLoadDTO.RadioAreaName = baseRadioArea.Name
		radioAreaLoadDTO.RadioConventionLoad = radioAreaConventionLoad                          // 避免开关数据错误导致负数
		radioAreaLoadDTO.RadioTotalLoad = math.Max(radioAreaTotalLoad, radioAreaConventionLoad) // 由于台区下还有很多发电设备没接如果总负荷过小暂时先取常规负荷数据
		radioAreaLoadDTO.RadioLoadTotalElectricity = radioAreaTotalUserLoad
		radioAreaLoadDTO.RadioGreenEnergyPowerSum = radioAreaTotalNewEnergyPowerLoad
		radioAreaLoadDTO.RadioTodayTotalElectricity = radioAreaTodayUserLoad
		radioAreaLoadDTO.RadioTodayTotalPower = radioAreaTodayNewEnergyPowerLoad
		radioAreaLoadDTO.RadioGreenEnergyPower = radioAreaTotalNewEnergyPower
		radioAreaLoadDTO.RadioGreenEnergyCapacity = radioAreaGreenEnergyCapacity

		// 计算绿电占比
		if radioAreaTodayUserLoad == 0 {
			radioAreaLoadDTO.RadioGreenEnergyRatio = 0
		} else {
			radioAreaLoadDTO.RadioGreenEnergyRatio = radioAreaTodayNewEnergyPowerLoad / radioAreaTodayUserLoad * 100
		}

		if radioAreaTotalUserLoad == 0 {
			radioAreaLoadDTO.RadioGreenEnergyRatioSum = 0
		} else {
			radioAreaLoadDTO.RadioGreenEnergyRatioSum = radioAreaTotalNewEnergyPowerLoad / radioAreaTotalUserLoad * 100
		}

		radioAreaLoadDTOS = append(radioAreaLoadDTOS, radioAreaLoadDTO)
	}
	// 暂存最大负荷（日和年和历史）
	historyKey := T_HISTORY_YC + subregionMrid + ":" + totw
	dayKey := T_DAY_YC + subregionMrid + ":" + totw
	historyMap := utils.HScanAllToMap(ctx, s.redisCli.Client, historyKey)
	dayMap := utils.HScanAllToMap(ctx, s.redisCli.Client, dayKey)

	// 处理日最大负荷
	if len(dayMap) > 0 {
		// 检查缓存记录的时间
		if cachedTime, ok := dayMap["time"]; ok && cachedTime != "" {
			isTodayData := utils.IsToday(cachedTime) // 假设有这个工具方法

			if !isTodayData {
				// 不是今天的数据，直接覆盖
				conventionLoadDTO.DayMaxLoad = allTotalLoad
				dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
				dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
				utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
			} else {
				// 是今天的数据，比较负荷值
				if dayLoadStr, ok := dayMap["value"]; ok && dayLoadStr != "" {
					if dayLoad, err := strconv.ParseFloat(dayLoadStr, 64); err == nil {
						if dayLoad < allTotalLoad {
							conventionLoadDTO.DayMaxLoad = allTotalLoad
							dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
							dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
							utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
						} else {
							conventionLoadDTO.DayMaxLoad = dayLoad
						}
					}
				}
			}
		}
	} else {
		conventionLoadDTO.DayMaxLoad = allTotalLoad
		dayMap["mrid"] = subregionMrid
		dayMap["name"] = subregionMrid + "日最大负荷"
		dayMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
		dayMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
		utils.HMSet(ctx, s.redisCli.Client, dayKey, dayMap)
	}

	// 处理历史最大负荷
	if len(historyMap) > 0 {
		if historyLoadStr, ok := historyMap["value"]; ok && historyLoadStr != "" {
			if historyLoad, err := strconv.ParseFloat(historyLoadStr, 64); err == nil {
				if historyLoad < allTotalLoad {
					conventionLoadDTO.HistoryMaxLoad = allTotalLoad
					historyMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
					historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
					utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
				} else {
					conventionLoadDTO.HistoryMaxLoad = historyLoad
				}
			}
		}
	} else {
		conventionLoadDTO.HistoryMaxLoad = allTotalLoad
		historyMap["mrid"] = subregionMrid
		historyMap["name"] = subregionMrid + "历史最大负荷"
		historyMap["value"] = strconv.FormatFloat(allTotalLoad, 'f', -1, 64)
		historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
		utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
	}

	// 设置返回数据
	conventionLoadDTO.RadioAreaLoads = radioAreaLoadDTOS
	conventionLoadDTO.AllConventionLoad = allConventionLoad // 避免开关数据错误导致负数
	conventionLoadDTO.AllTotalLoad = allTotalLoad
	conventionLoadDTO.TodayElectricity = todayElectricity
	conventionLoadDTO.TodayGreenElectricity = todayGreenElectricity

	// 计算今日绿电占比
	if todayElectricity == 0 {
		conventionLoadDTO.TodayGreenElectricityRatio = 0
	} else {
		conventionLoadDTO.TodayGreenElectricityRatio = todayGreenElectricity / todayElectricity * 100
	}

	return conventionLoadDTO, nil
}

// getBaseRadioAreasBySubregion 根据子区域查询台区列表（排除特殊台区类型）
func (s *conventionLoadService) getBaseRadioAreasBySubregion(ctx context.Context, subregionMrid string) ([]*tbaseradioarea.TBaseRadioArea, error) {
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Where("subregion_mrid = ?", subregionMrid)

	// 排除特殊台区类型
	ids := constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds
	if len(ids) > 0 {
		query = query.Where("type IS NULL OR type NOT IN ?", ids)
	} else {
		// 当排除列表为空时，type IS NULL 或任意条件都为真
		query = query.Where("type IS NULL OR 1=1")
	}
	var baseRadioAreas []*tbaseradioarea.TBaseRadioArea
	if err := query.Find(&baseRadioAreas).Error; err != nil {
		return nil, err
	}

	return baseRadioAreas, nil
}

// getEquipmentByRadioAreaMrid 根据台区MRID查询设备列表
func (s *conventionLoadService) getEquipmentByRadioAreaMrid(ctx context.Context, radioAreaMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	var equipmentList []*tbaseequipment.TBaseEquipment

	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "ledger_case", "equipment_smalltype").
		Where("radio_area_mrid = ?", radioAreaMrid).
		Find(&equipmentList).Error

	return equipmentList, err
}

// GetGreenEnergySupply 获取本周绿电供应占比
func (s *conventionLoadService) GetGreenEnergySupply(ctx context.Context, subregionMrid string) ([]*dataquery_api.GreenPowerBarDTO, error) {
	key := "t_history_week:" + subregionMrid + ":GreenPower"

	// 检查 key 是否存在
	exists, err := s.redisCli.Client.Exists(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("检查Redis key失败: %w", err)
	}

	if exists == 0 {
		log.Infof("获取周绿电供应占比数据失败,key:%s不存在！", key)
		return []*dataquery_api.GreenPowerBarDTO{}, nil
	}

	// 获取 Hash 所有字段
	weekMap, err := s.redisCli.Client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("获取Redis数据失败: %w", err)
	}

	if weekMap == nil || len(weekMap) == 0 {
		log.Infof("获取周绿电供应占比数据失败,key:%s无数据！", key)
		return []*dataquery_api.GreenPowerBarDTO{}, nil
	}

	// 构建返回结果
	list := make([]*dataquery_api.GreenPowerBarDTO, 0, len(weekMap))
	for date, greenPowerStr := range weekMap {
		greenPowerBarDTO := &dataquery_api.GreenPowerBarDTO{
			Date:       date,
			GreenPower: 0,
		}

		if greenPower, err := strconv.ParseFloat(greenPowerStr, 64); err == nil {
			greenPowerBarDTO.GreenPower = greenPower
		}

		list = append(list, greenPowerBarDTO)
	}

	return list, nil
}

// GetTotalPowerConsumption 获取总用电量占比
func (s *conventionLoadService) GetTotalPowerConsumption(ctx context.Context, subregionMrid string) (*dataquery_api.TotalPowerDTO, error) {
	// 查询子区域下的所有设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type").
		Where("subregion_mrid = ?", subregionMrid).
		Find(&equipmentList).Error
	if err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return nil, fmt.Errorf("该子区域下无设备")
	}

	// 按设备类型分组
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, e := range equipmentList {
		if e.EquipmentType != nil {
			equipmentMap[*e.EquipmentType] = append(equipmentMap[*e.EquipmentType], e)
		}
	}

	// 获取设备类型常量
	aliasConst := constant_cache.GetAliasNameConstant()

	// 构建 Redis Keys
	equipmentKeys := make([]string, 0)
	for equipmentType, equipList := range equipmentMap {
		for _, equipment := range equipList {
			mrid := equipment.Mrid

			if aliasConst.SolarType != 0 && equipmentType == aliasConst.SolarType {
				equipmentKeys = append(equipmentKeys, DT_YC_KEY+mrid+":"+solar_power_totwh)
			}
			if aliasConst.StorageType != 0 && equipmentType == aliasConst.StorageType {
				equipmentKeys = append(equipmentKeys, DT_YC_KEY+mrid+":"+energy_storage_dis_chad_wh_tot)
			}
			if aliasConst.PowerTransformerType != 0 && equipmentType == aliasConst.PowerTransformerType {
				equipmentKeys = append(equipmentKeys, DT_YC_KEY+mrid+":"+transformer_sup_wh)
			}
			// todo 风机暂时不处理
			// todo 生态发电暂时不处理
		}
	}

	// 批量查询实时数据
	equipmentValueMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)
	if err != nil {
		return nil, fmt.Errorf("批量获取Redis数据失败: %w", err)
	}

	// 计算各项功率
	var newEnergyPower float64 // 光伏发电量
	var storageUpPower float64 // 储能放电量
	var radioDownPower float64 // 台区下网电量

	for equipmentType, equipList := range equipmentMap {
		for _, equipment := range equipList {
			mrid := equipment.Mrid

			if aliasConst.SolarType != 0 && equipmentType == aliasConst.SolarType {
				// 光伏发电量
				key := DT_YC_KEY + mrid + ":" + solar_power_totwh
				if value := s.parseRedisValue(equipmentValueMap, key); value != 0 {
					newEnergyPower += value
				}
			}
			if aliasConst.StorageType != 0 && equipmentType == aliasConst.StorageType {
				// 储能放电量
				key := DT_YC_KEY + mrid + ":" + energy_storage_dis_chad_wh_tot
				if value := s.parseRedisValue(equipmentValueMap, key); value != 0 {
					storageUpPower += value
				}
			}
			if aliasConst.PowerTransformerType != 0 && equipmentType == aliasConst.PowerTransformerType {
				// 台区下网电量
				key := DT_YC_KEY + mrid + ":" + transformer_sup_wh
				if value := s.parseRedisValue(equipmentValueMap, key); value != 0 {
					radioDownPower += value
				}
			}
		}
	}

	// 构建返回结果
	totalPowerDTO := &dataquery_api.TotalPowerDTO{
		NewEnergyPower: newEnergyPower,
		StorageUpPower: storageUpPower,
		RadioDownPower: radioDownPower,
		TotalPower:     newEnergyPower + storageUpPower + radioDownPower,
	}

	return totalPowerDTO, nil
}

// GetUserInfoByRadio 获取台区用户负荷详情
func (s *conventionLoadService) GetUserInfoByRadio(ctx context.Context, radioAreaMrid string) ([]*dataquery_api.UserLoadInfoDTO, error) {
	// 查询台区下的所有电力用户
	var baseElectricityUsers []*tbaseelectricityuser.TBaseElectricityUser
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Where("radio_area_mrid = ?", radioAreaMrid).
		Find(&baseElectricityUsers).Error
	if err != nil {
		return nil, err
	}

	if len(baseElectricityUsers) == 0 {
		log.Infof("台区%s未查询到用户信息!", radioAreaMrid)
		return []*dataquery_api.UserLoadInfoDTO{}, nil
	}

	list := make([]*dataquery_api.UserLoadInfoDTO, 0)

	for _, baseElectricityUser := range baseElectricityUsers {
		userLoadInfoDTO := &dataquery_api.UserLoadInfoDTO{
			UserMrid: baseElectricityUser.Mrid,
			UserName: baseElectricityUser.Name,
		}

		// 获取用户类型描述
		userLoadInfoDTO.UserType = constant_cache.GetUserTypeConstant().GetUserTypeDesc(baseElectricityUser.Type)

		// 查询用户关联的设备
		var equipmentListUser []*tbaseequipment.TBaseEquipment
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipment.TBaseEquipment{}).
			Select("mrid", "equipment_type", "equipment_small_type", "ledger_case").
			Where("electricity_user_mrid = ?", baseElectricityUser.Mrid).
			Find(&equipmentListUser).Error
		if err != nil {
			log.Errorf("查询用户%s关联设备失败: %v", baseElectricityUser.Mrid, err)
			continue
		}

		if len(equipmentListUser) == 0 {
			log.Infof("未查询到用户%s关联设备", baseElectricityUser.Mrid)
			continue
		}

		// 获取设备类型常量
		aliasConst := constant_cache.GetAliasNameConstant()

		// 构建 Redis Keys
		equipmentKeySet := make([]string, 0)
		for _, equipment := range equipmentListUser {
			mrid := equipment.Mrid

			if equipment.EquipmentType != nil && *equipment.EquipmentType == aliasConst.SolarType {
				equipmentKeySet = append(equipmentKeySet, DT_YC_KEY+mrid+":"+solar_power_totw)
			}
			if equipment.EquipmentType != nil && *equipment.EquipmentType == aliasConst.StorageType {
				equipmentKeySet = append(equipmentKeySet, DT_YC_KEY+mrid+":"+energy_storage_totw_se)
			}
			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.SmartMeasuringSwitchType {
				equipmentKeySet = append(equipmentKeySet, DT_YC_KEY+mrid+":"+smart_measuring_switch_totw)
			}
			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.BreakerHYType {
				equipmentKeySet = append(equipmentKeySet, DT_YC_KEY+mrid+":"+shell_breaker_totw)
			}
			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.BreakerMDType {
				equipmentKeySet = append(equipmentKeySet, DT_YC_KEY+mrid+":"+shell_breaker_totw)
			}
		}

		// 批量查询 Redis 数据
		equipmentValueMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeySet)
		if err != nil {
			log.Errorf("批量获取用户%s的Redis数据失败: %v", baseElectricityUser.Mrid, err)
			continue
		}

		var userLoad float64
		var solarLoad float64
		var storageLoad float64

		// 计算用户负荷
		for _, equipment := range equipmentListUser {
			mrid := equipment.Mrid

			if equipment.EquipmentType != nil && *equipment.EquipmentType == aliasConst.SolarType {
				// 光伏负荷（负值）
				key := DT_YC_KEY + mrid + ":" + solar_power_totw
				if value := s.parseRedisValue(equipmentValueMap, key); value != 0 {
					userLoad -= value
				}
				// 获取额定容量
				if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
					solarLoad += s.extractRatedCapacity(*equipment.LedgerCase, common.NewXmlModelUtil(), equipment.Name)
				}
			}

			if equipment.EquipmentType != nil && *equipment.EquipmentType == aliasConst.StorageType {
				// 储能负荷
				key := DT_YC_KEY + mrid + ":" + energy_storage_totw_se
				if value := s.parseRedisValue(equipmentValueMap, key); value != 0 {
					if value > 0 {
						userLoad += value
					}
					// 获取额定容量
					if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
						storageLoad += s.extractRatedCapacity(*equipment.LedgerCase, common.NewXmlModelUtil(), equipment.Name)
					}
				}
			}

			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.SmartMeasuringSwitchType {
				// 智能开关负荷
				key := DT_YC_KEY + mrid + ":" + smart_measuring_switch_totw
				if value := s.parseRedisValue(equipmentValueMap, key); value > 0 {
					userLoad += value
				}
			}

			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.BreakerHYType {
				// 塑壳开关HY负荷
				key := DT_YC_KEY + mrid + ":" + shell_breaker_totw
				if value := s.parseRedisValue(equipmentValueMap, key); value > 0 {
					userLoad += value
				}
			}

			if equipment.EquipmentSmalltype != nil && *equipment.EquipmentSmalltype == aliasConst.BreakerMDType {
				// 塑壳开关MD负荷
				key := DT_YC_KEY + mrid + ":" + shell_breaker_totw
				if value := s.parseRedisValue(equipmentValueMap, key); value > 0 {
					userLoad += value
				}
			}
		}

		// 用户总负荷取绝对值
		userLoad = math.Abs(userLoad)

		// 处理历史最大负荷
		historyKey := T_HISTORY_YC + baseElectricityUser.Mrid + ":" + totw
		historyMap := utils.HScanAllToMap(ctx, s.redisCli.Client, historyKey)

		if len(historyMap) > 0 {
			// 存在历史数据，判断是否需要更新最大负荷
			if historyLoadStr, ok := historyMap["value"]; ok && historyLoadStr != "" {
				if historyLoad, err := strconv.ParseFloat(historyLoadStr, 64); err == nil {
					if historyLoad < userLoad {
						userLoadInfoDTO.UserMaxLoad = userLoad
						historyMap["value"] = strconv.FormatFloat(userLoad, 'f', -1, 64)
						historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
						utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
					} else {
						userLoadInfoDTO.UserMaxLoad = historyLoad
					}
				}
			}
		} else {
			// 不存在，插入最大负荷
			userLoadInfoDTO.UserMaxLoad = userLoad
			historyMap["mrid"] = baseElectricityUser.Mrid
			historyMap["name"] = baseElectricityUser.Mrid + "最大负荷"
			historyMap["value"] = strconv.FormatFloat(userLoad, 'f', -1, 64)
			historyMap["time"] = utils.GetDateByStamp(time.Now().UnixMilli())
			utils.HMSet(ctx, s.redisCli.Client, historyKey, historyMap)
		}

		userLoadInfoDTO.UserLoad = userLoad
		userLoadInfoDTO.UserControlLoad = 0.0 // todo 可控负荷待完善
		userLoadInfoDTO.UserSolarLoad = solarLoad
		userLoadInfoDTO.UserStorageLoad = storageLoad

		list = append(list, userLoadInfoDTO)
	}

	return list, nil
}
