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
	"math"
	"sort"
	"strconv"
	"strings"
)

func (s *statisticsService) GetConsumeRate(ctx context.Context, radioAreaMrids []string) ([]*dataquery_api.ConsumeRateVO, error) {
	res := make([]*dataquery_api.ConsumeRateVO, 0)
	// 1. 校验参数
	if len(radioAreaMrids) == 0 {
		return res, nil
	}
	// 2. 查询台区下的所有设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "radio_area_mrid").
		Where("radio_area_mrid IN ?", radioAreaMrids)
	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return res, nil
	}
	// 3. 按台区分组设备
	areaMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			areaMap[*equipment.RadioAreaMrid] = append(areaMap[*equipment.RadioAreaMrid], equipment)
		}
	}
	// 4. 遍历每个台区计算消纳率
	for radioAreaMrid, equipments := range areaMap {
		vo := &dataquery_api.ConsumeRateVO{
			RadioAreaMrid: radioAreaMrid,
		}

		if len(equipments) == 0 {
			res = append(res, vo)
			continue
		}

		// 按设备类型分组
		typeMap := make(map[int][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range equipments {
			if equipment.EquipmentType != nil {
				typeMap[int(*equipment.EquipmentType)] = append(typeMap[int(*equipment.EquipmentType)], equipment)
			}
		}

		// 构建Redis查询键
		ycSet := make(map[string]bool)
		for equipType, typeEquipments := range typeMap {
			for _, equipment := range typeEquipments {
				switch equipType {
				case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
					// 光伏日发电量
					ycSet[DT_YC_KEY+equipment.Mrid+":DWh"] = true
				case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
					// 配变反向电量
					ycSet[DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Day"] = true
				}
			}
		}

		ycKeys := make([]string, 0, len(ycSet))
		for key := range ycSet {
			ycKeys = append(ycKeys, key)
		}

		// 批量查询Redis
		ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycKeys)

		// 累加光伏日发电量和配变反向电量
		var photovoltaicDay, revWh *float64
		for key, data := range ycMap {
			if data == nil {
				continue
			}

			if strings.Contains(key, ":DWh") {
				// 光伏日发电量
				photovoltaicDay = s.getDtDoubleValue(ycMap, key, photovoltaicDay)
			} else if strings.Contains(key, ":RevWh_Day") {
				// 配变反向电量
				revWh = s.getDtDoubleValue(ycMap, key, revWh)
			}
		}

		// 计算消纳率
		// 公式: (今日新能源发电量 - 系统下所有台区变压器反向电量) / 今日新能源发电量 × 100
		if converter.Float64Value(photovoltaicDay) == 0 || converter.Float64Value(photovoltaicDay) <= converter.Float64Value(revWh) {
			// 如果新能源发电量为0或小于反向电量，消纳率为100%
			hundred := 100.0
			vo.Consume = &hundred
		} else {
			consumeRate := (converter.Float64Value(photovoltaicDay) - converter.Float64Value(revWh)) / converter.Float64Value(photovoltaicDay) * 100
			vo.Consume = &consumeRate
		}

		res = append(res, vo)
	}

	return res, nil
}

// EnergyStorageList 通过区域mrid获取储能数据-配网
func (s *statisticsService) EnergyStorageList(ctx context.Context, regionMrid string) (*dataquery_api.EnergyStorageVO, error) {
	energyStorageVO := &dataquery_api.EnergyStorageVO{}

	// 1. 获取储能设备类型
	storageType := constant_cache.GetAliasNameConstant().StorageType
	if storageType == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "系统未查询到储能设备类型，请检查基础数据！", nil)
	}
	// 2. 查询区域下全部储能设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "ledger_case", "radio_area_mrid", "electricity_user_mrid").
		Where("subregion_mrid = ?", regionMrid).
		Where("equipment_type = ?", storageType)

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return energyStorageVO, nil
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
		if area.Name != "" {
			radioAreaMap[area.Mrid] = area.Name
		}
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
		if user.Name != "" {
			userMap[user.Mrid] = user.Name
		}
	}

	// 5. 按用户分组设备
	listMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.ElectricityUserMrid != nil && *equipment.ElectricityUserMrid != "" {
			listMap[*equipment.ElectricityUserMrid] = append(listMap[*equipment.ElectricityUserMrid], equipment)
		}
	}
	// 6. 构建Redis查询键
	ycSet := make(map[string]bool)
	stsSet := make(map[string]bool)

	for _, equipment := range equipmentList {
		ycSet[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS1"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS2"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS3"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS4"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS5"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Chad_Wh_Tot"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Tot"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Day"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Day"] = true
	}

	ycList := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycList = append(ycList, key)
	}

	stsList := make([]string, 0, len(stsSet))
	for key := range stsSet {
		stsList = append(stsList, key)
	}
	// 7. 批量查询Redis
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
	if err != nil {
		return nil, err
	}
	weekMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, stsList)
	if err != nil {
		return nil, err
	}
	// 8. 累加到统计值
	userList := make([]*dataquery_api.EnergyStorageUserVO, 0)
	var installedCapacitySum, chargePowerSum, upAdjustmentSum, downAdjustmentSum, todayChargeSum, todayDischargeSum *float64
	// 遍历每个用户
	for userMrid, equipments := range listMap {
		if userMrid == "" || userMap[userMrid] == "" {
			log.Infof("用户不存在")
			continue
		}

		userVO := &dataquery_api.EnergyStorageUserVO{}

		if len(equipments) == 0 {
			log.Infof("用户关联设备为空" + userMrid)
			continue
		}

		installedCapacity := 0.0
		realOutput := 0.0
		todayCharge := 0.0
		todayDischarge := 0.0
		upAdjustment := 0.0
		downAdjustment := 0.0
		soc := 0.0
		chargeTimes := 0
		dischargeTimes := 0
		chargePowerTotal := 0.0
		dischargePowerTotal := 0.0
		socGreaterThanZeroCount := 0

		// 遍历用户下的每个设备
		for _, equipment := range equipments {
			// 实时出力
			realOutputValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_SE", &realOutput)
			if realOutputValue != nil {
				realOutput = *realOutputValue
			}

			// 日充电量
			todayChargeValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day", &todayCharge)
			if todayChargeValue != nil {
				todayCharge = *todayChargeValue
			}

			// 日放电量
			todayDischargeValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day", &todayDischarge)
			if todayDischargeValue != nil {
				todayDischarge = *todayDischargeValue
			}

			// 累计充电量
			chargePowerTotalValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Tot", &chargePowerTotal)
			if chargePowerTotalValue != nil {
				chargePowerTotal = *chargePowerTotalValue
			}

			// 累计放电量
			dischargePowerTotalValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Tot", &dischargePowerTotal)
			if dischargePowerTotalValue != nil {
				dischargePowerTotal = *dischargePowerTotalValue
			}

			// SOC计算
			socCount := s.countSocGreaterThanZero(ycMap, DT_YC_KEY+equipment.Mrid)
			socGreaterThanZeroCount += socCount
			socValue := s.calculateSocSum(ycMap, DT_YC_KEY+equipment.Mrid)
			soc += socValue

			// 日充电次数
			chargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Day", &chargeTimes)
			chargeTimes = converter.IntValue(chargeTimesValue)

			// 日放电次数
			dischargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Day", &dischargeTimes)
			dischargeTimes = converter.IntValue(dischargeTimesValue)

			// 台账解析
			if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
				xmlModelUtil := common.NewXmlModelUtil()
				baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
				if err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto); err != nil {
					log.Errorf("台账解析失败%v", err)
					continue
				}
				if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
					for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
						if modelXML.Name == "RatedCapacity" {
							ratedPowerStr := modelXML.Mrid
							if ratedPowerStr != "" {
								ratedPower, err := strconv.ParseFloat(ratedPowerStr, 64)
								if err == nil {
									installedCapacity += ratedPower
								}
							}
						}
					}
				} else {
					log.Infof("台账不存在" + equipment.Name)
				}
			}
		}

		// 调节能力
		storageAdjustRange := utils.GetStorageAdjustRange(realOutput, installedCapacity)
		userVO.InstalledCapacity = installedCapacity
		userVO.DownAdjustment = storageAdjustRange.DownValue
		userVO.UpAdjustment = storageAdjustRange.UpValue
		userVO.RealOutput = realOutput
		userVO.TodayCharge = todayCharge
		userVO.TodayDischarge = todayDischarge

		// SOC平均值
		if socGreaterThanZeroCount > 0 {
			userVO.Soc = soc / float64(socGreaterThanZeroCount)
		}

		userVO.ChargeTimes = chargeTimes
		userVO.DischargeTimes = dischargeTimes
		userVO.ChargePowerTotal = chargePowerTotal
		userVO.DischargePowerTotal = dischargePowerTotal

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
		installedCapacitySum = s.sumValue(installedCapacity, installedCapacitySum)
		chargePowerSum = s.sumValue(realOutput, chargePowerSum)
		upAdjustmentSum = s.sumValue(upAdjustment, upAdjustmentSum)
		downAdjustmentSum = s.sumValue(downAdjustment, downAdjustmentSum)
		todayChargeSum = s.sumValue(todayCharge, todayChargeSum)
		todayDischargeSum = s.sumValue(todayDischarge, todayDischargeSum)
	}

	// 9. 按用户名排序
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

	energyStorageVO.UserList = userList

	if installedCapacitySum != nil {
		energyStorageVO.InstalledCapacity = *installedCapacitySum
	}

	// 充放电功率逻辑
	if chargePowerSum == nil || *chargePowerSum == 0 {
		energyStorageVO.ChargePower = converter.Float64Value(chargePowerSum)
		energyStorageVO.DischargePower = converter.Float64Value(chargePowerSum)
	} else if *chargePowerSum < 0 {
		energyStorageVO.ChargePower = math.Abs(*chargePowerSum)
		energyStorageVO.DischargePower = 0
	} else {
		energyStorageVO.ChargePower = 0
		energyStorageVO.DischargePower = *chargePowerSum
	}

	energyStorageVO.UserNums = len(userList)
	energyStorageVO.UpAdjustment = upAdjustmentSum
	energyStorageVO.DownAdjustment = downAdjustmentSum

	if todayChargeSum != nil {
		energyStorageVO.TodayCharge = *todayChargeSum
	}

	if todayDischargeSum != nil {
		energyStorageVO.TodayDischarge = *todayDischargeSum
	}
	return energyStorageVO, nil
}

