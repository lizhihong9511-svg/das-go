package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"math"
	"math/rand"
	"strconv"
	"time"
)

type feederMonitoringService struct {
	dasConfigSrv   srv_interface.Service
	historyService srv_interface.HistoryService
	redisCli       *redis.Redis
}

func (s *feederMonitoringService) RadioAreaList(ctx *gin.Context, feederMrid string) ([]*dataquery_api.RadioAreaVO, error) {
	radioAreaVOS := make([]*dataquery_api.RadioAreaVO, 0)

	// 1. 查询馈线下的台区列表（排除特定类型）
	var baseRadioAreaList []*tbaseradioarea.TBaseRadioArea
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Where("feeder_mrid = ?", feederMrid)

	// 排除特定类型或类型为null
	if len(constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds) > 0 {
		query = query.Where("type NOT IN ? OR type IS NULL", constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds)
	}

	if err := query.Find(&baseRadioAreaList).Error; err != nil {
		return nil, err
	}

	if len(baseRadioAreaList) == 0 {
		log.Debug("没找到台区数据")
		return radioAreaVOS, nil
	}

	// 2. 提取台区MRID列表
	radioMrids := make([]string, 0, len(baseRadioAreaList))
	for _, area := range baseRadioAreaList {
		radioMrids = append(radioMrids, area.Mrid)
	}

	//// 3. 获取月份第一天和最后一天
	monthOneDay := utils.GetFirstDayOfMonth()
	monthLastDay := utils.GetLastDayOfMonth()
	// 4. 通过RPC调用告警服务，查询台区月停电数据
	radioAreaErrorList, _ := s.dasConfigSrv.StatisticAlarmService().GetZoneAreaErrorsByTime(ctx, radioMrids, monthOneDay, monthLastDay, power_off_alm)
	var radioAreaErrorMap = make(map[string][]*t_radio_area_error.TRadioAreaError)
	for _, errorT := range radioAreaErrorList {
		radioAreaErrorMap[errorT.RadioAreaMrid] = append(radioAreaErrorMap[errorT.RadioAreaMrid], errorT)
	}
	// 5. 查询台区下的变压器设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IN ? AND equipment_type = ?", radioMrids, transformer_type).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return radioAreaVOS, nil
	}
	// 6. 按台区分组设备
	radioAreaEquipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			radioAreaEquipmentMap[*equipment.RadioAreaMrid] = append(radioAreaEquipmentMap[*equipment.RadioAreaMrid], equipment)
		}
	}

	// 7. 构建Redis查询键
	equipmentKeys := make(map[string]bool)
	for _, equipment := range equipmentList {
		equipmentKeys[s.getTDKey(DT_YC_KEY, equipment.Mrid, totw)] = true
		equipmentKeys[s.getTDKey(DT_YC_KEY, equipment.Mrid, load_rate)] = true
		equipmentKeys[s.getTDKey(DT_YC_KEY, equipment.Mrid, imb_ng_a)] = true
		equipmentKeys[s.getTDKey(DT_YC_KEY, equipment.Mrid, linv_phs_ab)] = true
	}

	keys := make([]string, 0, len(equipmentKeys))
	for key := range equipmentKeys {
		keys = append(keys, key)
	}
	// 8. 批量查询Redis
	equipmentValueMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, keys)
	// 9. 遍历台区，组装数据
	for _, baseRadioArea := range baseRadioAreaList {
		radioAreaVO := &dataquery_api.RadioAreaVO{
			RadioAreaMrid: baseRadioArea.Mrid,
			RadioAreaName: baseRadioArea.Name,
		}

		var sumLoad, loadRate, imbNgA, lowVoltage float64
		monthPowerOffNumber := 0

		if equipments, exists := radioAreaEquipmentMap[baseRadioArea.Mrid]; exists && len(equipments) > 0 {
			for _, equipment := range equipments {
				// 总负荷
				totwKey := s.getTDKey(DT_YC_KEY, equipment.Mrid, totw)
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, totwKey); ok {
					sumLoad += value
				}

				// 负载率
				loadRateKey := s.getTDKey(DT_YC_KEY, equipment.Mrid, load_rate)
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, loadRateKey); ok {
					loadRate += value
				}

				// 电流不平衡率
				imbNgaKey := s.getTDKey(DT_YC_KEY, equipment.Mrid, imb_ng_a)
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, imbNgaKey); ok {
					imbNgA += value
				}

				// 电压
				linvPhsabKey := s.getTDKey(DT_YC_KEY, equipment.Mrid, linv_phs_ab)
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, linvPhsabKey); ok {
					lowVoltage += value
				}
			}

			//// TODO 查询月停电数
			if radioAreaErrors, exists := radioAreaErrorMap[baseRadioArea.Mrid]; exists {
				monthPowerOffNumber = len(radioAreaErrors)
			}

			// 计算平均值并赋值
			equipmentCount := float64(len(equipments))
			if equipmentCount > 0 {
				avgLowVoltage := lowVoltage / equipmentCount
				radioAreaVO.LowVoltage = &avgLowVoltage

				avgLoadRate := loadRate / equipmentCount
				radioAreaVO.LoadRate = &avgLoadRate

				avgImbNgA := imbNgA / equipmentCount
				radioAreaVO.ImbNgA = &avgImbNgA
			}

			radioAreaVO.SumLoad = &sumLoad
			radioAreaVO.MonthPowerOffNumber = &monthPowerOffNumber
		}

		radioAreaVOS = append(radioAreaVOS, radioAreaVO)
	}

	return radioAreaVOS, nil
}

