package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/thistoryfeederqualified"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
	"math"
	"strconv"
	"time"
)

type operationMonitorService struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func (s *operationMonitorService) PowerLineOperationByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.LineOperatingTotalVo, error) {
	// 初始化线路运行状态数据
	lineOperatingTotalVo := &dataquery_api.LineOperatingTotalVo{
		PowerLineTotal:      0,
		MainLineOffNumber:   0,
		BranchLineOffNumber: 0,
		LineOverloadNumber:  0,
		FrequentOffNum:      0,
	}

	var baseFeederList []*tbasefeeder.TBaseFeeder

	// 根据类型查询馈线列表
	if typeParam == "SubregionArea" {
		// 查询子区域下的馈线
		// 对应SQL: select * from t_base_feeder where station_mrid in (select mrid from t_base_station where subregion_mrid = #{mrid})
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_feeder").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_mrid = ?)", mrid).
			Find(&baseFeederList).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.Wrap(err, "查询子区域下的馈线失败")
		}
	} else if typeParam == "SubregionAreaChild" {
		// 查询供区下的馈线
		// 对应SQL: select * from t_base_feeder where station_mrid in (select mrid from t_base_station where subregion_child_mrid = #{mrid})
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_feeder").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_child_mrid = ?)", mrid).
			Find(&baseFeederList).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.Wrap(err, "查询供区下的馈线失败")
		}
	}

	// 更新线路运行状态数据
	s.updatePowerLineOperationTotalVOByRedis(ctx, baseFeederList, lineOperatingTotalVo)
	return lineOperatingTotalVo, nil
}

// updatePowerLineOperationTotalVOByRedis 通过redis更新线路运行状态数据
func (s *operationMonitorService) updatePowerLineOperationTotalVOByRedis(ctx context.Context, baseFeederList []*tbasefeeder.TBaseFeeder, lineOperatingTotalVo *dataquery_api.LineOperatingTotalVo) {
	powerLineTotal := len(baseFeederList)
	mainLineOffNumber := 0
	branchLineOffNumber := 0
	lineOverloadNumber := 0
	frequentOffNum := 0 // 初始化各个参数

	// 获取所有馈线mrid
	mrids := make([]string, 0, len(baseFeederList))
	for _, feeder := range baseFeederList {
		if feeder.Mrid != "" {
			mrids = append(mrids, feeder.Mrid)
		}
	}

	if len(mrids) == 0 { // 如果没有馈线，直接返回
		return
	}
	pair, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		log.Errorf("查询开关和母线关系失败:%+v", err)
		return
	}
	// 组装需要查询的redis-key
	switchKeys := make([]string, 0)
	feederSwitchMap := make(map[string]string)

	for _, mrid := range mrids {
		switchDTO, _ := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, mrid)
		if switchDTO == nil {
			continue
		}
		switchKeys = append(switchKeys, DT_LOAD+switchDTO.ID+":LoadRate")
		feederSwitchMap[mrid] = switchDTO.ID
		busbarSectionId := pair.Relationship[switchDTO.ID] // 需要实现这个缓存获取逻辑
		if busbarSectionId != "" {
			switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Uab")
			switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Ubc")
			switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Uca")
		}
	}

	//批量查询Redis数据
	switchValueMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, switchKeys)
	if err != nil {
		log.Errorf("批量查询Redis数据失败:%+v", err)
		return
	}

	// 获取当前时间
	timeTemp := time.Now().UnixMilli()          // 获取当前时间戳(毫秒)
	twoMonthsAgo := timeTemp - 60*60*24*60*1000 // 获取60天前的时间戳

	// 遍历每个馈线进行状态判断
	for _, mrid := range mrids {
		switchId, ok := feederSwitchMap[mrid]
		if !ok {
			continue
		}
		busbarSectionId := pair.Relationship[switchId]
		if busbarSectionId != "" {
			maxu := 0.0
			mxuabKey := DT_YC_KEY + busbarSectionId + ":Uab"
			if value, ok := utils.ParseYcFloatValue(switchValueMap, mxuabKey); ok {
				maxu = math.Max(maxu, value)
			}

			mxubcKey := DT_YC_KEY + busbarSectionId + ":Ubc"
			if value, ok := utils.ParseYcFloatValue(switchValueMap, mxubcKey); ok {
				maxu = math.Max(maxu, value)
			}
			mxucaKey := DT_YC_KEY + busbarSectionId + ":Uca"
			if value, ok := utils.ParseYcFloatValue(switchValueMap, mxucaKey); ok {
				maxu = math.Max(maxu, value)
			}

			if maxu != 0 && maxu < 0.03 {
				mainLineOffNumber++
			}
			loadRateKey := DT_LOAD + switchId + ":LoadRate"
			if valueMap, ok := switchValueMap[loadRateKey]; ok {
				lastUpdateTimeStr, updateTimeExists := valueMap["lastUpdateTime"]
				loadType, loadTypeExists := valueMap["loadType"]

				if updateTimeExists && loadTypeExists {
					if lastUpdateTime, err := strconv.ParseInt(lastUpdateTimeStr, 10, 64); err == nil {
						timeDiff := int64(math.Abs(float64(timeTemp - lastUpdateTime)))
						if timeDiff >= 7200*1000 { // 7200秒 = 2小时
							if loadType == "2" {
								lineOverloadNumber++
							}
						}
					}
				}
			}
		}

		/*统计停电次数*/
		var powerOffCount int64
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&thistoryfeederqualified.THistoryFeederQualified{}).
			Where("equipment_mrid = ? AND qualified_flag = ? AND sample_time BETWEEN ? AND ?",
				switchId, -2, twoMonthsAgo, timeTemp).
			Count(&powerOffCount).Error

		if err != nil {
			// 记录错误但继续处理
		}

		if powerOffCount > 3 {
			frequentOffNum++
		}

	}

	// 更新线路运行状态数据
	lineOperatingTotalVo.PowerLineTotal = powerLineTotal
	lineOperatingTotalVo.MainLineOffNumber = mainLineOffNumber
	lineOperatingTotalVo.BranchLineOffNumber = branchLineOffNumber
	lineOperatingTotalVo.LineOverloadNumber = lineOverloadNumber
	lineOperatingTotalVo.FrequentOffNum = frequentOffNum
}