// EnergyStoragePage 分页获取储能数据-配网
func (s *statisticsService) EnergyStoragePage(ctx context.Context, pageNum, pageSize int, regionMrid string) (*dataquery_api.EnergyStorageVO, error) {
	vo := &dataquery_api.EnergyStorageVO{}
	voResultData, err := s.EnergyStorageList(ctx, regionMrid)
	if err != nil {
		return nil, err
	}
	if voResultData != nil && len(voResultData.UserList) > 0 {
		vo = voResultData
		vo.UserList = getPage(voResultData.UserList, pageNum, pageSize)
	}
	return vo, nil
}

// EnergyStorageInfo 查询储能用户电站运行信息
func (s *statisticsService) EnergyStorageInfo(ctx context.Context, userMrid string) (*dataquery_api.EnergyStorageUserVO, error) {
	energyStorageUserVO := &dataquery_api.EnergyStorageUserVO{}

	// 1. 查询用户下的所有储能设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("electricity_user_mrid = ?", userMrid).
		Where("equipment_type = ?", equipment_type_enum.STORAGE.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		log.Infof("用户下没有储能设备: %s", userMrid)
		return energyStorageUserVO, nil
	}
	energyStorageUserVO.UserMrid = userMrid
	// 2. 构建Redis查询键
	ycSet := make(map[string]bool)
	stsSet := make(map[string]bool)
	iotSet := make(map[string]bool)
	yxSet := make(map[string]bool)

	for _, equipment := range equipmentList {
		iotSet[IOT_KEY+equipment.Mrid] = true
		// SOC 口径与自平衡 / 并网SOC维护保持一致：主 SOC 优先、模块 SOC 兜底；
		// 通讯失败遥信用于判定整台储能是否参与 SOC 平均
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC"] = true
		yxSet[DT_YX_KEY+equipment.Mrid+":Comm_Failure"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS1"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS2"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS3"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS4"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":SOC_BMS5"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":Chad_Wh_Tot"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day"] = true
		ycSet[DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Tot"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Wh_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Wh_Month"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Wh_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Wh_Month"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Day"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Month"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Tot"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Day"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Week"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Month"] = true
		stsSet[DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Tot"] = true
	}

	ycList := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycList = append(ycList, key)
	}

	stsList := make([]string, 0, len(stsSet))
	for key := range stsSet {
		stsList = append(stsList, key)
	}

	iotList := make([]string, 0, len(iotSet))
	for key := range iotSet {
		iotList = append(iotList, key)
	}

	yxList := make([]string, 0, len(yxSet))
	for key := range yxSet {
		yxList = append(yxList, key)
	}
	// 3. 批量查询Redis
	ycMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
	weekMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, stsList)
	iotMap, _ := utils.PipGetData2Map(ctx, s.redisCli.Client, iotList)
	yxMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, yxList)

	// 4. 初始化统计变量
	installedCapacity := 0.0
	realOutput := 0.0
	todayCharge := 0.0
	todayDischarge := 0.0
	weekCharge := 0.0
	monthCharge := 0.0
	weekDischarge := 0.0
	monthDischarge := 0.0
	socSum := 0.0
	socValidCount := 0
	chargeTimes := 0
	dischargeTimes := 0
	todayChargeTimes := 0
	todayDischargeTimes := 0
	weekChargeTimes := 0
	monthChargeTimes := 0
	weekDischargeTimes := 0
	monthDischargeTimes := 0
	chargePowerTotal := 0.0
	dischargePowerTotal := 0.0
	status := 0

	// 5. 遍历设备累加数据
	for _, equipment := range equipmentList {
		// 实时出力
		realOutputValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_SE", &realOutput)
		if realOutputValue != nil {
			realOutput = *realOutputValue
		}

		// 日充电量
		todayChargeValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day", &todayCharge)
		if todayChargeValue != nil {
			todayCharge = *todayChargeValue
		}

		// 日放电量
		todayDischargeValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day", &todayDischarge)
		if todayDischargeValue != nil {
			todayDischarge = *todayDischargeValue
		}

		// 累计充电量
		chargePowerTotalValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Tot", &chargePowerTotal)
		if chargePowerTotalValue != nil {
			chargePowerTotal = *chargePowerTotalValue
		}

		// 累计放电量
		dischargePowerTotalValue := s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Tot", &dischargePowerTotal)
		if dischargePowerTotalValue != nil {
			dischargePowerTotal = *dischargePowerTotalValue
		}

		// 周充电量
		weekChargeValue := s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Wh_Week", &weekCharge)
		if weekChargeValue != nil {
			weekCharge = *weekChargeValue
		}

		// 周放电量
		weekDischargeValue := s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Wh_Week", &weekDischarge)
		if weekDischargeValue != nil {
			weekDischarge = *weekDischargeValue
		}

		// 月充电量
		monthChargeValue := s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Wh_Month", &monthCharge)
		if monthChargeValue != nil {
			monthCharge = *monthChargeValue
		}

		// 月放电量
		monthDischargeValue := s.getDtDoubleValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Wh_Month", &monthDischarge)
		if monthDischargeValue != nil {
			monthDischarge = *monthDischargeValue
		}

		// SOC统计：按单台储能计算（主SOC优先、模块SOC兜底），不可用的设备不参与平均
		if equipmentSOC, ok := s.calcStorageSOC(ycMap, yxMap, equipment.Mrid); ok {
			socSum += equipmentSOC
			socValidCount++
		}

		// 状态
		statusValue := s.getDtIntegerValuePlus(iotMap, IOT_KEY+equipment.Mrid, status)
		status = statusValue

		// 日充次数
		todayChargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Day", &todayChargeTimes)
		todayChargeTimes = converter.IntValue(todayChargeTimesValue)

		// 日放次数
		todayDischargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Day", &todayDischargeTimes)
		todayDischargeTimes = converter.IntValue(todayDischargeTimesValue)

		// 周充次数
		weekChargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Week", &weekChargeTimes)
		weekChargeTimes = converter.IntValue(weekChargeTimesValue)

		// 周放次数
		weekDischargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Week", &weekDischargeTimes)
		weekDischargeTimes = converter.IntValue(weekDischargeTimesValue)

		// 月充次数
		monthChargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Month", &monthChargeTimes)
		monthChargeTimes = converter.IntValue(monthChargeTimesValue)

		// 月放次数
		monthDischargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Month", &monthDischargeTimes)
		monthDischargeTimes = converter.IntValue(monthDischargeTimesValue)

		// 累计充电次数
		chargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":Chad_Count_Tot", &chargeTimes)
		chargeTimes = converter.IntValue(chargeTimesValue)

		// 累计放电次数
		dischargeTimesValue := s.getDtIntegerValue(weekMap, DT_STATISTICS_KEY+equipment.Mrid+":DisChad_Count_Tot", &dischargeTimes)
		dischargeTimes = converter.IntValue(dischargeTimesValue)

		// 台账解析
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			xmlModelUtil := common.NewXmlModelUtil()
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)

			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCapacity" {
						ratedPowerStr := modelXML.Mrid
						if ratedPowerStr != "" {
							if ratedPower, err := strconv.ParseFloat(ratedPowerStr, 64); err == nil {
								installedCapacity += ratedPower
							}
						}
					}
				}
			} else {
				log.Infof("台账不存在: %s", equipment.Name)
			}
		}
	}
	// 6. 计算调节能力
	storageAdjustRange := utils.GetStorageAdjustRange(realOutput, installedCapacity)

	// 7. 设置状态
	if status > 0 {
		energyStorageUserVO.Status = 1
	} else {
		energyStorageUserVO.Status = 0
	}

	// 8. 设置基础数据
	energyStorageUserVO.InstalledCapacity = installedCapacity
	energyStorageUserVO.RealOutput = realOutput
	energyStorageUserVO.TodayCharge = todayCharge
	energyStorageUserVO.TodayDischarge = todayDischarge

	// 将当日数据加到周、月
	energyStorageUserVO.WeekCharge = weekCharge + todayCharge
	energyStorageUserVO.WeekDischarge = weekDischarge + todayDischarge
	energyStorageUserVO.MonthCharge = monthCharge + todayCharge
	energyStorageUserVO.MonthDischarge = monthDischarge + todayDischarge

	energyStorageUserVO.UpAdjustment = storageAdjustRange.UpValue
	energyStorageUserVO.DownAdjustment = storageAdjustRange.DownValue

	// 9. 设置充放电次数
	energyStorageUserVO.ChargeTimes = chargeTimes + todayChargeTimes
	energyStorageUserVO.DischargeTimes = dischargeTimes + todayDischargeTimes
	energyStorageUserVO.TodayChargeTimes = todayChargeTimes
	energyStorageUserVO.TodayDischargeTimes = todayDischargeTimes
	energyStorageUserVO.MonthChargeTimes = monthChargeTimes + todayChargeTimes
	energyStorageUserVO.WeekChargeTimes = weekChargeTimes + todayChargeTimes
	energyStorageUserVO.MonthDischargeTimes = monthDischargeTimes + todayDischargeTimes
	energyStorageUserVO.WeekDischargeTimes = weekDischargeTimes + todayDischargeTimes

	// 10. 设置累计充放电量
	energyStorageUserVO.ChargePowerTotal = chargePowerTotal
	energyStorageUserVO.DischargePowerTotal = dischargePowerTotal

	// 数据修正：月累计不能小于月充电量
	if monthCharge > chargePowerTotal {
		energyStorageUserVO.ChargePowerTotal = monthCharge
	}
	if monthDischarge > dischargePowerTotal {
		energyStorageUserVO.DischargePowerTotal = monthDischarge
	}

	// 数据修正：周不能大于月
	if energyStorageUserVO.WeekCharge > energyStorageUserVO.MonthCharge {
		energyStorageUserVO.WeekCharge = energyStorageUserVO.MonthCharge
	}
	if energyStorageUserVO.WeekDischarge > energyStorageUserVO.MonthDischarge {
		energyStorageUserVO.WeekDischarge = energyStorageUserVO.MonthDischarge
	}

	// 11. 设置SOC平均值：各台储能 SOC 的算术平均，SOC 不可用的设备不计入分母
	if socValidCount > 0 {
		energyStorageUserVO.Soc = socSum / float64(socValidCount)
	}
	return energyStorageUserVO, nil
}