func (s *feederMonitoringService) LineOperatingByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.LineOperatingVO, error) {
	lineOperatingVO := &dataquery_api.LineOperatingVO{}
	sumLoad := 0.0
	lineLoadingRate := 0.0
	linePowervoltage := 10.1 + (0.2 * rand.Float64()) // 初始化电压10.1-10.3的随机数
	voltageComplianceRate := 0.0
	MaxIn := 0.0
	ratedCurrent := 1.0                          // 默认额定电流防止分母为0
	tempTime := time.Now().UnixNano() / 1e6      // 当前时间毫秒
	upperTime := int64(24 * 60 * 60 * 1000 * 30) // 往前推30天
	lowerTime := tempTime - upperTime
	powerLineStatus := "正常" // 初始化各个参数

	// 查询馈线信息
	var baseFeeder tbasefeeder.TBaseFeeder
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbasefeeder.TBaseFeeder{}).
		Where("mrid = ?", feederMrid).
		First(&baseFeeder).Error; err != nil {
		return lineOperatingVO, nil
	}

	lineOperatingVO.FeederMrid = feederMrid
	lineOperatingVO.FeederName = baseFeeder.Name // 更新馈线名称

	// 查询馈线下的出线开关
	switchDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, feederMrid)
	log.Errorf("QueryOutputSwitchByFeederId error: %v", err)
	if err != nil || switchDTO == nil {
		lineOperatingVO.LoadPac = sumLoad
		lineOperatingVO.LineLoadingRate = lineLoadingRate
		lineOperatingVO.LinePowervoltage = linePowervoltage
		lineOperatingVO.PowerLineStatus = powerLineStatus
		lineOperatingVO.VoltageComplianceRate = voltageComplianceRate
		return lineOperatingVO, nil
	}
	pair, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		return lineOperatingVO, nil
	}
	// 查询开关关联的母线段信息
	busbarsectionId, exists := pair.Relationship[switchDTO.ID]
	if exists && busbarsectionId != "" {
		// 查询母线段电压信息
		mxUabKey := s.getTDKey(DT_YC_KEY, busbarsectionId, mx_uab)
		mxUbcKey := s.getTDKey(DT_YC_KEY, busbarsectionId, mx_ubc)
		mxUcaKey := s.getTDKey(DT_YC_KEY, busbarsectionId, mx_uca)

		// 批量获取电压值
		voltageKeys := []string{mxUabKey, mxUbcKey, mxUcaKey}
		voltageMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, voltageKeys)

		hasKey := false
		hasValue := false
		var tDtYcAB, tDtYcBC, tDtYcCA map[string]string

		if data, exists := voltageMap[mxUabKey]; exists && data != nil {
			tDtYcAB = data
			hasKey = true
		}
		if data, exists := voltageMap[mxUbcKey]; exists && data != nil {
			tDtYcBC = data
			hasKey = true
		}
		if data, exists := voltageMap[mxUcaKey]; exists && data != nil {
			tDtYcCA = data
			hasKey = true
		}

		if hasKey {
			abQuality, abOk := tDtYcAB["quality"]
			bcQuality, bcOk := tDtYcBC["quality"]
			caQuality, caOk := tDtYcCA["quality"]

			if abOk && bcOk && caOk &&
				abQuality == "1" && bcQuality == "1" && caQuality == "1" {
				hasValue = true
			}
		}

		if hasKey && hasValue {
			// 获取电压值
			abValue, _ := utils.ParseYcFloatValue(voltageMap, mxUabKey)
			bcValue, _ := utils.ParseYcFloatValue(voltageMap, mxUbcKey)
			caValue, _ := utils.ParseYcFloatValue(voltageMap, mxUcaKey)

			// 获取最大电压值
			maxV := abValue
			if bcValue > maxV {
				maxV = bcValue
			}
			if caValue > maxV {
				maxV = caValue
			}

			if maxV < 0.03 {
				powerLineStatus = "主线停电"
			}
			linePowervoltage = maxV
		}
	}

	// 查询出馈线下的出线设备
	var equipmentCXFTU tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid = ?", switchDTO.ID).
		First(&equipmentCXFTU).Error; err != nil {
		lineOperatingVO.LoadPac = sumLoad
		lineOperatingVO.LineLoadingRate = lineLoadingRate
		lineOperatingVO.LinePowervoltage = linePowervoltage
		lineOperatingVO.PowerLineStatus = powerLineStatus
		lineOperatingVO.VoltageComplianceRate = voltageComplianceRate
		return lineOperatingVO, nil
	}

	voltageComplianceRate, _ = s.queryComplianceRate(ctx, equipmentCXFTU.Mrid, lowerTime, tempTime)

	// 获取出线负荷率
	tdLoadStatus := s.getTDtLoadFromRedis(equipmentCXFTU.Mrid, load_rate)
	if tdLoadStatus != nil { // 如果redis中是负荷类型是1，则进行判断
		// 由于Go中没有直接对应的 getLastUpdateTime 和 getLoadType 方法，
		// 需要假设这些信息存储在Redis中的特定字段中
		lastUpdateTimeStr, updateTimeExists := tdLoadStatus["lastUpdateTime"]
		loadTypeStr, loadTypeExists := tdLoadStatus["loadType"]

		if updateTimeExists && loadTypeExists {
			if lastUpdateTime, err := strconv.ParseInt(lastUpdateTimeStr, 10, 64); err == nil {
				if loadType, err := strconv.ParseInt(loadTypeStr, 10, 64); err == nil {
					timeDiff := int64(math.Abs(float64(tempTime - lastUpdateTime))) // 获取时间差
					if timeDiff >= 7200*1000 {                                      // 7200秒 = 2小时
						switch loadType {
						case 0:
							powerLineStatus = "空载" // 持续时间超过2小时轻载
						case 1:
							powerLineStatus = "轻载" // 持续时间超过2小时轻载
						case 2:
							powerLineStatus = "重载" // 持续时间超过2小时重载
						case 4:
							powerLineStatus = "过载" // 持续时间超过2小时过载
						}
					}
				}
			}
		}
	}
	// 查询总有功功率
	ftuPowerKey := s.getTDKey(DT_YC_KEY, equipmentCXFTU.Mrid, ftu_power)
	// 查询A相电流计算负载率
	ftuIaKey := s.getTDKey(DT_YC_KEY, equipmentCXFTU.Mrid, ftu_ia)
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, []string{ftuPowerKey, ftuIaKey})
	if err != nil {
		log.Errorf("Failed to get total active power data from Redis: %v", err)
	} else {
		if value, ok := utils.ParseYcFloatValue(ycMap, ftuPowerKey); ok {
			sumLoad = value
		}
	}

	// 查询A相电流计算负载率
	if value, ok := utils.ParseYcFloatValue(ycMap, ftuIaKey); ok {
		MaxIn = value
		if equipmentCXFTU.LedgerCase != nil && *equipmentCXFTU.LedgerCase != "" {
			// 解析XML模板文件获取额定电流
			xmlModelUtil := common.NewXmlModelUtil()
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			err := xmlModelUtil.ParseXMLToModel(*equipmentCXFTU.LedgerCase, baseEquipmentSmalltypeDto)
			if err == nil && baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCurrent" {
						if ratedCurrentStr := modelXML.Mrid; ratedCurrentStr != "" {
							if parsedRatedCurrent, err := strconv.ParseFloat(ratedCurrentStr, 64); err == nil {
								ratedCurrent = parsedRatedCurrent
							}
						}
						break
					}
				}
			}
			lineLoadingRate = MaxIn / ratedCurrent * 100.0 // 计算负载率
		}
	}

	lineOperatingVO.LoadPac = sumLoad
	lineOperatingVO.LineLoadingRate = lineLoadingRate
	lineOperatingVO.LinePowervoltage = linePowervoltage
	lineOperatingVO.PowerLineStatus = powerLineStatus
	lineOperatingVO.VoltageComplianceRate = voltageComplianceRate // 给返回对象赋值

	return lineOperatingVO, nil
}