func (s *operationMonitorService) AreaOperationByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.RadioAreaTotalVO, error) {
	// 初始化返回对象
	radioAreaTotalVO := &dataquery_api.RadioAreaTotalVO{
		RadioAreaTotal:           0,
		RadioAreaOffNumber:       0,
		RadioAreaLowNumber:       0,
		RadioAreaOverloadNumber:  0,
		RadioAreaImbalanceNumber: 0,
	}
	// 通过子区域的子区域（供区）id查询出台区
	var baseRadioAreaList []*tbaseradioarea.TBaseRadioArea
	if typeParam == "Feeder" {
		// 根据馈线id查询出台区
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Where("feeder_mrid = ?", mrid).
			Not("type IN ?", constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds). // 排除特殊台区类型
			Or("type IS NULL").                                                           // 或者包含type为null的记录
			Find(&baseRadioAreaList).Error
		if err != nil {
			return nil, errors.Wrap(err, "查询馈线下台区失败")
		}
	} else if typeParam == "SubregionAreaChild" {
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Where("subregion_child_mrid = ? AND type NOT IN ?", mrid, constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds).
			Find(&baseRadioAreaList).Error

		if err != nil {
			return nil, errors.Wrap(err, "查询供区下台区失败")
		}

	} else if typeParam == "SubregionArea" {
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseradioarea.TBaseRadioArea{}).
			Where("subregion_mrid = ? AND type NOT IN ?", mrid, constant_cache.GetRadioTypeConstant().BaseEquipmentTypeIds).
			Find(&baseRadioAreaList).Error

		if err != nil {
			return nil, errors.Wrap(err, "查询子区域下台区失败")
		}

	}
	if len(baseRadioAreaList) > 0 {
		radioAreaTotalVO.RadioAreaTotal = len(baseRadioAreaList) // 台区总数
		s.updateRadioAreaTotalVOByRedis(ctx, radioAreaTotalVO, baseRadioAreaList)
	}
	return radioAreaTotalVO, nil
}

