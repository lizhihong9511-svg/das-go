package dataquery

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"sort"
	"strconv"
)

// PhotovoltaicPage 分页获取光伏数据-配网
func (s *statisticsService) PhotovoltaicPage(ctx context.Context, pageNum int, pageSize int, regionMrid string) (*dataquery_api.PhotovoltaicVO, error) {

	// 调用photovoltaicList获取完整数据
	voResultData, err := s.PhotovoltaicList(ctx, regionMrid)
	if err != nil {
		return nil, err
	}

	// 如果数据不为空且用户列表不为空
	if voResultData != nil && len(voResultData.UserList) > 0 {
		// 对用户列表进行分页
		voResultData.UserList = getPage(voResultData.UserList, pageNum, pageSize)
	}

	return voResultData, nil
}

// PhotovoltaicList 查询区域下全部光伏用户列表
// 参数 regionMrid: 区域MRID
// 返回: 光伏统计数据
func (s *statisticsService) PhotovoltaicList(ctx context.Context, regionMrid string) (*dataquery_api.PhotovoltaicVO, error) {
	photovoltaicVO := dataquery_api.PhotovoltaicVO{}

	// 1. 获取光伏和变压器类型
	solarType := constant_cache.GetAliasNameConstant().SolarType
	powerTransformerType := constant_cache.GetAliasNameConstant().PowerTransformerType

	if solarType == 0 || powerTransformerType == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "请先配置光伏或者变压器类型!", nil)
	}

	// 2. 查询区域下全部光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "electricity_user_mrid", "radio_area_mrid", "ledger_case").
		Where("subregion_mrid = ?", regionMrid).
		Where("equipment_type = ?", solarType)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return &dataquery_api.PhotovoltaicVO{}, nil
	}

	// 3. 查询该区域下所有台区
	var radioAreaListTemp []*tbaseradioarea.TBaseRadioArea
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid", "name").
		Where("subregion_mrid = ?", regionMrid).
		Find(&radioAreaListTemp).Error; err != nil {
		return nil, err
	}

	if len(radioAreaListTemp) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "系统未查询到该区域台区信息，请检查基础数据！", nil)
	}

	// 台区Map: mrid -> name
	radioAreaMap := make(map[string]string)
	for _, area := range radioAreaListTemp {
		radioAreaMap[area.Mrid] = area.Name
	}

	// 4. 查询该区域下所有用户
	var userListTemp []*tbaseelectricityuser.TBaseElectricityUser
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Select("mrid", "name").
		Where("subregion_mrid = ?", regionMrid).
		Find(&userListTemp).Error; err != nil {
		return nil, err
	}

	if len(userListTemp) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "系统未查询到该区域用户信息，请检查基础数据！", nil)
	}

	// 用户Map: mrid -> name
	userMap := make(map[string]string)
	for _, user := range userListTemp {
		userMap[user.Mrid] = user.Name
	}

	// 5. 收集所有台区MRID
	radioAreaSet := make(map[string]bool)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil {
			radioAreaSet[*equipment.RadioAreaMrid] = true
		}
	}

	// 6. 查询区域下全部配变
	radioAreaList := make([]string, 0, len(radioAreaSet))
	for areaMrid := range radioAreaSet {
		radioAreaList = append(radioAreaList, areaMrid)
	}

	var transformerList []*tbaseequipment.TBaseEquipment
	queryTransformer := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "radio_area_mrid").
		Where("subregion_mrid = ?", regionMrid).
		Where("radio_area_mrid IN ?", radioAreaList).
		Where("equipment_type = ?", powerTransformerType)
	if err := queryTransformer.Find(&transformerList).Error; err != nil {
		return nil, err
	}
	// 7. 构建配变统计Redis键
	statList := make(map[string]bool)
	for _, equipment := range transformerList {
		statList[DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Day"] = true
		statList[DT_YC_KEY+equipment.Mrid+":RevWh"] = true
	}

	statListSlice := make([]string, 0, len(statList))
	for key := range statList {
		statListSlice = append(statListSlice, key)
	}

	// 批量查询Redis
	statMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, statListSlice)
	if err != nil {
		return nil, err
	}
	// 8. 构建台区->配变映射
	areaTransformerMap := make(map[string]string)
	for _, transformer := range transformerList {
		if transformer.RadioAreaMrid != nil && *transformer.RadioAreaMrid != "" {
			if _, exists := areaTransformerMap[*transformer.RadioAreaMrid]; !exists {
				areaTransformerMap[*transformer.RadioAreaMrid] = transformer.Mrid
			}
		}
	}

	// 9. 按用户分组设备
	listMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.ElectricityUserMrid != nil && *equipment.ElectricityUserMrid != "" {
			listMap[*equipment.ElectricityUserMrid] = append(listMap[*equipment.ElectricityUserMrid], equipment)
		}
	}

	// 10. 构建Redis查询键
	ycList := make(map[string]bool)
	yxList := make(map[string]bool)
	calcList := make(map[string]bool)

	for _, equipment := range equipmentList {
		ycList[DT_YC_KEY+equipment.Mrid+":TotW"] = true
		ycList[DT_YC_KEY+equipment.Mrid+":DWh"] = true
		ycList[DT_YC_KEY+equipment.Mrid+":TotVar"] = true
		ycList[DT_YC_KEY+equipment.Mrid+":TotWh"] = true
		// 运行状态监视遥信：故障停运、限电停机、点检，动作(=1)时判定为异常
		yxList[DT_YX_KEY+equipment.Mrid+":"+pv_flt_stop] = true
		yxList[DT_YX_KEY+equipment.Mrid+":"+pv_lim_pwr_stop] = true
		yxList[DT_YX_KEY+equipment.Mrid+":"+pv_test_alm] = true
		calcList[IOT_KEY+equipment.Mrid] = true
	}
	ycListSlice := make([]string, 0, len(ycList))
	for key := range ycList {
		ycListSlice = append(ycListSlice, key)
	}

	yxListSlice := make([]string, 0, len(yxList))
	for key := range yxList {
		yxListSlice = append(yxListSlice, key)
	}

	calcListSlice := make([]string, 0, len(calcList))
	for key := range calcList {
		calcListSlice = append(calcListSlice, key)
	}
	// 查设备实时数据
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycListSlice)
	if err != nil {
		return nil, err
	}
	// 遥信数据（YX）
	yxMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, yxListSlice)
	if err != nil {
		return nil, err
	}
	statusMap, err := utils.PipGetData2Map(ctx, s.redisCli.Client, calcListSlice)
	if err != nil {
		return nil, err
	}
	// 11. 累加到统计值
	userList := make([]*dataquery_api.PhotovoltaicUserVO, 0)
	var capacitySum *float64
	activeSum := 0.0
	powerDay := 0.0
	powerSum := 0.0
	deliveryDay := 0.0
	deliverySum := 0.0
	// 遍历每个用户
	for userMrid, equipments := range listMap {
		if userMrid == "" {
			log.Infof("用户不存在")
			continue
		}
		if _, ok := userMap[userMrid]; !ok {
			log.Infof("用户不存在")
			continue
		}
		userVO := &dataquery_api.PhotovoltaicUserVO{}
		if len(equipments) == 0 {
			log.Infof("用户关联设备为空" + userMrid)
			continue
		}
		var active, reactive, capacity, dayPower, sumPower *float64
		status := 0
		rated := 0.0
		power := 0.0
		// yxAbnormal 任一设备故障停运/限电停机/点检遥信动作 → 运行状态异常
		yxAbnormal := false

		// 遍历用户下的每个设备
		for _, equipment := range equipments {
			// 有功
			active = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", active)
			// 无功
			reactive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotVar", reactive)
			// 日发电
			dayPower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DWh", dayPower)
			// 累计发电
			sumPower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotWh", sumPower)
			// 状态
			status = s.getDtIntegerValuePlus(statusMap, IOT_KEY+equipment.Mrid, status)
			// 遥信监视：故障停运、限电停机、点检任一动作视为异常
			for _, yxSuffix := range []string{pv_flt_stop, pv_lim_pwr_stop, pv_test_alm} {
				yxKey := DT_YX_KEY + equipment.Mrid + ":" + yxSuffix
				if value, ok := utils.ParseYxIntValue(yxMap, yxKey); ok && value == 1 {
					yxAbnormal = true
				}
			}

			// 台账解析
			if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
				xmlModelUtil := common.XmlModelUtil{}
				baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
				err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
				if err != nil {
					log.Errorf("台账解析失败")
					continue
				}

				if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
					for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
						if modelXML.Name == "RatedCapacity" {
							ratedPowerStr := modelXML.Mrid
							if ratedPowerStr != "" {
								ratedPower, err := strconv.ParseFloat(ratedPowerStr, 64)
								if err == nil {
									if capacity == nil {
										capacity = &ratedPower
									} else {
										*capacity += ratedPower
									}
									rated += ratedPower
								}
							}
						}
					}

					// 实时功率
					keyValue := DT_YC_KEY + equipment.Mrid + ":TotW"
					if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
						power += value
					}

				} else {
					log.Infof("台账不存在" + equipment.Name)
				}
			}
		}

		// 计算调节能力
		rangeDO := utils.GetPvAdjustRange(power, rated)

		userVO.ActiveOutput = converter.Float64Value(active)
		userVO.ReactiveOutput = converter.Float64Value(reactive)
		userVO.DownAdjustment = rangeDO.DownValue
		userVO.UpAdjustment = rangeDO.UpValue

		if capacity != nil {
			userVO.InstalledCapacity = *capacity
			userVO.OperatingCapacity = *capacity
		}

		if dayPower != nil {
			userVO.TodayPower = *dayPower
		}

		if sumPower != nil {
			userVO.SumPower = *sumPower
		}

		// 状态（终端在线且无故障停运/限电停机/点检动作才算正常）
		if status > 0 && !yxAbnormal {
			userVO.Status = 1
		} else {
			userVO.Status = 0
		}

		// 台区名、用户名
		radioArea := ""
		if equipments[0].RadioAreaMrid != nil {
			radioArea = *equipments[0].RadioAreaMrid
		}

		userVO.UserMrid = userMrid
		userVO.UserName = userMap[userMrid]
		if userVO.UserName == "" {
			userVO.UserName = "未知用户"
		}

		userVO.RadioAreaMrid = radioArea
		userVO.RadioAreaName = radioAreaMap[radioArea]
		if userVO.RadioAreaName == "" {
			userVO.RadioAreaName = "未知台区"
		}

		userList = append(userList, userVO)

		// 累加统计值
		if capacity != nil {
			if capacitySum == nil {
				capacitySum = capacity
			} else {
				*capacitySum += *capacity
			}
		}

		if active != nil {
			activeSum += *active
		}

		if dayPower != nil {
			powerDay += *dayPower
		}

		if sumPower != nil {
			powerSum += *sumPower
		}
	}
	// 12. 计算外送量
	for areaMrid := range radioAreaSet {
		transformerMrid := areaTransformerMap[areaMrid]

		// 日外送
		deliveryDayValue := s.getDtDoubleValue(statMap, DT_STATISTICS_KEY+transformerMrid+":RevWh_Day", &deliveryDay)
		if deliveryDayValue != nil {
			deliveryDay = *deliveryDayValue
		}
		log.Infof("台区%s配变%s今日外送%f", areaMrid, transformerMrid, deliveryDay)

		// 累计外送
		deliverySumValue := s.getDtDoubleValue(statMap, DT_YC_KEY+transformerMrid+":RevWh", &deliverySum)
		if deliverySumValue != nil {
			deliverySum = *deliverySumValue
		}
		log.Infof("台区%s配变%s累计外送%f", areaMrid, transformerMrid, deliverySum)
	}

	photovoltaicVO.TodayDelivery = deliveryDay
	photovoltaicVO.SumDelivery = deliverySum

	todayConsumption := powerDay - deliveryDay
	if todayConsumption < 0 {
		todayConsumption = 0
	}
	photovoltaicVO.TodayConsumption = todayConsumption

	sumConsumption := powerSum - deliverySum
	if sumConsumption < 0 {
		sumConsumption = 0
	}
	photovoltaicVO.SumConsumption = sumConsumption

	// 13. 按用户名排序
	sort.Slice(userList, func(i, j int) bool {
		if userList[i].UserName == userList[j].UserName {
			return false
		}
		if userList[i].UserName == "" {
			return true
		}
		if userList[j].UserName == "" {
			return false
		}
		return userList[i].UserName < userList[j].UserName
	})

	photovoltaicVO.UserList = userList

	if len(userList) > 0 {
		photovoltaicVO.UserNums = len(userList)
	}

	if capacitySum != nil {
		photovoltaicVO.Capacity = *capacitySum
	}

	photovoltaicVO.Output = activeSum

	return &photovoltaicVO, nil
}