// StoragePowerLine 储能充放电功率曲线查询-配网
func (s *statisticsService) StoragePowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error) {

	// 2. 时间转换为时间戳
	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)

	if beginTimeMs > endTimeMs {
		return nil, fmt.Errorf("开始时间不能大于结束时间")
	}
	// 3. 查询所属子区域的储能设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid").
		Where("subregion_mrid = ?", mrid).
		Where("equipment_type = ?", equipment_type_enum.STORAGE.GetEquipmentTypeLabel())

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return []*dataquery_api.HistoryRecordData{}, nil
	}
	// 4. 构建MRID列表（储能功率）
	mridList := make([]string, 0, len(equipmentList))
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+":TotW_SE")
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
func (s *statisticsService) GetStorageAdjustment(ctx context.Context, subregionMrid string) ([]*dataquery_api.StorageAdjustmentVO, error) {
	// 1. 获取储能设备类型
	storageType := constant_cache.GetAliasNameConstant().StorageType
	if storageType == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到储能设备类型信息，请检查基础配置！", nil)
	}

	// 2. 查询区域下所有台区
	var radioAreaList []*tbaseradioarea.TBaseRadioArea
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid", "name").
		Where("subregion_mrid = ?", subregionMrid).
		Find(&radioAreaList).Error; err != nil {
		return nil, err
	}

	if len(radioAreaList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到区域下台区信息，请检查基础配置！", nil)
	}
	// 台区Map: mrid -> name
	radioAreaMap := make(map[string]string)
	for _, area := range radioAreaList {
		radioAreaMap[area.Mrid] = area.Name
	}
	// 3. 查询所有储能设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "ledger_case", "name", "radio_area_mrid").
		Where("subregion_mrid = ?", subregionMrid).
		Where("equipment_type = ?", storageType).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到区域下储能设备信息，请检查基础配置！", nil)
	}

	// 4. 按台区分组设备
	radioAreaEquipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			radioAreaEquipmentMap[*equipment.RadioAreaMrid] = append(radioAreaEquipmentMap[*equipment.RadioAreaMrid], equipment)
		}
	}
	// 5. 计算每个台区的储能调节能力
	storageAdjustmentVOS := make([]*dataquery_api.StorageAdjustmentVO, 0, len(radioAreaEquipmentMap))

	for radioAreaMrid, equipments := range radioAreaEquipmentMap {
		storageAdjustmentVO := &dataquery_api.StorageAdjustmentVO{}
		storageAdjustmentVO.RadioAreaMrid = radioAreaMrid

		if areaName, exists := radioAreaMap[radioAreaMrid]; exists {
			storageAdjustmentVO.RadioAreaName = areaName
		}

		// 计算储能上下调节能力
		s.storageAdjustClc(storageAdjustmentVO, equipments)

		storageAdjustmentVOS = append(storageAdjustmentVOS, storageAdjustmentVO)
	}
	return storageAdjustmentVOS, nil
}

