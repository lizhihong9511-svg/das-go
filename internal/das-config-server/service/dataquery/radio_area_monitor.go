package dataquery

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"sort"
	"strconv"
)

type radioAreaMonitorService struct {
	dasConfigSrv   srv_interface.Service
	dataQuerySrv   srv_interface.DataQueryService
	historyService srv_interface.HistoryService
	redisCli       *redis.Redis
}

func (s *radioAreaMonitorService) GetHistoryBreakerList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	analysisHistoryYcVoList := make([]*dataquery_api.HistoryRecordVo, 0)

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

	// 3. 查询馈线下出线侧开关
	switchDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, mrid)
	if err != nil {
		return nil, err
	}
	if switchDTO == nil || switchDTO.ID == "" {
		return analysisHistoryYcVoList, nil
	}

	// 4. 查历史数据
	mridList := []string{switchDTO.ID + ":P1"}
	analysisHistoryYcVoList, err = s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	return analysisHistoryYcVoList, nil
}

func (s *radioAreaMonitorService) GetRadioResource(ctx context.Context, mrid string) (*dataquery_api.RadioResourceVO, error) {
	result := &dataquery_api.RadioResourceVO{}

	// 1. 校验参数
	if mrid == "" {
		return result, nil
	}

	// 2. 查询台区下所有设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid = ?", mrid).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return result, nil
	}

	// 3. 按设备类型分组
	listMap := make(map[int][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipType := int(*equipment.EquipmentType)
			listMap[equipType] = append(listMap[equipType], equipment)
		}
	}

	// 4. 按类型统计容量
	for key, equipments := range listMap {
		capacity := s.getCapacity(equipments)
		switch key {
		case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
			result.Photovoltaic = capacity
		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			result.Storage = capacity
		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			result.ChargingPiles = capacity
		case equipment_type_enum.WIND.GetEquipmentTypeLabel():
			result.Wind = capacity
		case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
			result.Biogas = capacity
		}
	}

	return result, nil
}

func (s *radioAreaMonitorService) GetRadioUserList(ctx context.Context, userIds []string) ([]*dataquery_api.RadioAreaUserVO, error) {
	result := make([]*dataquery_api.RadioAreaUserVO, 0)

	// 1. 校验参数
	if len(userIds) == 0 {
		return result, nil
	}

	// 2. 查询用户下所属设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("electricity_user_mrid IN ?", userIds).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return result, nil
	}

	// 3. 构建Redis查询键（按设备类型取对应的有功功率测点）
	ids := make(map[string]bool)
	for _, equipment := range equipmentList {
		ids[DT_YC_KEY+equipment.Mrid+powerKeySuffix(equipment.EquipmentType)] = true
	}

	// 4. 批量查询Redis实时数据
	idSlice := make([]string, 0, len(ids))
	for key := range ids {
		idSlice = append(idSlice, key)
	}

	dtMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, idSlice)
	// 5. 按用户分组
	mapList := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.ElectricityUserMrid != nil {
			userMrid := *equipment.ElectricityUserMrid
			mapList[userMrid] = append(mapList[userMrid], equipment)
		}
	}
	// 6. 聚合每个用户的数据
	for userMrid, equipments := range mapList {
		radioAreaUserVO := &dataquery_api.RadioAreaUserVO{
			Mrid: userMrid,
		}

		// 区分设备构成：断路器（塑壳）代表用户关口总功率，与其他设备同时存在时
		// 再累加会重复计算，因此仅在用户下无其他设备时才使用断路器数据
		targets := selectAggregationEquipments(equipments)
		radioAreaUserVO.Value = sumEquipmentPower(dtMap, targets)

		result = append(result, radioAreaUserVO)
	}
	return result, nil
}

// powerKeySuffix 获取设备有功功率测点在Redis中的key后缀
// 光伏、沼气、断路器及默认类型统一取TotW，充电桩、储能、风机取各自专有测点
func powerKeySuffix(equipmentType *int64) string {
	if equipmentType == nil {
		return ":TotW"
	}

	switch int(*equipmentType) {
	case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
		return ":ChaW"
	case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
		return ":TotW_SE"
	case equipment_type_enum.WIND.GetEquipmentTypeLabel():
		return ":Out_W_Fan"
	default:
		return ":TotW"
	}
}