func (s *feederMonitoringService) AreaOperationByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.RadioAreaTotalVO, error) {
	radioAreaTotalVO := &dataquery_api.RadioAreaTotalVO{
		RadioAreaTotal:           0,
		RadioAreaOffNumber:       0,
		RadioAreaLowNumber:       0,
		RadioAreaOverloadNumber:  0,
		RadioAreaImbalanceNumber: 0,
	}

	// 查询馈线下的台区列表（排除特定类型）
	var baseRadioAreaList []*tbaseradioarea.TBaseRadioArea
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Where("feeder_mrid = ?", feederMrid)

	// 排除特定类型或类型为null
	if len(constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds) > 0 {
		query = query.Where("type NOT IN ? OR type IS NULL", constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds)
	}

	if err := query.Find(&baseRadioAreaList).Error; err != nil {
		return nil, err
	}
	radioAreaTotalVO.RadioAreaTotal = len(baseRadioAreaList)
	if len(baseRadioAreaList) > 0 {
		s.updateRadioAreaTotalVOByRedis(ctx, radioAreaTotalVO, baseRadioAreaList)
	}

	return radioAreaTotalVO, nil
}

// ... existing code ...
func (s *feederMonitoringService) updateRadioAreaTotalVOByRedis(ctx context.Context, radioAreaTotalVO *dataquery_api.RadioAreaTotalVO, baseRadioAreaList []*tbaseradioarea.TBaseRadioArea) {
	radioAreaOffNumber := 0
	radioAreaLowNumber := 0
	radioAreaOverloadNumber := 0
	radioAreaImbalanceNumber := 0 // 初始化

	for _, baseRadioArea := range baseRadioAreaList {
		equipmentOffNumber := 0
		equipmentLowNumber := 0
		equipmentOverloadNumber := 0
		equipmentImbalanceNumber := 0 // 初始化台区下可能有多个公变

		// 查询台区下的所有公变
		var equipmentList []*tbaseequipment.TBaseEquipment
		if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipment.TBaseEquipment{}).
			Where("radio_area_mrid = ? AND equipment_type = ?", baseRadioArea.Mrid, transformer_type).
			Find(&equipmentList).Error; err != nil {
			log.Errorf("查询台区%s下的公变设备失败: %v", baseRadioArea.Mrid, err)
			continue
		}

		if len(equipmentList) > 0 {
			for _, equipment := range equipmentList {
				// 通过Redis获取台区设备是否停电
				tDtYxPowerOff := s.getTDtYxFromRedis(equipment.Mrid, power_off_alm)
				// 通过Redis获取台区设备电压低
				tDtYxLowVoltage := s.getTDtYxFromRedis(equipment.Mrid, ptuv_alm)
				// 通过Redis获取台区设备重载
				tDtYxOverload := s.getTDtYxFromRedis(equipment.Mrid, ptoc_hvld_alm)
				// 通过Redis获取台区设备电流不平衡
				tDtYxImbalance := s.getTDtYxFromRedis(equipment.Mrid, imb_ng_a_alm)

				// 停电遥信有效
				if tDtYxPowerOff != nil {
					if valueStr, exists := tDtYxPowerOff["value"]; exists {
						if value, err := strconv.Atoi(valueStr); err == nil && value == 1 {
							if qualityStr, exists := tDtYxPowerOff["quality"]; exists && qualityStr == "1" {
								equipmentOffNumber++
							}
						}
					}
				}

				// 欠电压遥信有效
				if tDtYxLowVoltage != nil {
					if valueStr, exists := tDtYxLowVoltage["value"]; exists {
						if value, err := strconv.Atoi(valueStr); err == nil && value == 1 {
							if qualityStr, exists := tDtYxLowVoltage["quality"]; exists && qualityStr == "1" {
								equipmentLowNumber++
							}
						}
					}
				}

				// 重载遥信有效
				if tDtYxOverload != nil {
					if valueStr, exists := tDtYxOverload["value"]; exists {
						if value, err := strconv.Atoi(valueStr); err == nil && value == 1 {
							if qualityStr, exists := tDtYxOverload["quality"]; exists && qualityStr == "1" {
								equipmentOverloadNumber++
							}
						}
					}
				}

				// 电流不平衡遥信有效
				if tDtYxImbalance != nil {
					if valueStr, exists := tDtYxImbalance["value"]; exists {
						if value, err := strconv.Atoi(valueStr); err == nil && value == 1 {
							if qualityStr, exists := tDtYxImbalance["quality"]; exists && qualityStr == "1" {
								equipmentImbalanceNumber++
							}
						}
					}
				}
			}

			// 如果有一个公变设备状态出线则公变状态数加1
			if equipmentOffNumber > 0 {
				radioAreaOffNumber++
			}
			if equipmentLowNumber > 0 {
				radioAreaLowNumber++
			}
			if equipmentOverloadNumber > 0 {
				radioAreaOverloadNumber++
			}
			if equipmentImbalanceNumber > 0 {
				radioAreaImbalanceNumber++
			}
		} else {
			log.Infof("%s台区下没有公变设备", baseRadioArea.Mrid)
		}
	}

	// 赋值返回对象
	radioAreaTotalVO.RadioAreaOffNumber = radioAreaOffNumber
	radioAreaTotalVO.RadioAreaLowNumber = radioAreaLowNumber
	radioAreaTotalVO.RadioAreaOverloadNumber = radioAreaOverloadNumber
	radioAreaTotalVO.RadioAreaImbalanceNumber = radioAreaImbalanceNumber
}
func (s *feederMonitoringService) getTDtYxFromRedis(mrid, keySuffix string) map[string]string {
	key := s.getTDKey(DT_YX_KEY, mrid, keySuffix) // 使用 "t_dt_yx:" 作为前缀
	result, err := s.redisCli.Client.HGetAll(context.Background(), key).Result()
	if err != nil {
		log.Errorf("Redis query failed for key: %s, error: %v", key, err)
		return nil
	}
	return result
}

