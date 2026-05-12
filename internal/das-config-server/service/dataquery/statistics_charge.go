package dataquery

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/enums/charge_status_enum"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"sort"
)

// ChargingList 通过用户mrid获取充电桩数据-配网
func (s *statisticsService) ChargingList(ctx context.Context, userMrid string) (*dataquery_api.ChargingVO, error) {
	chargingVO := &dataquery_api.ChargingVO{}
	// 1. 查询用户下的所有充电桩设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("electricity_user_mrid = ?", userMrid).
		Where("equipment_type = ?", equipment_type_enum.CHARGING.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return chargingVO, nil
	}
	// 2. 初始化统计值
	chargingVO.Sum = len(equipmentList)
	chargingVO.Fault = 0
	chargingVO.Free = 0
	chargingVO.Charging = 0

	// 3. 构建Redis查询键和类型映射
	ycSet := make(map[string]bool)
	typeMap := make(map[string]string)
	for _, equipment := range equipmentList {
		// 随州充电桩兼容
		ycSet[DT_CALC_KEY+equipment.Mrid+":ChaW"] = true

		// 有功功率自适配，根据量测类型查询功率属性
		var scadaYc tscadayc.TScadaYc
		if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tscadayc.TScadaYc{}).
			Where("equipment_mrid = ?", equipment.Mrid).
			Where("type = ?", 19).
			First(&scadaYc).Error; err == nil && scadaYc.Mrid != "" {

			typeMap[equipment.Mrid] = scadaYc.ProAttr
			ycSet[DT_YC_KEY+scadaYc.Mrid] = true
		} else {
			ycSet[DT_YC_KEY+equipment.Mrid+":ChaW"] = true
		}

		ycSet[DT_YC_KEY+equipment.Mrid+":ChaAlm"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Out_A"] = true
		ycSet[DT_STATISTICS_KEY+equipment.Mrid+":ChaW_Hours"] = true
		ycSet[DT_STATISTICS_KEY+equipment.Mrid+":ChadWh"] = true
	}
	ycList := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycList = append(ycList, key)
	}
	// 4. 批量查询Redis
	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)

	// 5. 遍历设备累加数据
	activeSum := 0.0
	electricitySum := 0.0
	hoursSum := 0.0
	userList := make([]*dataquery_api.ChargingUserVO, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		vo := &dataquery_api.ChargingUserVO{}
		vo.Mrid = equipment.Mrid
		vo.Name = equipment.Name

		// 有功功率（优先使用typeMap中的属性，否则使用ChaW）
		powerKey := DT_YC_KEY + equipment.Mrid + ":ChaW"
		if proAttr, exists := typeMap[equipment.Mrid]; exists {
			powerKey = DT_YC_KEY + equipment.Mrid + ":" + proAttr
		}

		active := s.getDtDoubleValue(ycMap, powerKey, nil)
		if active == nil {
			active = s.getDtDoubleValue(ycMap, DT_CALC_KEY+equipment.Mrid+":ChaW", nil)
		}

		vo.Power = converter.Float64Value(active)

		// 累加有功
		if active != nil {
			activeSum += *active
		}

		// 状态判断
		status := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":ChaAlm", nil)

		if status != nil {
			if *status != 0 {
				vo.Status = int(*status)
				chargingVO.Charging++
			} else {
				vo.Status = charge_status_enum.FREE.GetLabel()
				chargingVO.Free++
			}
		} else if active != nil {
			if *active != 0 {
				vo.Status = charge_status_enum.CHARGING.GetLabel()
				chargingVO.Charging++
			} else {
				vo.Status = charge_status_enum.FREE.GetLabel()
				chargingVO.Free++
			}
		} else {
			vo.Status = charge_status_enum.FREE.GetLabel()
			chargingVO.Free++
		}

		// 电流
		current := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Out_A", nil)
		vo.Current = converter.Float64Value(current)

		// 电量
		electricity := s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":ChadWh", nil)
		vo.Electricity = converter.Float64Value(electricity)

		// 累加电量
		if electricity != nil {
			electricitySum += *electricity
		}

		// 时长
		hours := s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":ChaW_Hours", nil)
		vo.Hours = converter.Float64Value(hours)

		// 累加时长
		if hours != nil {
			hoursSum += *hours
		}

		userList = append(userList, vo)
	}

	// 6. 设置统计值
	chargingVO.Power = activeSum
	chargingVO.Electricity = electricitySum
	chargingVO.Hours = hoursSum
	chargingVO.UserList = userList

	return chargingVO, nil
}

// ChargingPowerLine 充电桩功率曲线查询-配网
func (s *statisticsService) ChargingPowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error) {
	// 2. 时间转换为时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)

	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}

	// 3. 查询用户下的所有充电设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid").
		Where("electricity_user_mrid = ?", mrid)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}

	// 4. 构建MRID列表（功率类型自适应）
	mridList := make([]string, 0, len(equipmentList))
	tempList := make([]string, 0, len(equipmentList))

	for _, equipment := range equipmentList {
		// 有功功率自适配，根据量测类型查询功率属性
		var scadaYc tscadayc.TScadaYc
		if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tscadayc.TScadaYc{}).
			Where("equipment_mrid = ?", equipment.Mrid).
			Where("type = ?", 19).
			First(&scadaYc).Error; err == nil && scadaYc.Mrid != "" {

			mridList = append(mridList, scadaYc.Mrid)
		} else {
			mridList = append(mridList, equipment.Mrid+":ChaW")
		}

		// 武汉豫迁村充电桩问题兼容
		tempList = append(tempList, equipment.Mrid+":In_A_PV2")
	}

	// 5. 查询历史数据
	historyYc, err := s.historyService.GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return nil, err
	}

	// 6. 如果查询结果为空，使用备用列表查询（兼容性处理）
	if len(historyYc) == 0 {
		historyYc, err = s.historyService.GetHistoryRecordVoList(ctx, tempList, beginTime, endTime)
		if err != nil {
			return nil, err
		}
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