// selectAggregationEquipments 筛选参与用户功率聚合的设备
// 用户下存在非断路器设备时只聚合这些设备，断路器不参与累加；
// 仅当用户下只有断路器时，才以断路器功率作为用户聚合值
func selectAggregationEquipments(equipments []*tbaseequipment.TBaseEquipment) []*tbaseequipment.TBaseEquipment {
	others := make([]*tbaseequipment.TBaseEquipment, 0, len(equipments))
	breakers := make([]*tbaseequipment.TBaseEquipment, 0, len(equipments))

	for _, equipment := range equipments {
		if equipment.EquipmentType == nil {
			continue
		}

		if int(*equipment.EquipmentType) == equipment_type_enum.BREAKER.GetEquipmentTypeLabel() {
			breakers = append(breakers, equipment)
			continue
		}

		others = append(others, equipment)
	}

	if len(others) > 0 {
		return others
	}

	return breakers
}

// sumEquipmentPower 累加设备的有功功率实时值，无有效数据时返回nil
func sumEquipmentPower(dtMap map[string]map[string]string, equipments []*tbaseequipment.TBaseEquipment) *float64 {
	var value *float64

	for _, equipment := range equipments {
		mapValue := dtMap[DT_YC_KEY+equipment.Mrid+powerKeySuffix(equipment.EquipmentType)]
		if mapValue == nil {
			continue
		}

		// 校验质量码
		quality, exists := mapValue["quality"]
		if !exists || quality == "0" {
			continue
		}

		// 累加功率值
		valueStr, exists := mapValue["value"]
		if !exists || valueStr == "" {
			continue
		}

		currentValue, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			continue
		}

		if value == nil {
			value = &currentValue
		} else {
			sum := *value + currentValue
			value = &sum
		}
	}

	return value
}

func (s *radioAreaMonitorService) GetHistoryUserList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	analysisHistoryYcVoList := make([]*dataquery_api.HistoryRecordVo, 0)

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
	// 3. 查询台区下的光储充等设备
	// 断路器（塑壳）代表台区关口总功率，与其他设备同时存在时会重复计算，不参与聚合
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type").
		Where("radio_area_mrid = ? AND radio_area_mrid IS NOT NULL", mrid).
		Where("equipment_type IN ?", historyAggregationTypeLabels())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return analysisHistoryYcVoList, nil
	}

	// 4. 构建测点MRID列表，每台设备只取对应类型的有功功率测点
	mridList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+powerKeySuffix(equipment.EquipmentType))
	}

	// 5. 查询历史数据，并按测点MRID建立索引
	temp, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	historyMap := make(map[string][]*dataquery_api.HistoryRecordData, len(temp))
	for _, vo := range temp {
		historyMap[vo.Mrid] = append(historyMap[vo.Mrid], vo.Data...)
	}

	// 6. 按设备类型分组
	listMap := make(map[int][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipType := int(*equipment.EquipmentType)
			listMap[equipType] = append(listMap[equipType], equipment)
		}
	}

	// 7. 按类型聚合数据
	for _, equipType := range historyAggregationTypes {
		equipments, exists := listMap[equipType.GetEquipmentTypeLabel()]
		if !exists {
			continue
		}
		analysisHistoryYcVoList = append(analysisHistoryYcVoList, s.aggregateHistoryByType(historyMap, equipments, equipType))
	}

	// 8. 负荷单独处理
	loadMrid := []string{mrid + ":loadPac"}
	loadList, err := s.historyService.GetHistoryRecordVoList(ctx, loadMrid, beginTime, endTime)
	if err == nil {
		// 设置负荷类型标识
		for _, vo := range loadList {
			vo.Mrid = string(equipment_type_enum.NORMAL_LOAD)
		}
		analysisHistoryYcVoList = append(analysisHistoryYcVoList, loadList...)
	}

	return analysisHistoryYcVoList, nil
}