// updateRadioAreaTotalVOByRedis 通过实时采集更新台区运行数据
func (s *operationMonitorService) updateRadioAreaTotalVOByRedis(ctx context.Context, radioAreaTotalVO *dataquery_api.RadioAreaTotalVO, baseRadioAreaList []*tbaseradioarea.TBaseRadioArea) {
	radioAreaOffNumber := 0
	radioAreaLowNumber := 0
	radioAreaOverloadNumber := 0
	radioAreaImbalanceNumber := 0 // 初始化各个参数
	// 获取所有台区mrid
	mrids := make([]string, 0, len(baseRadioAreaList))
	for _, area := range baseRadioAreaList {
		if area.Mrid != "" {
			mrids = append(mrids, area.Mrid)
		}
	}
	// 查询设备信息
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IN ? AND equipment_type = ?", mrids, transformer_type).
		Find(&equipmentList).Error
	if err != nil {
		return
	}

	if len(equipmentList) > 0 {
		// 按台区mrid分组设备
		equipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range equipmentList {
			if equipment.RadioAreaMrid != nil {
				equipmentMap[*equipment.RadioAreaMrid] = append(equipmentMap[*equipment.RadioAreaMrid], equipment)
			}
		}

		// 组装需要查询的redis-key
		equipmentKeys := make([]string, 0)
		for _, equipment := range equipmentList {
			if equipment.Mrid != "" {
				equipmentKeys = append(equipmentKeys, DT_YX_KEY+equipment.Mrid+":"+power_off_alm)
				equipmentKeys = append(equipmentKeys, DT_YX_KEY+equipment.Mrid+":"+ptuv_alm)
				equipmentKeys = append(equipmentKeys, DT_YX_KEY+equipment.Mrid+":"+ptoc_hvld_alm)
				equipmentKeys = append(equipmentKeys, DT_YX_KEY+equipment.Mrid+":"+imb_ng_a_alm)
			}
		}

		// 批量查询Redis数据
		equipmentValue, _ := utils.HGetMultiByKey(ctx, s.redisCli.Client, equipmentKeys)

		for _, baseRadioArea := range baseRadioAreaList {
			equipmentOffNumber := 0
			equipmentLowNumber := 0
			equipmentOverloadNumber := 0
			equipmentImbalanceNumber := 0 // 初始化台区下可能有多个公变

			if baseRadioArea.Mrid == "" {
				continue
			}
			radioAreaEquipmentList, exists := equipmentMap[baseRadioArea.Mrid]
			if !exists {
				continue
			}
			for _, equipment := range radioAreaEquipmentList {
				if equipment.Mrid != "" {
					// 检查停电告警
					powerOffKey := DT_YX_KEY + equipment.Mrid + ":" + power_off_alm
					if ycValue, ok := utils.ParseYcFloatValue(equipmentValue, powerOffKey); ok {
						if ycValue == 1 {
							equipmentOffNumber++
						}

						// 检查低电压告警
						ptovAlmKey := DT_YX_KEY + equipment.Mrid + ":" + ptuv_alm
						if ycValue, ok := utils.ParseYcFloatValue(equipmentValue, ptovAlmKey); ok {
							if ycValue == 1 {
								equipmentLowNumber++
							}
						}

						// 检查过电压/低电压告警
						ptochVldAlmKey := DT_YX_KEY + equipment.Mrid + ":" + ptoc_hvld_alm
						if value, ok := utils.ParseYcFloatValue(equipmentValue, ptochVldAlmKey); ok {
							if value == 1 {
								equipmentOverloadNumber++
							}
						}

						// 检查三相不平衡告警
						imbNgaAlmKey := DT_YX_KEY + equipment.Mrid + ":" + imb_ng_a_alm
						if value, ok := utils.ParseYcFloatValue(equipmentValue, imbNgaAlmKey); ok {
							if value == 1 {
								equipmentImbalanceNumber++
							}
						}
					}
				}
				if equipmentOffNumber > 0 { // 如果有一个公变设备状态出线则公变状态数加1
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
			}
		}

		radioAreaTotalVO.RadioAreaOffNumber = radioAreaOffNumber
		radioAreaTotalVO.RadioAreaLowNumber = radioAreaLowNumber
		radioAreaTotalVO.RadioAreaOverloadNumber = radioAreaOverloadNumber
		radioAreaTotalVO.RadioAreaImbalanceNumber = radioAreaImbalanceNumber // 赋值返回对象
	}
}
func (s *operationMonitorService) ElectricityUserByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.ElectricityUserVO, error) {
	// 初始化返回对象
	electricityUserVO := &dataquery_api.ElectricityUserVO{
		ElectricityUserTotal:    0,
		TopLevelUserNumber:      0,
		FirstLeveUserNumber:     0,
		SecondLeveUserNumber:    0,
		TopLevelUserOffNumber:   0,
		FirstLeveUserOffNumber:  0,
		SecondLeveUserOffNumber: 0,
	}
	// 查询子区域下符合条件的用户
	var baseElectricityUsers []*tbaseelectricityuser.TBaseElectricityUser
	if typeParam == "Feeder" {
		// 查询馈线下符合条件的用户
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseelectricityuser.TBaseElectricityUser{}).
			Where("feeder_mrid = ? AND grade IN ?", mrid, []int{4, 5, 6}).
			Find(&baseElectricityUsers).Error
		if err != nil {
			return nil, errors.Wrap(err, "查询馈线下用电用户失败")
		}

	} else if typeParam == "SubregionAreaChild" {
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_electricity_user").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_child_mrid = ?) AND grade IN ?", mrid, []int{4, 5, 6}).
			Find(&baseElectricityUsers).Error
		if err != nil {
			return nil, errors.Wrap(err, "查询供区下用电用户失败")
		}

	} else if typeParam == "SubregionArea" {
		// 查询子区域的子区域（供区）下符合条件的用户
		var baseElectricityUsers []*tbaseelectricityuser.TBaseElectricityUser
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_electricity_user").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_child_mrid = ?) AND grade IN ?", mrid, []int{4, 5, 6}).
			Find(&baseElectricityUsers).Error

		if err != nil {
			return nil, errors.Wrap(err, "查询供区下用电用户失败")
		}

	}
	if len(baseElectricityUsers) > 0 {
		electricityUserVO.ElectricityUserTotal = len(baseElectricityUsers) // 获取用户总数
		// 统计各级用户数
		topLevelUserCount := 0
		firstLevelUserCount := 0
		secondLevelUserCount := 0
		for _, user := range baseElectricityUsers {
			switch user.Grade {
			case 4:
				topLevelUserCount++
			case 5:
				firstLevelUserCount++
			case 6:
				secondLevelUserCount++
			}
		}

		electricityUserVO.TopLevelUserNumber = topLevelUserCount
		electricityUserVO.FirstLeveUserNumber = firstLevelUserCount
		electricityUserVO.SecondLeveUserNumber = secondLevelUserCount

		// 查询馈线下的专变
		var equipmentList []*tbaseequipment.TBaseEquipment
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipment.TBaseEquipment{}).
			Where("feeder_mrid = ? AND electricity_user_mrid != '' AND equipment_type = ?", mrid, transformer_type).
			Find(&equipmentList).Error
		if err != nil {
			return nil, errors.Wrap(err, "查询馈线下专变设备失败")
		}

		if len(equipmentList) > 0 {
			electricityUserMridList := make(map[string]bool) // 使用map模拟Set
			for _, equipment := range equipmentList {
				if equipment.Mrid != "" {
					yxMap, _ := utils.HGetMultiByKey(ctx, s.redisCli.Client, []string{DT_YX_KEY + equipment.Mrid + ":" + power_off_alm})
					tDtYx := yxMap[DT_YX_KEY+equipment.Mrid+"PowerOff_Alm"]
					if tDtYx != nil && tDtYx["value"] == "1" && tDtYx["quality"] == "1" {
						electricityUserMridList[*equipment.ElectricityUserMrid] = true // 找出停电的专变
					}
				}
			}

			if len(electricityUserMridList) > 0 {
				// 将map的keys转为slice
				electricityUserMrids := make([]string, 0, len(electricityUserMridList))
				for mrid := range electricityUserMridList {
					electricityUserMrids = append(electricityUserMrids, mrid)
				}

				var baseElectricityUserList []*tbaseelectricityuser.TBaseElectricityUser
				err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
					Model(&tbaseelectricityuser.TBaseElectricityUser{}).
					Where("mrid IN ?", electricityUserMrids).
					Find(&baseElectricityUserList).Error

				if err != nil {
					return nil, errors.Wrap(err, "查询停电用户失败")
				}

				// 统计各级停电用户数
				topLevelUserOffCount := 0
				firstLevelUserOffCount := 0
				secondLevelUserOffCount := 0
				for _, user := range baseElectricityUserList {
					switch user.Grade {
					//获取特级用户停电数
					case 4:
						topLevelUserOffCount++
						//获取一级重要用户停电数
					case 5:
						firstLevelUserOffCount++
						//获取二级重要用户停电数
					case 6:
						secondLevelUserOffCount++
					}
				}
				electricityUserVO.TopLevelUserOffNumber = topLevelUserOffCount
				electricityUserVO.FirstLeveUserOffNumber = firstLevelUserOffCount
				electricityUserVO.SecondLeveUserOffNumber = secondLevelUserOffCount
			}
		}
	}
	return electricityUserVO, nil
}
func (s *operationMonitorService) PowerLineOperationListWell(ctx context.Context, mrid string, keyWords string, status string) ([]*dataquery_api.LineOperatingVO, error) {
	lineOperatingVOList := make([]*dataquery_api.LineOperatingVO, 0) // 线路运行状态数据初始化
	// 查询子区域的子区域（供区）下的馈线
	var baseFeederList []*tbasefeeder.TBaseFeeder
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_feeder").
		Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_child_mrid = ?)", mrid)

	if keyWords != "" {
		query = query.Where("`name` LIKE ?", "%"+keyWords+"%")
	}

	err := query.Find(&baseFeederList).Error

	if err != nil {
		return nil, errors.Wrap(err, "查询供区下的馈线失败")
	}
	pair, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "查询输出开关和母线段关系失败")
	}
	busbarSectionDTOMap := pair.Relationship
	switchKeys := make(map[string]struct{})
	feederSwitchMap := make(map[string]string)
	for _, baseFeeder := range baseFeederList {
		if baseFeeder.Mrid == "" {
			continue
		}
		switchDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, baseFeeder.Mrid)
		if err != nil {
			continue
		}
		feederSwitchMap[baseFeeder.Mrid] = switchDTO.ID
		if switchDTO != nil {
			switchKeys[DT_YC_KEY+switchDTO.ID+":Ia1"] = struct{}{}
			switchKeys[DT_YC_KEY+switchDTO.ID+":P1"] = struct{}{}
			switchKeys[DT_LOAD+switchDTO.ID+":LoadRate"] = struct{}{}

			if busbarSectionDTOMap != nil {
				if busbarSectionId, exists := busbarSectionDTOMap[switchDTO.ID]; exists {
					switchKeys[DT_YC_KEY+busbarSectionId+":Uab"] = struct{}{}
					switchKeys[DT_YC_KEY+busbarSectionId+":Ubc"] = struct{}{}
					switchKeys[DT_YC_KEY+busbarSectionId+":Uca"] = struct{}{}
				}
			}
		}
	}
	keys := make([]string, 0)
	for key := range switchKeys {
		keys = append(keys, key)
	}
	ycValueMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, keys)

	if len(baseFeederList) > 0 { // 如果有馈线
		for _, baseFeeder := range baseFeederList {
			lineOperatingVO := &dataquery_api.LineOperatingVO{}
			switchId := feederSwitchMap[baseFeeder.Mrid]
			lineOperatingVO.FeederMrid = baseFeeder.Mrid
			lineOperatingVO.FeederName = baseFeeder.Name

			loadPac := 0.0
			lineLoadingRate := 0.0
			powerLineStatus := "正常"
			voltageComplianceRate := 0.0
			maxI := 0.0
			maxU := 0.0

			// 获取当前时间
			tempTime := time.Now().UnixMilli()           // 当前时间戳(毫秒)
			upperTime := int64(24 * 60 * 60 * 1000 * 30) // 30天的时间差
			lowerTime := tempTime - upperTime            // 时间下限

			if switchId != "" {
				ftuiaKey := DT_YC_KEY + switchId + ":Ia1"
				if value, ok := utils.ParseYcFloatValue(ycValueMap, ftuiaKey); ok {
					maxI = value
					// 查询设备获取台账信息
					var equipmentCXFTU *tbaseequipment.TBaseEquipment
					err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
						Model(&tbaseequipment.TBaseEquipment{}).
						Where("mrid = ?", switchId).
						First(&equipmentCXFTU).Error
					if err == nil && equipmentCXFTU.LedgerCase != nil && *equipmentCXFTU.LedgerCase != "" {
						ratedCurrent := s.getRatedCurrent(equipmentCXFTU) // 解析XML模板文件获取额定电流
						if ratedCurrent != 0 {
							lineLoadingRate = maxI / ratedCurrent * 100.0 // 计算负载率
						}
					}
				}

				// 查询电压合格率
				voltageComplianceRate = s.queryComplianceRate(ctx, switchId, lowerTime, tempTime)

				ftuPowerKey := DT_YC_KEY + switchId + ":P1"
				if value, ok := utils.ParseYcFloatValue(ycValueMap, ftuPowerKey); ok {
					loadPac = value
				}

				loadRateKey := DT_LOAD + switchId + ":LoadRate"
				if valueMap, ok := ycValueMap[loadRateKey]; ok {
					lastUpdateTimeStr, updateTimeExists := valueMap["lastUpdateTime"]
					loadType, loadTypeExists := valueMap["loadType"]
					if updateTimeExists && loadTypeExists {
						if lastUpdateTime, err := strconv.ParseInt(lastUpdateTimeStr, 10, 64); err == nil {
							timeDiff := int64(math.Abs(float64(tempTime - lastUpdateTime)))
							if timeDiff >= 7200*1000 { // 7200秒 = 2小时
								switch loadType {
								case "1":
									powerLineStatus = "轻载" // 持续时间超过2小时轻载
								case "2":
									powerLineStatus = "重载" // 持续时间超过2小时重载
								case "4":
									powerLineStatus = "过载" // 持续时间超过2小时过载
								case "0":
									powerLineStatus = "空载" // 持续时间超过2小时空载
								}
							}
						}
					}
				}

				if busbarSectionDTOMap != nil {
					if busbarSection, exists := busbarSectionDTOMap[switchId]; exists {
						// 检查MXUAB
						mxuabKey := DT_YC_KEY + busbarSection + ":Uab"
						if value, ok := utils.ParseYcFloatValue(ycValueMap, mxuabKey); ok {
							maxU = math.Max(maxU, value)
						}

						// 检查MXUBC
						mxubcKey := DT_YC_KEY + busbarSection + ":Ubc"
						if value, ok := utils.ParseYcFloatValue(ycValueMap, mxubcKey); ok {
							maxU = math.Max(maxU, value)
						}

						// 检查MXUCA
						mxucaKey := DT_YC_KEY + busbarSection + ":Uca"
						if value, ok := utils.ParseYcFloatValue(ycValueMap, mxucaKey); ok {
							maxU = math.Max(maxU, value)
							if maxU < 0.03 {
								powerLineStatus = "主线停电"
							}
						}
					}
				}
			}

			lineOperatingVO.LoadPac = loadPac
			lineOperatingVO.LineLoadingRate = lineLoadingRate
			lineOperatingVO.LinePowervoltage = maxU
			lineOperatingVO.PowerLineStatus = powerLineStatus
			lineOperatingVO.VoltageComplianceRate = voltageComplianceRate

			lineOperatingVOList = append(lineOperatingVOList, lineOperatingVO)
		}
	}
	if len(lineOperatingVOList) == 0 { // 如果没有线路运行状态数据，直接返回
		return lineOperatingVOList, nil
	} else if status != "" {
		switch status {
		case "WARNING":
			// 过滤出支线停电状态数据
			filteredList := make([]*dataquery_api.LineOperatingVO, 0)
			for _, vo := range lineOperatingVOList {
				if vo.PowerLineStatus == "支线停电" {
					filteredList = append(filteredList, vo)
				}
			}
			return filteredList, nil
		case "NORMAL":
			// 过滤出正常状态数据
			filteredList := make([]*dataquery_api.LineOperatingVO, 0)
			for _, vo := range lineOperatingVOList {
				if vo.PowerLineStatus == "正常" {
					filteredList = append(filteredList, vo)
				}
			}
			return filteredList, nil
		default:
			// 移除正常和支线停电状态数据
			filteredList := make([]*dataquery_api.LineOperatingVO, 0)
			for _, vo := range lineOperatingVOList {
				if vo.PowerLineStatus != "正常" && vo.PowerLineStatus != "空载" && vo.PowerLineStatus != "支线停电" {
					filteredList = append(filteredList, vo)
				}
			}
			return filteredList, nil
		}
	}
	return lineOperatingVOList, nil
}
func (s *operationMonitorService) GetRadioAreaStatusByMrid(ctx context.Context, mrid string, status string, typeParam string) ([]*dataquery_api.RadioAreaInfo, error) {
	radioAreaInfos := make([]*dataquery_api.RadioAreaInfo, 0)  // 台区详情数据初始化
	equipmentList := make([]*tbaseequipment.TBaseEquipment, 0) // 台区下公变详情数据初始化

	var err error
	if typeParam == "SubregionArea" {
		// 查询区域下的台区公变设备
		err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_equipment").
			Where("radio_area_mrid IN (SELECT mrid FROM t_base_radio_area WHERE subregion_mrid = ?) AND equipment_type = ?", mrid, transformer_type).
			Find(&equipmentList).Error
	} else if typeParam == "SubregionAreaChild" {
		err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_equipment e").
			Joins("INNER JOIN t_base_radio_area ra ON e.radio_area_mrid = ra.mrid").
			Joins("INNER JOIN t_base_station s ON ra.station_mrid = s.mrid").
			Where("s.subregion_child_mrid = ? AND e.equipment_type = ?", mrid, transformer_type).
			Find(&equipmentList).Error
	} else if typeParam == "Feeder" {
		// 查询区域下的台区公变设备
		err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_equipment").
			Where("radio_area_mrid IN (SELECT mrid FROM t_base_radio_area WHERE feeder_mrid = ?) AND equipment_type = ?", mrid, transformer_type).
			Find(&equipmentList).Error
	} else {
		// 记录错误但不中断处理，直接返回空列表
		return radioAreaInfos, nil
	}

	if err != nil {
		return nil, errors.Wrap(err, "查询台区公变设备失败")
	}

	if len(equipmentList) == 0 {
		return radioAreaInfos, nil
	}
	// 构建Redis键集合
	ids := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			keyPowerOff := DT_YX_KEY + equipment.Mrid + ":PowerOff_Alm"
			keyLowPower := DT_YX_KEY + equipment.Mrid + ":PTUV_Alm"
			keyOverload := DT_YX_KEY + equipment.Mrid + ":PTOC_Hvld_Alm"
			keyImbalance := DT_YX_KEY + equipment.Mrid + ":ImbNgA_Alm"
			ids = append(ids, keyPowerOff, keyLowPower, keyOverload, keyImbalance)
		}
	}

	// 批量查询Redis数据
	mapValue, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ids)
	if err != nil {
		// 记录错误但继续处理
	}

	// 按radioAreaMrid分组设备
	equipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil {
			equipmentMap[*equipment.RadioAreaMrid] = append(equipmentMap[*equipment.RadioAreaMrid], equipment)
		}
	}

	// 遍历处理每组设备
	for radioAreaMrid, equipmentInfos := range equipmentMap {
		for _, equipment := range equipmentInfos {
			if equipment.Mrid != "" {
				// 查询台区信息
				var radioAreaInfo *dataquery_api.RadioAreaInfo
				err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
					Table("t_base_radio_area A").
					Select("A.mrid as radio_area_mrid, A.name as radio_area_name, A.feeder_mrid as feeder_mrid, B.name as feeder_name, A.graph_main as graph_id, A.station_mrid as station_mrid, C.name as station_name").
					Joins("LEFT JOIN t_base_feeder B ON B.mrid = A.feeder_mrid").
					Joins("LEFT JOIN t_base_station C ON C.mrid = A.station_mrid").
					Where("A.mrid = ?", radioAreaMrid).
					Limit(1).
					Find(&radioAreaInfo).Error
				if err != nil || radioAreaInfo == nil {
					continue
				}
				switch status {
				case "td": // 停电
					key := DT_YX_KEY + equipment.Mrid + ":PowerOff_Alm"
					if value, exists := mapValue[key]; exists {
						if quality, qExists := value["quality"]; qExists && quality == "1" {
							if valueStr, vExists := value["value"]; vExists && valueStr == "1" {
								if timeStampStr, tsExists := value["time_stamp"]; tsExists {
									if timeStamp, parseErr := strconv.ParseInt(timeStampStr, 10, 64); parseErr == nil {
										radioAreaInfo.RadioAreaOffTime = timeStamp
									}
								}
								statusStr := "停电"
								radioAreaInfo.RadioAreaStatus = statusStr
								radioAreaInfos = append(radioAreaInfos, radioAreaInfo)
							}
						}
					}
				case "ddy": // 低电压
					key := DT_YX_KEY + equipment.Mrid + ":PTUV_Alm"
					if value, exists := mapValue[key]; exists {
						if quality, qExists := value["quality"]; qExists && quality == "1" {
							if valueStr, vExists := value["value"]; vExists && valueStr == "1" {
								if timeStampStr, tsExists := value["time_stamp"]; tsExists {
									if timeStamp, parseErr := strconv.ParseInt(timeStampStr, 10, 64); parseErr == nil {
										radioAreaInfo.RadioAreaOffTime = timeStamp
									}
								}
								statusStr := "低电压"
								radioAreaInfo.RadioAreaStatus = statusStr
								radioAreaInfos = append(radioAreaInfos, radioAreaInfo)
							}
						}
					}
				case "zz": // 重载
					key := DT_YX_KEY + equipment.Mrid + ":PTOC_Hvld_Alm"
					if value, exists := mapValue[key]; exists {
						if quality, qExists := value["quality"]; qExists && quality == "1" {
							if valueStr, vExists := value["value"]; vExists && valueStr == "1" {
								if timeStampStr, tsExists := value["time_stamp"]; tsExists {
									if timeStamp, parseErr := strconv.ParseInt(timeStampStr, 10, 64); parseErr == nil {
										radioAreaInfo.RadioAreaOffTime = timeStamp
									}
								}
								statusStr := "重载"
								radioAreaInfo.RadioAreaStatus = statusStr
								radioAreaInfos = append(radioAreaInfos, radioAreaInfo)
							}
						}
					}
				case "bph": // 三相不平衡
					key := DT_YX_KEY + equipment.Mrid + ":ImbNgA_Alm"
					if value, exists := mapValue[key]; exists {
						if quality, qExists := value["quality"]; qExists && quality == "1" {
							if valueStr, vExists := value["value"]; vExists && valueStr == "1" {
								if timeStampStr, tsExists := value["time_stamp"]; tsExists {
									if timeStamp, parseErr := strconv.ParseInt(timeStampStr, 10, 64); parseErr == nil {
										radioAreaInfo.RadioAreaOffTime = timeStamp
									}
								}
								radioAreaInfo.RadioAreaStatus = "三相不平衡"
								radioAreaInfos = append(radioAreaInfos, radioAreaInfo)
							}
						}
					}
				}
			}
		}
	}

	// 去重（台区下可能有多个公变）
	uniqueRadioAreaInfos := make([]*dataquery_api.RadioAreaInfo, 0)
	seen := make(map[string]bool)
	for _, info := range radioAreaInfos {
		if info.RadioAreaMrid != "" && !seen[info.RadioAreaMrid] {
			seen[info.RadioAreaMrid] = true
			uniqueRadioAreaInfos = append(uniqueRadioAreaInfos, info)
		}
	}

	return uniqueRadioAreaInfos, nil

}