// PhotovoltaicStationInfo 获取光伏电站运行信息
// 参数 userMrid: 用户MRID
// 返回: 光伏电站运行信息VO
func (s *statisticsService) PhotovoltaicStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error) {
	photovoltaicVO := &dataquery_api.PhotovoltaicStationVO{}

	// 1. 查询光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "electricity_user_mrid", "ledger_case", "name").
		Where("electricity_user_mrid = ?", userMrid).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return photovoltaicVO, nil
	}

	// 2. 构建Redis查询键列表
	ycList := make([]string, 0, len(equipmentList)*4)
	yxList := make([]string, 0, len(equipmentList)*3)
	stsList := make([]string, 0, len(equipmentList))
	calcList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		// 运行状态监视遥信：故障停运、限电停机、点检，动作(=1)时判定为异常
		yxList = append(yxList, DT_YX_KEY+equipment.Mrid+":"+pv_flt_stop)
		yxList = append(yxList, DT_YX_KEY+equipment.Mrid+":"+pv_lim_pwr_stop)
		yxList = append(yxList, DT_YX_KEY+equipment.Mrid+":"+pv_test_alm)
		ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
		ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":DWh")
		stsList = append(stsList, DT_STATISTICS_KEY+equipment.Mrid+":MonthWh")
		ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotWh")
		stsList = append(stsList, DT_STATISTICS_KEY+equipment.Mrid+":WeekWh")
		calcList = append(calcList, IOT_KEY+equipment.Mrid)
	}

	// 3. 批量查询Redis数据
	// 遥测数据（YC）
	dtYcMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
	if err != nil {
		return nil, err
	}

	// 遥信数据（YX）
	dtYxMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, yxList)
	if err != nil {
		return nil, err
	}

	dtWeekMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, stsList)
	statusMap, err := utils.PipGetData2Map(ctx, s.redisCli.Client, calcList)
	if err != nil {
		return nil, err
	}

	// 4. 累加统计值
	var active, monthWh, dayPower, sumPower, weekPower *float64
	var status int
	// yxAbnormal 任一设备故障停运/限电停机/点检遥信动作 → 运行状态异常
	yxAbnormal := false
	for _, equipment := range equipmentList {
		// 有功
		active = s.getDtValue(dtYcMap, DT_YC_KEY+equipment.Mrid+":TotW", active)
		// 日发电
		dayPower = s.getDtValue(dtYcMap, DT_YC_KEY+equipment.Mrid+":DWh", dayPower)
		// 周发电
		weekPower = s.getDtValue(dtWeekMap, DT_STATISTICS_KEY+equipment.Mrid+":WeekWh", weekPower)
		// 月发电
		monthWh = s.getDtValue(dtWeekMap, DT_STATISTICS_KEY+equipment.Mrid+":MonthWh", monthWh)
		// 累计发电
		sumPower = s.getDtValue(dtYcMap, DT_YC_KEY+equipment.Mrid+":TotWh", sumPower)
		// 状态
		status = s.getDtIntegerValuePlus(statusMap, IOT_KEY+equipment.Mrid, status)
		// 遥信监视：故障停运、限电停机、点检任一动作视为异常
		for _, yxSuffix := range []string{pv_flt_stop, pv_lim_pwr_stop, pv_test_alm} {
			yxKey := DT_YX_KEY + equipment.Mrid + ":" + yxSuffix
			if value, ok := utils.ParseYxIntValue(dtYxMap, yxKey); ok && value == 1 {
				yxAbnormal = true
			}
		}
	}

	// 5. 设置运行状态（终端在线且无故障停运/限电停机/点检动作才算正常）
	if status > 0 && !yxAbnormal {
		photovoltaicVO.Status = 1
	} else {
		photovoltaicVO.Status = 0
	}

	// 6. 设置功率数据
	if active != nil {
		photovoltaicVO.ActivePower = *active
	}

	if dayPower != nil {
		photovoltaicVO.TodayPower = *dayPower
	}

	if monthWh != nil {
		if dayPower != nil {
			photovoltaicVO.MonthPower = *monthWh + *dayPower
		} else {
			photovoltaicVO.MonthPower = *monthWh
		}
	}
	if weekPower != nil {
		if dayPower != nil {
			photovoltaicVO.WeekPower = *weekPower + *dayPower
		} else {
			photovoltaicVO.WeekPower = *weekPower
		}
	}
	if sumPower != nil {
		photovoltaicVO.SumPower = *sumPower
	}
	//如果周发电数据大于月发电数据，将月数据置为周
	if photovoltaicVO.WeekPower > photovoltaicVO.MonthPower {
		photovoltaicVO.MonthPower = photovoltaicVO.WeekPower
	}
	//如果月发电数据大于总发电数据，将总数据置为月
	if photovoltaicVO.MonthPower > photovoltaicVO.SumPower {
		photovoltaicVO.SumPower = photovoltaicVO.MonthPower
	}
	return photovoltaicVO, nil
}

// PhotovoltaicLine 查询光伏历史曲线数据
// 参数 beginTime: 开始时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 endTime: 结束时间（格式：yyyy-MM-dd HH:mm:ss）
// 参数 subregionMrid: 子区域MRID
// 返回: 按时间排序的光伏功率历史数据
func (s *statisticsService) PhotovoltaicLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.HistoryRecordData, error) {

	// 2. 时间转换为时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)
	if beginTimeMs == 0 || endTimeMs == 0 {
		return nil, fmt.Errorf("时间参数错误")
	}
	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}

	// 3. 查询区域下的所有光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid").
		Where("subregion_mrid = ?", subregionMrid).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}

	// 4. 构建MRID列表（mrid:TotW）
	mridList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+":TotW")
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
