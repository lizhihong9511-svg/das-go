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
	"strings"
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

	// 3. 构建Redis查询键
	ids := make(map[string]bool)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType == nil {
			continue
		}

		equipType := int(*equipment.EquipmentType)
		key := DT_YC_KEY + equipment.Mrid + ":TotW"

		switch equipType {
		case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
			fallthrough
		case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
			key = DT_YC_KEY + equipment.Mrid + ":TotW"
		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			key = DT_YC_KEY + equipment.Mrid + ":ChaW"
		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			key = DT_YC_KEY + equipment.Mrid + ":TotW_SE"
		case equipment_type_enum.WIND.GetEquipmentTypeLabel():
			key = DT_YC_KEY + equipment.Mrid + ":Out_W_Fan"
		case equipment_type_enum.BREAKER.GetEquipmentTypeLabel():
			key = DT_YC_KEY + equipment.Mrid + ":TotW"
		default:
			key = DT_YC_KEY + equipment.Mrid + ":TotW"
		}

		ids[key] = true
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

		// 计算功率
		var value *float64

		for _, equipment := range equipments {
			if equipment.EquipmentType == nil {
				continue
			}

			equipType := int(*equipment.EquipmentType)

			// 获取不同类型设备的Redis数据
			mapData := dtMap[DT_YC_KEY+equipment.Mrid+":TotW"]
			mapCharging := dtMap[DT_YC_KEY+equipment.Mrid+":ChaW"]
			mapStorage := dtMap[DT_YC_KEY+equipment.Mrid+":TotW_SE"]
			mapWind := dtMap[DT_YC_KEY+equipment.Mrid+":Out_W_Fan"]

			var mapValue map[string]string

			switch equipType {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				fallthrough
			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				if mapData != nil {
					mapValue = mapData
				}
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				if mapCharging != nil {
					mapValue = mapCharging
				}
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				if mapStorage != nil {
					mapValue = mapStorage
				}
			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				if mapWind != nil {
					mapValue = mapWind
				}
			case equipment_type_enum.BREAKER.GetEquipmentTypeLabel():
				if mapData != nil {
					mapValue = mapData
				}
			default:
				if mapData != nil {
					mapValue = mapData
				}
			}

			// 判空
			if mapValue == nil {
				continue
			}

			// 校验质量码
			quality, exists := mapValue["quality"]
			if !exists || quality == "0" {
				continue
			}

			// 累加功率值
			if valueStr, exists := mapValue["value"]; exists && valueStr != "" {
				if currentValue, err := strconv.ParseFloat(valueStr, 64); err == nil {
					if value == nil {
						value = &currentValue
					} else {
						sum := *value + currentValue
						value = &sum
					}
				}
			}
		}

		radioAreaUserVO.Value = value
		result = append(result, radioAreaUserVO)
	}
	return result, nil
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
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid = ? AND radio_area_mrid IS NOT NULL", mrid)
	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return analysisHistoryYcVoList, nil
	}
	// 4. 构建设备MRID列表
	mridList := make([]string, 0)
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+":TotW")
		// 充电枪
		mridList = append(mridList, equipment.Mrid+":ChaW")
		// 储能
		mridList = append(mridList, equipment.Mrid+":TotW_SE")
	}
	// 5. 查询历史数据
	temp, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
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
	if _, exists := listMap[equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()]; exists {
		vo := s.getVo(temp, listMap, equipment_type_enum.TRANSFORMER)
		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
	}

	if _, exists := listMap[equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()]; exists {
		vo := s.getVo(temp, listMap, equipment_type_enum.PHOTOVOLTAIC)
		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
	}

	if _, exists := listMap[equipment_type_enum.STORAGE.GetEquipmentTypeLabel()]; exists {
		vo := s.getVo(temp, listMap, equipment_type_enum.STORAGE)
		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
	}

	if _, exists := listMap[equipment_type_enum.CHARGING.GetEquipmentTypeLabel()]; exists {
		vo := s.getVo(temp, listMap, equipment_type_enum.CHARGING)
		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
	}

	if _, exists := listMap[equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()]; exists {
		vo := s.getVo(temp, listMap, equipment_type_enum.BIOGAS)
		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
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

// getVo 按设备类型聚合历史数据
func (s *radioAreaMonitorService) getVo(
	temp []*dataquery_api.HistoryRecordVo,
	listMap map[int][]*tbaseequipment.TBaseEquipment,
	key equipment_type_enum.EquipmentTypeEnum,
) *dataquery_api.HistoryRecordVo {
	ycVo := &dataquery_api.HistoryRecordVo{}
	ycVo.Mrid = string(key)

	data := make([]*dataquery_api.HistoryRecordData, 0)

	// 确定Redis键后缀
	identify := ":TotW"
	switch key {
	case equipment_type_enum.STORAGE:
		identify = ":TotW_SE"
	case equipment_type_enum.CHARGING:
		identify = ":ChaW"
	}

	// 获取该类型的设备列表
	equipments, exists := listMap[key.GetEquipmentTypeLabel()]
	if !exists {
		return ycVo
	}

	// 遍历历史数据，匹配设备MRID
	for _, vo := range temp {
		for _, equipment := range equipments {
			keyStr := equipment.Mrid + identify
			if strings.Contains(vo.Mrid, keyStr) {
				data = append(data, vo.Data...)
			}
		}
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