func (s *operationMonitorService) GetPowerLineStatusByMrid(ctx context.Context, mrid string, status string, typeParam string) ([]*dataquery_api.PowerLineInfo, error) {
	powerLineInfos := make([]*dataquery_api.PowerLineInfo, 0)
	currentTime := time.Now().UnixMilli()
	twoMonthTime := currentTime - 60*24*60*60*1000 // 两个月前的时间戳
	var baseFeederList []*tbasefeeder.TBaseFeeder
	var err error
	if typeParam == "SubregionArea" {
		err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_feeder").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_mrid = ?)", mrid).
			Find(&baseFeederList).Error
	} else if typeParam == "SubregionAreaChild" {
		err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Table("t_base_feeder").
			Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_child_mrid = ?)", mrid).
			Find(&baseFeederList).Error
	} else {
		// 参数错误，返回空列表
		return powerLineInfos, nil
	}
	if len(baseFeederList) == 0 {
		return powerLineInfos, nil
	}
	pair, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		return nil, err
	}
	switchMap := pair.Relationship
	switchCache := make(map[string]string)
	// 拼接redis-key查询实时数据
	equipmentKeys := make([]string, 0)
	for _, baseFeeder := range baseFeederList {
		if baseFeeder.Mrid != "" {
			switchDTO, _ := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, baseFeeder.Mrid)
			if switchDTO != nil {
				switchCache[baseFeeder.Mrid] = switchDTO.ID
				if switchMap != nil && switchMap[switchDTO.ID] != "" {
					busbarSectionId := switchMap[switchDTO.ID]
					equipmentKeys = append(equipmentKeys, DT_YC_KEY+busbarSectionId+":Uab")
					equipmentKeys = append(equipmentKeys, DT_YC_KEY+busbarSectionId+":Ubc")
					equipmentKeys = append(equipmentKeys, DT_YC_KEY+busbarSectionId+":Uca") // 获取母线电压遥测
				}
				equipmentKeys = append(equipmentKeys, DT_LOAD+switchDTO.ID+":LoadRate") // 获取重载信息
			}
		}
	}

	//批量查询Redis数据
	equipmentValueMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)
	// 获取馈线mrid列表
	feederMrids := make([]string, 0, len(baseFeederList))
	for _, baseFeeder := range baseFeederList {
		if baseFeeder.Mrid != "" {
			feederMrids = append(feederMrids, baseFeeder.Mrid)
		}
	}
	var powerLineInfoList []*dataquery_api.PowerLineInfo
	err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_feeder A").
		Select("A.mrid as feeder_mrid, A.name as feeder_name, A.station_mrid as station_mrid, B.name as station_name, A.subregion_mrid as subregion_mrid, C.name as subregion_name, A.monitor_graph as graph_id").
		Joins("LEFT JOIN t_base_station B ON B.mrid = A.station_mrid").
		Joins("LEFT JOIN t_base_subregion C ON C.mrid = A.subregion_mrid").
		Where("A.mrid IN ?", feederMrids).
		Find(&powerLineInfoList).Error
	if err != nil {
		return nil, errors.Wrap(err, "查询线路信息失败")
	}
	// 根据传参筛选出指定状态的馈线
	for _, powerLine := range powerLineInfoList {
		// TODO: 实现SwitchCache.get(mrid)的逻辑
		switchId := switchCache[converter.StringValue(powerLine.FeederMrid)]
		if switchId == "" {
			continue
		}
		switch status {
		case "mxtd": // 主线停电
			if switchMap != nil && switchMap[switchId] != "" {
				maxU := 0.0
				busbarSectionId := switchMap[switchId]
				mxuabKey := DT_YC_KEY + busbarSectionId + ":Uab"
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, mxuabKey); ok {
					maxU = math.Max(maxU, value)
				}

				mxubcKey := DT_YC_KEY + busbarSectionId + ":Ubc"
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, mxubcKey); ok {
					maxU = math.Max(maxU, value)
				}
				mxucaKey := DT_YC_KEY + busbarSectionId + ":Uca"
				if value, ok := utils.ParseYcFloatValue(equipmentValueMap, mxucaKey); ok {
					maxU = math.Max(maxU, value)
					if maxU < 0.03 {
						statusStr := "主线停电"
						powerLine.FeederStatus = &statusStr
						valueMap, _ := equipmentValueMap[mxucaKey]
						if valueMap != nil {
							if timeStampStr, exists := valueMap["time_stamp"]; exists {
								if timeStamp, err := strconv.ParseInt(timeStampStr, 10, 64); err == nil {
									powerLine.Time = &timeStamp
								}
							}
						}
						powerLineInfos = append(powerLineInfos, powerLine)
					}
				}
			}
		case "zz": // 重载
			loadRateKey := DT_LOAD + switchId + ":LoadRate"
			if valueMap, ok := equipmentValueMap[loadRateKey]; ok {
				loadType, loadTypeExists := valueMap["loadType"]
				lastUpdateTimeStr, updateTimeExists := valueMap["lastUpdateTime"]
				if loadTypeExists && updateTimeExists {
					if lastUpdateTime, err := strconv.ParseInt(lastUpdateTimeStr, 10, 64); err == nil {
						tempTime := int64(math.Abs(float64(currentTime - lastUpdateTime)))
						if tempTime >= 7200*1000 && loadType == "2" { // 7200秒 = 2小时
							statusStr := "重载"
							powerLine.FeederStatus = &statusStr
							powerLine.Time = &lastUpdateTime
							powerLineInfos = append(powerLineInfos, powerLine)
						}
					}
				}
			}
		case "pftd": // 频繁停电
			var count int64
			err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
				Model(&thistoryfeederqualified.THistoryFeederQualified{}).
				Where("equipment_mrid = ? AND qualified_flag = ? AND sample_time BETWEEN ? AND ?",
					switchId, -2, twoMonthTime, currentTime).
				Count(&count).Error

			if err == nil && count > 3 {
				statusStr := "频繁停电"
				powerLine.FeederStatus = &statusStr
				powerLine.Time = nil
				powerLineInfos = append(powerLineInfos, powerLine)
			}
		case "zxtd": // 支线停电
			// todo 暂时不考虑
		}
	}
	return powerLineInfos, nil
}