func (s *feederMonitoringService) ElectricityUserByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.ElectricityUserVO, error) {
	electricityUserVO := &dataquery_api.ElectricityUserVO{
		ElectricityUserTotal:    0,
		TopLevelUserNumber:      0,
		FirstLeveUserNumber:     0,
		SecondLeveUserNumber:    0,
		TopLevelUserOffNumber:   0,
		FirstLeveUserOffNumber:  0,
		SecondLeveUserOffNumber: 0,
	}
	// 查询符合条件的用电用户(grade: 4特级, 5一级重要, 6二级重要)
	var baseElectricityUsers []*tbaseelectricityuser.TBaseElectricityUser
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Where("feeder_mrid = ? AND grade IN ?", feederMrid, []int64{4, 5, 6}).
		Find(&baseElectricityUsers).Error; err != nil {
		return nil, err
	}
	electricityUserVO.ElectricityUserTotal = len(baseElectricityUsers)
	for _, user := range baseElectricityUsers {
		switch user.Grade {
		case 4:
			electricityUserVO.TopLevelUserNumber++
		case 5:
			electricityUserVO.FirstLeveUserNumber++
		case 6:
			electricityUserVO.SecondLeveUserNumber++
		}
	}
	// 查询馈线下的专变(electricity_user_mrid不为空且设备类型为变压器)
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("feeder_mrid = ? AND electricity_user_mrid <> ? AND equipment_type = ?", feederMrid, "", transformer_type).
		Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	if len(equipmentList) > 0 {
		electricityUserMridSet := make(map[string]bool)
		yxKeys := make([]string, 0, len(equipmentList))

		for _, equipment := range equipmentList {
			yxKey := s.getTDKey(DT_YX_KEY, equipment.Mrid, power_off_alm)
			if yxKey != "" {
				yxKeys = append(yxKeys, yxKey)
			}
		}

		yxMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, yxKeys)

		for _, equipment := range equipmentList {
			yxKey := s.getTDKey(DT_YX_KEY, equipment.Mrid, power_off_alm)
			if yxKey == "" {
				continue
			}
			if yxData, exists := yxMap[yxKey]; exists && yxData != nil {
				if quality, ok := yxData["quality"]; ok && quality == "1" {
					if valueStr, ok := yxData["value"]; ok && valueStr != "" {
						if value, err := strconv.Atoi(valueStr); err == nil && value == 1 {
							if equipment.ElectricityUserMrid != nil && *equipment.ElectricityUserMrid != "" {
								electricityUserMridSet[*equipment.ElectricityUserMrid] = true
							}
						}
					}
				}
			}
		}

		if len(electricityUserMridSet) > 0 {
			offUserMrids := make([]string, 0, len(electricityUserMridSet))
			for mrid := range electricityUserMridSet {
				offUserMrids = append(offUserMrids, mrid)
			}

			var offUserList []*tbaseelectricityuser.TBaseElectricityUser
			if err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
				Model(&tbaseelectricityuser.TBaseElectricityUser{}).
				Where("mrid IN ?", offUserMrids).
				Find(&offUserList).Error; err != nil {
				return nil, err
			}

			for _, user := range offUserList {
				switch user.Grade {
				case 4:
					electricityUserVO.TopLevelUserOffNumber++
				case 5:
					electricityUserVO.FirstLeveUserOffNumber++
				case 6:
					electricityUserVO.SecondLeveUserOffNumber++
				}
			}
		}
	}

	return electricityUserVO, nil
}