// countSocGreaterThanZero 统计SOC大于0的BMS数量
func (s *statisticsService) countSocGreaterThanZero(ycMap map[string]map[string]string, equipmentPrefix string) int {
	count := 0
	for i := 1; i <= 5; i++ {
		key := equipmentPrefix + ":SOC_BMS" + strconv.Itoa(i)
		socValue := s.getDtDoubleValue(ycMap, key, nil)
		if socValue != nil && *socValue > 0 {
			count++
		}
	}

	return count
}
func (s *statisticsService) calculateSocSum(ycMap map[string]map[string]string, equipmentPrefix string) float64 {
	sum := 0.0

	for i := 1; i <= 5; i++ {
		key := equipmentPrefix + ":SOC_BMS" + strconv.Itoa(i)
		socValue := s.getDtDoubleValue(ycMap, key, nil)
		if socValue != nil {
			sum += *socValue
		}
	}

	return sum
}

// 储能 SOC 口径常量：与自平衡服务保持一致（SOCValidMin/SOCValidMax、SOC_BMS1~5 模块点）
const (
	storageSocValidMin  = 0.0
	storageSocValidMax  = 100.0
	storageBmsModuleNum = 5
)

// calcStorageSOC 按自平衡 / 并网SOC维护的口径计算单台储能的 SOC（纯内存解析，不访问 Redis）：
//
//	① 通讯失败（{mrid}:Comm_Failure quality==1 且 value==1）→ 不可用
//	② 主 SOC（{mrid}:SOC）quality==1 且取值在 0~100          → 直接采用
//	③ 否则回退模块平均：仅统计本次上送、quality==1、取值在 0~100 的 SOC_BMS1~5；
//	   未上送、质量码无效、取值越界的模块既不进分子也不进分母
//	④ 无任何有效值 → 不可用
//
// 与自平衡 probeStorageData 保持同一结论：模块故障遥信为 1 的模块，只要其 SOC 数值有效仍计入平均
// （该模块电量仍属于整台储能，剔除会让 SOC 虚高/虚低），因此这里无需额外读取模块故障遥信。
// 返回值 ok=false 表示该设备 SOC 不可信，调用方应将其排除在平均值之外。
func (s *statisticsService) calcStorageSOC(ycMap, yxMap map[string]map[string]string, mrid string) (float64, bool) {
	if commFailed, ok := utils.ParseYxIntValue(yxMap, DT_YX_KEY+mrid+":Comm_Failure"); ok && commFailed == 1 {
		log.Warnf("储能SOC统计:储能设备%s通讯失败,不参与SOC平均", mrid)
		return 0, false
	}

	// 主 SOC 优先
	if mainSOC, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+mrid+":SOC"); ok {
		if mainSOC >= storageSocValidMin && mainSOC <= storageSocValidMax {
			return mainSOC, true
		}
		log.Warnf("储能SOC统计:储能设备%s主SOC值异常,soc=%.2f,有效范围%.0f-%.0f,改用模块SOC平均",
			mrid, mainSOC, storageSocValidMin, storageSocValidMax)
	}

	// 回退模块平均：分母只数本次确实上送有效 SOC 的模块
	var sum float64
	validCount := 0
	for i := 1; i <= storageBmsModuleNum; i++ {
		moduleSOC, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+mrid+":SOC_BMS"+strconv.Itoa(i))
		if !ok {
			continue
		}
		if moduleSOC < storageSocValidMin || moduleSOC > storageSocValidMax {
			log.Warnf("储能SOC统计:储能设备%s的SOC_BMS%d值异常,soc=%.2f,有效范围%.0f-%.0f,不计入平均",
				mrid, i, moduleSOC, storageSocValidMin, storageSocValidMax)
			continue
		}
		sum += moduleSOC
		validCount++
	}
	if validCount == 0 {
		log.Warnf("储能SOC统计:储能设备%s主SOC与模块SOC均不可用,不参与SOC平均", mrid)
		return 0, false
	}
	return sum / float64(validCount), true
}