func (s *operationMonitorService) GetOffPowerUserByMrid(ctx context.Context, mrid string, typeParam string) ([]*dataquery_api.OffPowerUserInfo, error) {
	offPowerUserInfos := make([]*dataquery_api.OffPowerUserInfo, 0) // 存储用户停电数据
	currentTime := time.Now().UnixMilli()                           // 当前时间戳
	// 根据类型查询区域下符合条件的所有专变
	var equipmentList []*tbaseequipment.TBaseEquipment
	var err error
	err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_equipment A").
		Joins("LEFT JOIN t_base_electricity_user B ON A.electricity_user_mrid = B.mrid").
		Where("A.station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_mrid = ?) AND A.equipment_type = ? AND (A.electricity_user_mrid != '' OR A.electricity_user_mrid IS NOT NULL) AND B.grade = ?", mrid, transformer_type, typeParam).
		Find(&equipmentList).Error
	if err != nil {
		return nil, errors.Wrap(err, "查询专变设备失败")
	}
	if len(equipmentList) > 0 {
		// 获取用户mrid列表
		userMrids := make([]string, 0, len(equipmentList))
		for _, equipment := range equipmentList {
			if equipment.ElectricityUserMrid != nil && *equipment.ElectricityUserMrid != "" {
				userMrids = append(userMrids, *equipment.ElectricityUserMrid)
			}
		}

		if len(userMrids) > 0 {
			// 查询用户停电信息
			// 使用根据提供的SQL实现的查询
			var offPowerUserInfoList []*dataquery_api.OffPowerUserInfo
			err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
				Table("t_base_electricity_user A").
				Select("A.mrid as electricity_user_mrid, A.name as electricity_user_name, A.radio_area_mrid as radio_area_mrid, A.grade as grade, B.name as radio_area_name, A.feeder_mrid as feeder_mrid, C.name as feeder_name").
				Joins("LEFT JOIN t_base_radio_area B ON B.mrid = A.radio_area_mrid").
				Joins("LEFT JOIN t_base_feeder C ON C.mrid = A.feeder_mrid").
				Where("A.mrid IN ?", userMrids).
				Find(&offPowerUserInfoList).Error
			if err != nil {
				return nil, errors.Wrap(err, "查询用户停电信息失败")
			}

			// 构建设备映射
			equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
			for _, equipment := range equipmentList {
				if equipment.ElectricityUserMrid != nil && *equipment.ElectricityUserMrid != "" {
					equipmentMap[*equipment.ElectricityUserMrid] = equipment
				}
			}

			// 构建Redis键集合
			equipmentKeys := make([]string, 0, len(equipmentList))
			for _, equipment := range equipmentList {
				if equipment.Mrid != "" {
					key := DT_YX_KEY + equipment.Mrid + ":" + power_off_alm
					equipmentKeys = append(equipmentKeys, key)
				}
			}

			// 批量查询Redis数据
			// 注意：如果utils.HPipGetData2Map方法不存在，请实现或使用其他Redis批量查询方法
			equipmentValueMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)

			// 获取专变停电状态
			for _, offPowerUser := range offPowerUserInfoList {
				if offPowerUser.ElectricityUserMrid == "" {
					continue
				}
				equipment, exists := equipmentMap[offPowerUser.ElectricityUserMrid]
				if !exists {
					continue
				}
				if equipment.Mrid != "" {
					key := DT_YX_KEY + equipment.Mrid + ":" + power_off_alm
					if valueMap, ok := equipmentValueMap[key]; ok {
						if quality, qExists := valueMap["quality"]; qExists && quality == "1" {
							if timeStampStr, tsExists := valueMap["time_stamp"]; tsExists {
								if timeStamp, parseErr := strconv.ParseInt(timeStampStr, 10, 64); parseErr == nil {
									// 设置停电时间
									// 注意：如果DateUtil.getDateByStamp方法不存在，请实现或使用其他日期转换方法
									timestampInt := utils.DateFormatTimestamp(timeStamp)
									offPowerUser.Time = timestampInt

									// 计算停电时长 (小时)
									duration := float64(currentTime-timeStamp) / (1000 * 3600)
									offPowerUser.OffPowerDuration = duration

									offPowerUserInfos = append(offPowerUserInfos, offPowerUser)
								}
							}
						}
					}
				}
			}
		}
	}
	// 根据类型赋值用户等级名字
	for _, offPowerUserInfo := range offPowerUserInfos {
		switch offPowerUserInfo.Grade {
		case "4":
			grade := "特级用户"
			offPowerUserInfo.Grade = grade
		case "5":
			grade := "一级重要用户"
			offPowerUserInfo.Grade = grade
		case "6":
			grade := "二级重要用户"
			offPowerUserInfo.Grade = grade
		}
	}

	return offPowerUserInfos, nil
}