func NewRadioAreaMonitorService(srv srv_interface.Service) srv_interface.RadioAreaMonitorService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &radioAreaMonitorService{
		dasConfigSrv:   srv,
		dataQuerySrv:   srv.DataQueryService(),
		historyService: srv.DataQueryService().HistoryService(),
		redisCli:       redisCli,
	}
}

// historyAggregationTypes 台区历史曲线按设备类型分条输出的类型及顺序
// 断路器（塑壳）代表台区关口总功率，不在此列，避免与光储充等设备重复累加
var historyAggregationTypes = []equipment_type_enum.EquipmentTypeEnum{
	equipment_type_enum.TRANSFORMER,
	equipment_type_enum.PHOTOVOLTAIC,
	equipment_type_enum.STORAGE,
	equipment_type_enum.CHARGING,
	equipment_type_enum.BIOGAS,
}

// historyAggregationTypeLabels 参与台区历史曲线聚合的设备类型标签值
func historyAggregationTypeLabels() []int {
	labels := make([]int, 0, len(historyAggregationTypes))
	for _, equipType := range historyAggregationTypes {
		labels = append(labels, equipType.GetEquipmentTypeLabel())
	}
	return labels
}

// aggregateHistoryByType 按设备类型聚合该类型下所有设备的历史功率曲线
// historyMap: 测点MRID -> 历史数据
func (s *radioAreaMonitorService) aggregateHistoryByType(
	historyMap map[string][]*dataquery_api.HistoryRecordData,
	equipments []*tbaseequipment.TBaseEquipment,
	equipType equipment_type_enum.EquipmentTypeEnum,
) *dataquery_api.HistoryRecordVo {
	ycVo := &dataquery_api.HistoryRecordVo{}
	ycVo.Mrid = string(equipType)

	data := make([]*dataquery_api.HistoryRecordData, 0)
	for _, equipment := range equipments {
		data = append(data, historyMap[equipment.Mrid+powerKeySuffix(equipment.EquipmentType)]...)
	}

	// 合并相同时间点的数据
	dataList := s.merge(data)

	// 按时间排序
	sort.Slice(dataList, func(i, j int) bool {
		return dataList[i].Time < dataList[j].Time
	})

	ycVo.Data = dataList
	ycVo.Total = len(dataList)

	return ycVo
}

// merge 按时间戳合并历史数据
// 参数 list: 历史数据列表
// 返回: 合并后的历史数据列表
func (s *radioAreaMonitorService) merge(list []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	if len(list) == 0 {
		return list
	}

	// 使用map进行分组合并
	resultMap := make(map[string]*dataquery_api.HistoryRecordData)
	for _, data := range list {
		if existing, exists := resultMap[data.TimeStr]; exists {
			// 如果存在相同时间戳的数据，累加value
			existing.Value = existing.Value + data.Value
		} else {
			// 不存在则复制一份数据
			resultMap[data.TimeStr] = &dataquery_api.HistoryRecordData{
				Mrid:    data.Mrid,
				Time:    data.Time,
				TimeStr: data.TimeStr,
				Value:   data.Value,
			}
		}
	}

	// 将map转换为切片
	result := make([]*dataquery_api.HistoryRecordData, 0, len(resultMap))
	for _, data := range resultMap {
		result = append(result, data)
	}

	return result
}

// getCapacity 计算设备容量
// 参数 equipmentList: 设备列表
// 返回: 总容量（如果无数据返回nil）
func (s *radioAreaMonitorService) getCapacity(equipmentList []*tbaseequipment.TBaseEquipment) *float64 {
	var capacity *float64

	for _, equipment := range equipmentList {
		var ratedPower string

		// 解析台账获取额定容量
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			xmlModelUtil := common.NewXmlModelUtil()
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)

			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCapacity" {
						ratedPower = modelXML.Mrid
					}
				}
			}
		}

		// 累加容量
		if ratedPower != "" {
			if powerValue, err := strconv.ParseFloat(ratedPower, 64); err == nil {
				if capacity == nil {
					capacity = &powerValue
				} else {
					sum := *capacity + powerValue
					capacity = &sum
				}
			}
		}
	}

	return capacity
}