// NewFeederMonitoringService 创建服务实例
func NewFeederMonitoringService(dasConfigSrv srv_interface.Service) srv_interface.FeederMonitoringService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &feederMonitoringService{
		dasConfigSrv:   dasConfigSrv,
		historyService: dasConfigSrv.DataQueryService().HistoryService(),
		redisCli:       redisCli,
	}
}

// getTDKey 构建Redis键
// 参数 prefix: 前缀
// 参数 mrid: 设备MRID
// 参数 suffix: 后缀
// 返回: 完整的Redis键

func (s *feederMonitoringService) getTDKey(keyType, mrid, keySuffix string) string {
	if mrid == "" {
		return ""
	}
	return keyType + mrid + ":" + keySuffix
}
func (s *feederMonitoringService) queryComplianceRate(ctx context.Context, mrid string, lowerTime, tempTime int64) (float64, error) {
	var voltageComplianceRate float64

	// 查询电压合格率
	query := `
		SELECT
			COALESCE(
				(SUM(CASE WHEN qualified_flag = 0 THEN 1 ELSE 0 END) * 100.0 /
				 NULLIF((SUM(CASE WHEN qualified_flag = 0 THEN 1 ELSE 0 END) + SUM(CASE WHEN qualified_flag IN (1, -1) THEN 1 ELSE 0 END)), 0)),
				0
			) AS voltage_compliance_rate
		FROM
			t_history_feeder_qualified
		WHERE
			equipment_mrid = ?
		  AND sample_time BETWEEN ? AND ?;
	`

	row := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Raw(query, mrid, lowerTime, tempTime).Row()
	err := row.Scan(&voltageComplianceRate)
	if err != nil {
		return 0, err
	}

	return voltageComplianceRate, nil
}
func (s *feederMonitoringService) getTDtLoadFromRedis(mrid, keySuffix string) map[string]string {
	key := s.getTDKey("t_dt_load:", mrid, keySuffix) // 使用 "t_dt_load:" 作为前缀
	result, err := s.redisCli.Client.HGetAll(context.Background(), key).Result()
	if err != nil {
		log.Errorf("Redis query failed for key: %s, error: %v", key, err)
		return nil
	}
	return result
}