func (s *operationMonitorService) GetFeederQualifiedInfo(ctx context.Context, mrid string) (*dataquery_api.QualifiedInfoVO, error) {
	qualifiedInfoVO := &dataquery_api.QualifiedInfoVO{
		VoltageQualifiedRate: 0.0,
		Total:                0,
		UnqualifiedNum:       0,
		UnQualifiedInfoList:  make([]*dataquery_api.UnQualifiedInfo, 0),
	} // 初始化数据

	standardV := 10.0 // 标准电压

	// 查询出该子区域下的所有馈线
	var baseFeederList []*tbasefeeder.TBaseFeeder
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_feeder").
		Where("station_mrid IN (SELECT mrid FROM t_base_station WHERE subregion_mrid = ?)", mrid).
		Find(&baseFeederList).Error
	if err != nil {
		return nil, errors.Wrap(err, "查询子区域下的馈线失败")
	}
	pair, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "查询开关母线关系失败")
	}
	var switchBusbarSectionMap = pair.Relationship
	feederMrids := make([]string, 0, len(baseFeederList))
	switchKeys := make([]string, 0)
	switchCache := make(map[string]string)
	for _, baseFeeder := range baseFeederList {
		if baseFeeder.Mrid != "" {
			feederMrids = append(feederMrids, baseFeeder.Mrid)
			switchDTO, _ := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(ctx, baseFeeder.Mrid)
			if switchDTO != nil && switchBusbarSectionMap != nil {
				switchCache[baseFeeder.Mrid] = switchDTO.ID
				if busbarSectionId, exists := switchBusbarSectionMap[switchDTO.ID]; exists {
					switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Uab")
					switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Ubc")
					switchKeys = append(switchKeys, DT_YC_KEY+busbarSectionId+":Uca")
				}
			}
		}
	}
	var powerLineInfoList []*dataquery_api.PowerLineInfo
	err = s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_feeder A").
		Select("A.mrid as feeder_mrid, A.name as feeder_name, A.station_mrid as station_mrid, B.name as station_name, A.subregion_mrid as subregion_mrid, C.name as subregion_name, A.monitor_graph as graph_id").
		Joins("LEFT JOIN t_base_station B ON B.mrid = A.station_mrid").
		Joins("LEFT JOIN t_base_subregion C ON C.mrid = A.subregion_mrid").
		Where("A.mrid IN ?", feederMrids).
		Find(&powerLineInfoList).Error
	if err != nil {
		return nil, errors.Wrap(err, "查询线路信息失败")
	}
	// 批量查询Redis数据
	switchValueMap, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, switchKeys)

	for _, powerLineInfo := range powerLineInfoList {
		switchId := switchCache[converter.StringValue(powerLineInfo.FeederMrid)]
		if switchId == "" || switchBusbarSectionMap == nil {
			continue
		}
		if busbarSectionId, exists := switchBusbarSectionMap[switchId]; exists {
			maxU := 0.0
			qualifiedRate := 0.0

			mxuabKey := DT_YC_KEY + busbarSectionId + ":Uab"
			if value, ok := utils.ParseYcFloatValue(switchValueMap, mxuabKey); ok {
				maxU = math.Max(maxU, value)
			}

			mxubcKey := DT_YC_KEY + busbarSectionId + ":Ubc"
			if value, ok := utils.ParseYcFloatValue(switchValueMap, mxubcKey); ok {
				maxU = math.Max(maxU, value)
			}
			mxucaKey := DT_YC_KEY + busbarSectionId + ":Uca"
			if valueMap, ok := switchValueMap[mxucaKey]; ok {
				if quality, exists := valueMap["quality"]; exists && quality == "1" {
					if valueStr, exists := valueMap["value"]; exists {
						value, err := strconv.ParseFloat(valueStr, 64)
						if err == nil {
							continue
						}
						maxU = math.Max(maxU, value)
						if maxU < standardV { // 小于标准
							qualifiedRate = (standardV - maxU) / standardV * 100 // 计算电压合格率
							if qualifiedRate > 10 {
								unQualifiedInfo := &dataquery_api.UnQualifiedInfo{
									FeederMrid:  powerLineInfo.FeederMrid,
									FeederName:  powerLineInfo.FeederName,
									StationMrid: powerLineInfo.StationMrid,
									StationName: powerLineInfo.StationName,
									Voltage:     &maxU, // 电压值
								}

								if timeStampStr, exists := valueMap["time_stamp"]; exists {
									if timeStamp, err := strconv.ParseInt(timeStampStr, 10, 64); err == nil {
										unQualifiedInfo.Time = &timeStamp // 实时数据上传的时间戳
									}
								}
								qualifiedInfoVO.UnQualifiedInfoList = append(qualifiedInfoVO.UnQualifiedInfoList, unQualifiedInfo) // 添加到不合格数据
							}
						} else if maxU > standardV {
							qualifiedRate = (maxU - standardV) / standardV * 100 // 计算电压合格率
							if qualifiedRate > 7 {
								unQualifiedInfo := &dataquery_api.UnQualifiedInfo{
									FeederMrid:  powerLineInfo.FeederMrid,
									FeederName:  powerLineInfo.FeederName,
									StationMrid: powerLineInfo.StationMrid,
									StationName: powerLineInfo.StationName,
									Voltage:     &maxU, // 电压值
								}

								if timeStampStr, exists := valueMap["time_stamp"]; exists {
									if timeStamp, err := strconv.ParseInt(timeStampStr, 10, 64); err == nil {
										unQualifiedInfo.Time = &timeStamp // 实时数据上传的时间戳
									}
								}

								qualifiedInfoVO.UnQualifiedInfoList = append(qualifiedInfoVO.UnQualifiedInfoList, unQualifiedInfo) // 添加到不合格数据
							}
						}
					}
				}
			}
		}
	}
	// 计算该区域下馈线合格率合格率
	feederQualifiedRate := float64(len(feederMrids)-len(qualifiedInfoVO.UnQualifiedInfoList)) / float64(len(feederMrids)) * 100
	qualifiedInfoVO.Total = len(feederMrids)                                  // 总数
	qualifiedInfoVO.UnqualifiedNum = len(qualifiedInfoVO.UnQualifiedInfoList) // 不合格数
	qualifiedInfoVO.VoltageQualifiedRate = feederQualifiedRate                // voltage合格率
	return qualifiedInfoVO, nil
}