func (s *statisticsService) getDtIntegerValue(dtMap map[string]map[string]string, key string, result *int) *int {
	if data, exists := dtMap[key]; exists && data != nil {
		if valueStr, ok := data["value"]; ok && valueStr != "" {
			// 校验质量码
			if quality, ok := data["quality"]; ok && quality == "1" {
				if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
					valueInt := int(value)
					if result == nil {
						return &valueInt
					}
					*result += valueInt
					return result
				}
			}
		}
	}
	return result
}
func (s *statisticsService) sumValue(value float64, result *float64) *float64 {
	if result == nil {
		return &value
	}

	*result += value
	return result
}

// storageAdjustClc 计算储能上下调节能力
// 参数 vo: 储能调节能力VO
// 参数 equipments: 台区下的储能设备列表
func (s *statisticsService) storageAdjustClc(vo *dataquery_api.StorageAdjustmentVO, equipments []*tbaseequipment.TBaseEquipment) {
	if vo == nil || len(equipments) == 0 {
		return
	}

	installedCapacity := 0.0
	realOutput := 0.0

	for _, equipment := range equipments {
		// 构建Redis键
		key := DT_YC_KEY + equipment.Mrid + ":TotW_SE"

		// 查询Redis实时数据
		equipmentMap := utils.HScanAllToMap(context.Background(), s.redisCli.Client, key)

		// 解析台账获取额定容量
		ratedPower := ""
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
			} else {
				log.Infof("台账不存在: %s", equipment.Name)
			}
		}

		// 如果额定容量有效，则累加
		if ratedPower != "" {
			capacityValue, err := strconv.ParseFloat(ratedPower, 64)
			if err != nil {
				log.Warnf("解析额定容量失败: %s, 值: %s", equipment.Mrid, ratedPower)
				continue
			}

			// 累加装机容量
			installedCapacity += capacityValue
			vo.RadioAreaCapacity = (vo.RadioAreaCapacity) + capacityValue

			// 如果Redis数据有效（质量码为"1"），累加实时功率
			if equipmentMap != nil {
				if quality, ok := equipmentMap["quality"]; ok && quality == "1" {
					if activePowerStr, ok := equipmentMap["value"]; ok && activePowerStr != "" {
						if activePower, err := strconv.ParseFloat(activePowerStr, 64); err == nil {
							realOutput += activePower
						}
					}
				}
			}
		}
	}

	// 计算调节能力范围
	rangeDO := utils.GetStorageAdjustRange(realOutput, installedCapacity)

	// 设置结果
	vo.UpAdjustCapacity = rangeDO.UpValue
	vo.DownAdjustCapacity = rangeDO.DownValue
	vo.RadioAreaPower = realOutput
	vo.RadioAreaCapacity = installedCapacity
}