func (s *operationMonitorService) GetTransformerQualifiedInfo(ctx context.Context, mrid string) (*dataquery_api.QualifiedInfoVO, error) {
	qualifiedInfoVO := &dataquery_api.QualifiedInfoVO{
		VoltageQualifiedRate: 0.0,
		Total:                0,
		UnqualifiedNum:       0,
		UnQualifiedInfoList:  make([]*dataquery_api.UnQualifiedInfo, 0),
	}

	standardV := 220.0 // 标准电压
	// 查询出子区域下所有公变
	// 注意：这里使用了根据Java代码推断的查询，如果实际表结构不同，请调整
	var unQualifiedInfos []*dataquery_api.UnQualifiedInfo
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_base_equipment E").
		Select("E.mrid as equipment_mrid, E.name as equipment_name, E.feeder_mrid as feeder_mrid, B.name as feeder_name, E.station_mrid as station_mrid, C.name as station_name, E.radio_area_mrid as radio_area_mrid, D.name as radio_area_name").
		Joins("LEFT JOIN t_base_feeder B ON B.mrid = E.feeder_mrid").
		Joins("LEFT JOIN t_base_station C ON C.mrid = E.station_mrid").
		Joins("LEFT JOIN t_base_radio_area D ON D.mrid = E.radio_area_mrid").
		Where("E.subregion_mrid = ? AND E.equipment_type = ? AND E.radio_area_mrid IS NOT NULL AND E.radio_area_mrid != ''", mrid, transformer_type).
		Find(&unQualifiedInfos).Error

	if err != nil {
		return nil, errors.Wrap(err, "查询子区域下公变设备失败")
	}

	if len(unQualifiedInfos) == 0 {
		return qualifiedInfoVO, nil
	}
	// 整理变压器并且拼接实时数据键值
	equipmentKeyMap := make(map[string]string)
	equipmentKeys := make([]string, 0)
	equipmentMrids := make([]string, 0)

	for _, equipment := range unQualifiedInfos {
		if equipment.EquipmentMrid != nil {
			key := T_DAY_YC + *equipment.EquipmentMrid + ":PhV_phsA"
			equipmentKeyMap[*equipment.EquipmentMrid] = key
			equipmentMrids = append(equipmentMrids, *equipment.EquipmentMrid)
			equipmentKeys = append(equipmentKeys, key)
		}
	}

	if len(equipmentMrids) == 0 {
		return qualifiedInfoVO, nil
	}
	// 批量查询Redis数据
	equipmentValues, _ := utils.HPipGetData2Map(ctx, s.redisCli.Client, equipmentKeys)
	equipmentQualifiedRate := 0.0
	total := len(unQualifiedInfos)
	unqualifiedCount := 0

	// 通过实时数据库进行逻辑判断找出电压不合格的台区
	for _, unQualifiedInfo := range unQualifiedInfos {
		if unQualifiedInfo.EquipmentMrid != nil {
			mridKey := equipmentKeyMap[*unQualifiedInfo.EquipmentMrid]
			valueMap, exists := equipmentValues[mridKey]
			if !exists || valueMap == nil {
				continue
			}
			quality, qExists := valueMap["quality"]
			if qExists && quality == "1" {
				valueStr, vExists := valueMap["value"]
				if !vExists {
					continue
				}
				maxU, parseErr := strconv.ParseFloat(valueStr, 64)
				if parseErr == nil {
					qualifiedRate := 0.0
					if maxU < standardV {
						qualifiedRate = (standardV - maxU) / standardV * 100
						if qualifiedRate > 10 {
							if timeStamp, tsParseErr := strconv.ParseInt(valueMap["time_stamp"], 10, 64); tsParseErr == nil {
								unQualifiedInfo.Time = &timeStamp
							}
							unQualifiedInfo.Voltage = &maxU
							qualifiedInfoVO.UnQualifiedInfoList = append(qualifiedInfoVO.UnQualifiedInfoList, unQualifiedInfo)
							unqualifiedCount++
						}
					} else if maxU > standardV {
						qualifiedRate = (maxU - standardV) / standardV * 100
						if qualifiedRate > 7 {
							if timeStamp, tsParseErr := strconv.ParseInt(valueMap["time_stamp"], 10, 64); tsParseErr == nil {
								unQualifiedInfo.Time = &timeStamp
							}
							unQualifiedInfo.Voltage = &maxU
							qualifiedInfoVO.UnQualifiedInfoList = append(qualifiedInfoVO.UnQualifiedInfoList, unQualifiedInfo)
							unqualifiedCount++
						}
					}
				}
			}
		}
	}

	if total > 0 {
		equipmentQualifiedRate = float64(total-unqualifiedCount) / float64(total) * 100
	}

	qualifiedInfoVO.Total = total
	qualifiedInfoVO.UnqualifiedNum = unqualifiedCount
	qualifiedInfoVO.VoltageQualifiedRate = equipmentQualifiedRate

	return qualifiedInfoVO, nil
}

// NewOperationMonitorService 创建服务实例
func NewOperationMonitorService(dasConfigSrv srv_interface.Service) srv_interface.OperationMonitoringService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &operationMonitorService{
		dasConfigSrv: dasConfigSrv,
		redisCli:     redisCli,
	}
}
func (s *operationMonitorService) getRatedCurrent(equipment *tbaseequipment.TBaseEquipment) float64 {
	// 台账，额定功率
	if equipment.LedgerCase == nil || *equipment.LedgerCase == "" {
		return 1
	}

	xmlModelUtil := common.NewXmlModelUtil()
	baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
	err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
	if err != nil {
		log.Errorf("解析设备台账XML失败: %v", err)
		return 1
	}

	if baseEquipmentSmalltypeDto.ObjectModelLedger == nil {
		return 1
	}

	for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedCurrent" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				return val
			}
		}
	}

	return 1
}

// queryComplianceRate 查询电压合格率
func (s *operationMonitorService) queryComplianceRate(ctx context.Context, mrid string, lowerTime, tempTime int64) float64 {
	var result struct {
		VoltageComplianceRate float64 `json:"voltage_compliance_rate"`
	}

	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_history_feeder_qualified").
		Select(`
			COALESCE(
				(SUM(CASE WHEN qualified_flag = 0 THEN 1 ELSE 0 END) * 100.0 / 
				 NULLIF((SUM(CASE WHEN qualified_flag = 0 THEN 1 ELSE 0 END) + SUM(CASE WHEN qualified_flag IN (1, -1) THEN 1 ELSE 0 END)), 0)),
				0
			) AS voltage_compliance_rate
		`).
		Where("equipment_mrid = ? AND sample_time BETWEEN ? AND ?", mrid, lowerTime, tempTime)

	err := query.Scan(&result).Error
	if err != nil {
		// 记录错误但返回0
		return 0
	}

	return result.VoltageComplianceRate
}
