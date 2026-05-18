package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/teconomicstrategy"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/teconomicstrategyinfo"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// microNetworkService 微网服务实现
type microNetworkService struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

// GetMonitorData 查询微网监视总览数据
func (s *microNetworkService) GetMonitorData(ctx context.Context, powerAreaMrid string) (*dataquery_api.MonitorDataVO, error) {
	monitorDataVO := &dataquery_api.MonitorDataVO{}
	rangeDataVO := &dataquery_api.RangeDataVO{}
	// 查询微网下关联的设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)
	query = query.Select("mrid", "equipment_type", "ledger_case")

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	// 查询实时遥信或统计数据
	ycList := make([]string, 0)
	equipmentMap := make(map[int][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[int(*equipment.EquipmentType)] = append(equipmentMap[int(*equipment.EquipmentType)], equipment)
		}
	}

	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			switch equipmentType {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				// 光伏
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":DWh")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotVar")
			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				// 风电
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":DWh")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotVar")
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				// 储能
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":SOC")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW_SE")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day")
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				// 充电桩
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":Chad_Wh")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":ChaW")
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				// 配变
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
				ycList = append(ycList, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Day")
				ycList = append(ycList, DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Day")
			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				// 沼气
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
				ycList = append(ycList, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Day")
			case equipment_type_enum.NORMAL_LOAD.GetEquipmentTypeLabel():
				// 负荷
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotW")
				ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":DWh")
			}
		}
	}

	// 批量查询Redis遥测数据
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
	if err != nil {
		log.Errorf("查询Redis遥测数据失败: %v", err)
	}
	// 计算各自功率、电量，可调能力
	var storageChad float64
	var storageDisChad float64
	var transformerSupWh float64
	var transformerRevWh float64
	var biogasSupWh float64
	var photovoltaicValue float64
	var biogasValue float64
	var storageValue float64
	var chargingValue float64
	var windValue float64
	var chargeState float64
	var controlLoadValue float64
	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			ratedPower := s.getRatePower(equipment)
			if equipmentType == equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel() {
				// 光伏
				monitorDataVO.PhotovoltaicActive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", monitorDataVO.PhotovoltaicActive)
				monitorDataVO.PhotovoltaicReactive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotVar", monitorDataVO.PhotovoltaicReactive)
				monitorDataVO.PhotovoltaicElectricity = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DWh", monitorDataVO.PhotovoltaicElectricity)
				// 可调能力 （上调：额定-功率，下调：0）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":TotW"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							photovoltaicValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									photovoltaicValue += rp - v
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								photovoltaicValue += rp
							}
						}
					}
				}
			} else if equipmentType == equipment_type_enum.WIND.GetEquipmentTypeLabel() {
				// 风电
				monitorDataVO.WindActive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", monitorDataVO.WindActive)
				monitorDataVO.WindReactive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotVar", monitorDataVO.WindReactive)
				monitorDataVO.WindElectricity = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DWh", monitorDataVO.WindElectricity)
				// 可调能力 （上调：额定-功率，下调：0）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":TotW"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							windValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									windValue += rp - v
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								windValue += rp
							}
						}
					}
				}
			} else if equipmentType == equipment_type_enum.BIOGAS.GetEquipmentTypeLabel() {
				// 沼气
				monitorDataVO.BiogasActive = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", monitorDataVO.BiogasActive)
				monitorDataVO.BiogasElectricity = s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Day", &biogasSupWh)
				// 可调能力 （上调：额定-功率，下调：0）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":TotW"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							biogasValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									biogasValue += rp - v
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								biogasValue += rp
							}
						}
					}
				}
			} else if equipmentType == equipment_type_enum.STORAGE.GetEquipmentTypeLabel() {
				// 储能
				monitorDataVO.StoragePower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_SE", monitorDataVO.StoragePower)
				storageChad = converter.Float64Value(s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh_Day", &storageChad))
				storageDisChad = converter.Float64Value(s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DisChad_Wh_Day", &storageDisChad))
				// 可调能力 （上调：装机容量-功率绝对值，下调：-上调）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":TotW_SE"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							storageValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									storageValue += rp - math.Abs(v)
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								storageValue += rp
							}
						}
					}
				}
				// 计算剩余电量
				mapSOC, exists := ycMap[DT_YC_KEY+equipment.Mrid+":SOC"]
				xmlModelUtil := common.NewXmlModelUtil()
				baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
				var capacity string
				if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
					err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
					if err != nil {
						log.Errorf("解析设备台账XML失败: %v", err)
					} else if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
						for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
							if modelXML.Name == "RatedCapacity" {
								capacity = modelXML.Mrid
							}
						}
					}
				}
				if capacity == "" {
					log.Errorf("未查询到%s额定容量", equipment.Name)
					continue
				}
				if !exists || mapSOC == nil {
					log.Errorf("未查询到%sSOC", equipment.Name)
					continue
				}
				// 判断质量码
				quality := mapSOC["quality"]
				if quality == "0" {
					log.Errorf("%sSOC，质量码为0", equipment.Name)
					continue
				}
				value := mapSOC["value"]
				if value == "" {
					log.Errorf("%sSOC，值为空", equipment.Name)
					continue
				}
				if socValue, err := strconv.ParseFloat(value, 64); err == nil {
					if capValue, err := strconv.ParseFloat(capacity, 64); err == nil {
						chargeState += socValue * capValue / 100
					}
				}
			} else if equipmentType == equipment_type_enum.CHARGING.GetEquipmentTypeLabel() {
				// 充电桩
				monitorDataVO.ChargingPower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":ChaW", monitorDataVO.ChargingPower)
				monitorDataVO.ChargingElectricity = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":Chad_Wh", monitorDataVO.ChargingElectricity)
				// 充电桩（上调：额定-功率，下调：0）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":ChaW"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							chargingValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									chargingValue += rp - v
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								chargingValue += rp
							}
						}
					}
				}
			} else if equipmentType == equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel() {
				// 配变
				transformerSupWh = converter.Float64Value(s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Day", &transformerSupWh))
				transformerRevWh = converter.Float64Value(s.getDtDoubleValue(ycMap, DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Day", &transformerRevWh))
				monitorDataVO.ExchangePower = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", monitorDataVO.ExchangePower)
			} else if equipmentType == equipment_type_enum.NORMAL_LOAD.GetEquipmentTypeLabel() {
				// 可控负荷待完善
				monitorDataVO.ControlLoad = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW", monitorDataVO.ControlLoad)
				monitorDataVO.ControlLoadElectricity = s.getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":DWh", monitorDataVO.ControlLoadElectricity)
				// 可调能力 （上调：0，下调：额定-功率）
				mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":TotW"]
				if !exists || mapData == nil {
					if ratedPower != "" {
						if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
							controlLoadValue += rp
						}
					}
				} else {
					// 判断质量码
					_ = mapData["quality"]
					value := mapData["value"]
					// 计算可调能力
					if ratedPower != "" {
						if value != "" {
							if v, err := strconv.ParseFloat(value, 64); err == nil {
								if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
									controlLoadValue += rp - v
								}
							}
						} else {
							if rp, err := strconv.ParseFloat(ratedPower, 64); err == nil {
								controlLoadValue += rp
							}
						}
					}
				}
			}
		}
	}

	// 状态判断和计算逻辑
	// 判断储能工作模式
	if monitorDataVO.StoragePower == nil || *monitorDataVO.StoragePower == 0 {
		monitorDataVO.StorageMode = enums.RunType_FREE.Desc
		monitorDataVO.StorageElectricity = &storageChad
	} else {
		if *monitorDataVO.StoragePower > 0 {
			monitorDataVO.StorageMode = enums.RunType_DISCHARGING.Desc
		} else {
			monitorDataVO.StorageMode = enums.RunType_CHARGING.Desc
		}
		monitorDataVO.StorageElectricity = &storageChad
		monitorDataVO.StorageDownElectricity = &storageDisChad
	}
	// 判断充电桩工作模式
	if monitorDataVO.ChargingPower == nil || *monitorDataVO.ChargingPower == 0 {
		monitorDataVO.ChargingMode = enums.RunType_FREE.Desc
	} else {
		monitorDataVO.ChargingMode = enums.RunType_CHARGING.Desc
	}
	monitorDataVO.ChargeState = &chargeState

	// 设置可调能力范围
	rangeDataVO.PhotovoltaicUp = &photovoltaicValue
	pvDown := 0.0
	rangeDataVO.PhotovoltaicDown = &pvDown
	rangeDataVO.WindUp = &windValue
	windDown := 0.0
	rangeDataVO.WindDown = &windDown
	rangeDataVO.StorageDown = converter.Float64Ptr(-storageValue)
	rangeDataVO.StorageUp = &storageValue
	rangeDataVO.ChargingDown = converter.Float64Ptr(-chargingValue)
	chargingUp := 0.0
	rangeDataVO.ChargingUp = &chargingUp

	sumUp := *rangeDataVO.PhotovoltaicUp + *rangeDataVO.StorageUp + *rangeDataVO.WindUp
	rangeDataVO.SumUp = &sumUp

	sumDown := *rangeDataVO.StorageDown + *rangeDataVO.ChargingDown
	rangeDataVO.SumDown = &sumDown

	biogasDown := 0.0
	rangeDataVO.BiogasDown = &biogasDown
	rangeDataVO.BiogasUp = &biogasValue

	loadDown := -controlLoadValue
	rangeDataVO.LoadDown = &loadDown
	loadUp := 0.0
	rangeDataVO.LoadUp = &loadUp

	monitorDataVO.Range = rangeDataVO

	// 正向下网电量
	monitorDataVO.DownElectricity = &transformerSupWh
	// 反向上网电量
	monitorDataVO.UpElectricity = &transformerRevWh
	// 新能源占比 = 新能源发电 / (新能源发电 + 下网)
	power := 0.0
	if monitorDataVO.PhotovoltaicElectricity != nil {
		power = *monitorDataVO.PhotovoltaicElectricity
	}
	if monitorDataVO.WindElectricity != nil {
		power = power + *monitorDataVO.WindElectricity
	}
	if monitorDataVO.BiogasElectricity != nil {
		power = power + *monitorDataVO.BiogasElectricity
	}

	rate := 0.0
	if transformerSupWh+power > 0 {
		rate = power / (transformerSupWh + power) * 100
	}
	monitorDataVO.Rate = &rate

	// 负荷计算
	transformer := 0.0
	if monitorDataVO.ExchangePower != nil {
		transformer = *monitorDataVO.ExchangePower
	}
	pv := 0.0
	if monitorDataVO.PhotovoltaicActive != nil {
		pv = *monitorDataVO.PhotovoltaicActive
	}
	biogas := 0.0
	if monitorDataVO.BiogasActive != nil {
		biogas = *monitorDataVO.BiogasActive
	}
	storage := 0.0
	if monitorDataVO.StoragePower != nil {
		storage = *monitorDataVO.StoragePower
	}
	wind := 0.0
	if monitorDataVO.WindActive != nil {
		wind = *monitorDataVO.WindActive
	}
	charging := 0.0
	if monitorDataVO.ChargingPower != nil {
		charging = *monitorDataVO.ChargingPower
	}
	controlLoad := 0.0
	if monitorDataVO.ControlLoad != nil {
		controlLoad = *monitorDataVO.ControlLoad
	}

	load := pv + wind + storage - charging + transformer + biogas + controlLoad
	loadPower := 0.0
	if load > 0 {
		loadPower = load
	}
	monitorDataVO.LoadPower = &loadPower

	if load > 0 {
		timeState := chargeState / load
		monitorDataVO.TimeState = &timeState
	}

	loadElectricity := 0.0
	if transformerSupWh+power-transformerRevWh > 0 {
		loadElectricity = transformerSupWh + power - transformerRevWh
	}
	monitorDataVO.LoadElectricity = &loadElectricity

	biogasIncome := 0.0
	if monitorDataVO.BiogasElectricity != nil {
		biogasIncome = *monitorDataVO.BiogasElectricity * 0.3
	}
	monitorDataVO.BiogasIncome = &biogasIncome

	photovoltaicIncome := 0.0
	if monitorDataVO.PhotovoltaicElectricity != nil {
		photovoltaicIncome = *monitorDataVO.PhotovoltaicElectricity * 0.3
	}
	monitorDataVO.PhotovoltaicIncome = &photovoltaicIncome
	return monitorDataVO, nil
}

// GetMonitorHistoryData 查询微网监视功率曲线
func (s *microNetworkService) GetMonitorHistoryData(ctx context.Context, beginTime, endTime, powerAreaMrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	analysisHistoryYcVoList := make([]*dataquery_api.HistoryRecordVo, 0)

	// 验证时间格式
	if !utils.IsLegalDate(beginTime) {
		log.Errorf("开始时间格式不正常,只支持格式为: %s", utils.NORM_DATETIME_PATTERN)
		return analysisHistoryYcVoList, errors.New("开始时间格式不正常")
	}
	if !utils.IsLegalDate(endTime) {
		log.Errorf("结束时间格式不正常,只支持格式为: %s", utils.NORM_DATETIME_PATTERN)
		return analysisHistoryYcVoList, errors.New("结束时间格式不正常")
	}

	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)
	if beginTimeMs > endTimeMs {
		log.Error("开始时间不能大于结束时间")
		return analysisHistoryYcVoList, errors.New("开始时间不能大于结束时间")
	}

	// 查询台区下的光储充等设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	if err := query.Find(&equipmentList).Error; err != nil {
		return analysisHistoryYcVoList, err
	}

	if len(equipmentList) == 0 {
		return analysisHistoryYcVoList, nil
	}

	// 构建mrid列表
	mridList := make([]string, 0)
	for _, equipment := range equipmentList {
		mridList = append(mridList, equipment.Mrid+":TotW")
		// 充电枪
		mridList = append(mridList, equipment.Mrid+":ChaW")
		// 储能
		mridList = append(mridList, equipment.Mrid+":TotW_SE")
	}

	// 查询历史数据
	temp, err := s.dasConfigSrv.DataQueryService().HistoryService().GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return analysisHistoryYcVoList, err
	}

	// 按设备类型分组
	listMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		listMap[converter.Int64Value(equipment.EquipmentType)] = append(listMap[converter.Int64Value(equipment.EquipmentType)], equipment)
	}

	// 处理各种设备类型的数据
	for key, equipmentGroup := range listMap {
		var vo *dataquery_api.HistoryRecordVo
		switch int(key) {
		case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
			vo = s.getVo(temp, equipmentGroup, equipment_type_enum.TRANSFORMER)
		case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
			vo = s.getVo(temp, equipmentGroup, equipment_type_enum.PHOTOVOLTAIC)
		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			vo = s.getVo(temp, equipmentGroup, equipment_type_enum.STORAGE)
		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			vo = s.getVo(temp, equipmentGroup, equipment_type_enum.CHARGING)
		case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
			vo = s.getVo(temp, equipmentGroup, equipment_type_enum.BIOGAS)
		}

		if vo != nil {
			analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
		}
	}

	// 负荷
	loadMrid := []string{powerAreaMrid + ":loadPac"}
	loadList, err := s.dasConfigSrv.DataQueryService().HistoryService().GetHistoryRecordVoList(ctx, loadMrid, beginTime, endTime)
	if err != nil {
		return analysisHistoryYcVoList, err
	}

	for _, vo := range loadList {
		vo.Mrid = string(equipment_type_enum.NORMAL_LOAD) // 设置为负荷类型
		vo.Total = len(vo.Data)
		analysisHistoryYcVoList = append(analysisHistoryYcVoList, vo)
	}

	return analysisHistoryYcVoList, nil
}

// GetNetworkHistoryData 查询微网监视并网点监视曲线
func (s *microNetworkService) GetNetworkHistoryData(ctx context.Context, beginTime, endTime, powerAreaMrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	analysisHistoryYcVoList := make([]*dataquery_api.HistoryRecordVo, 0)

	// 验证时间格式
	if !utils.IsLegalDate(beginTime) {
		log.Errorf("开始时间格式不正常,只支持格式为: %s", utils.NORM_DATETIME_PATTERN)
		return analysisHistoryYcVoList, errors.New("开始时间格式不正常")
	}
	if !utils.IsLegalDate(endTime) {
		log.Errorf("结束时间格式不正常,只支持格式为: %s", utils.NORM_DATETIME_PATTERN)
		return analysisHistoryYcVoList, errors.New("结束时间格式不正常")
	}

	beginTimeMs := utils.DateToDayTimestamp(beginTime)
	endTimeMs := utils.DateToDayTimestamp(endTime)
	if beginTimeMs > endTimeMs {
		log.Error("开始时间不能大于结束时间")
		return analysisHistoryYcVoList, errors.New("开始时间不能大于结束时间")
	}
	// 根据微网所属设备中设置是否聚合体来表示微网下哪个设备代表并网点设备
	// 但是配变和断路器的属性不一样，需要区分 P1 Ua/Uab1 Hz
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ? AND aggregate = ?", powerAreaMrid, 1)

	if err := query.Find(&equipmentList).Error; err != nil {
		return analysisHistoryYcVoList, err
	}

	if len(equipmentList) == 0 {
		return analysisHistoryYcVoList, nil
	}
	// 构建mrid列表
	mridList := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil && *equipment.EquipmentType == 10001 { // 配变
			mridList = append(mridList, equipment.Mrid+":TotW")
			mridList = append(mridList, equipment.Mrid+":LinV_phsAB")
			mridList = append(mridList, equipment.Mrid+":Hz")
		} else { // 断路器等其他设备
			mridList = append(mridList, equipment.Mrid+":P1")
			mridList = append(mridList, equipment.Mrid+":Ua/Uab1")
			mridList = append(mridList, equipment.Mrid+":Hz")
		}
	}
	// 查历史数据
	temp, err := s.dasConfigSrv.DataQueryService().HistoryService().GetHistoryRecordVoList(ctx, mridList, beginTime, endTime)
	if err != nil {
		return analysisHistoryYcVoList, err
	}

	// 替换mrid中的属性名称
	for _, vo := range temp {
		if strings.Contains(vo.Mrid, "P1") {
			vo.Mrid = strings.Replace(vo.Mrid, "P1", ":TotW", -1)
		}
		if strings.Contains(vo.Mrid, "Ua/Uab1") {
			vo.Mrid = strings.Replace(vo.Mrid, "Ua/Uab1", ":LinV_phsAB", -1)
		}
	}

	// 将同一属性的同一时刻数据合并（多个设备的相同属性值相加）
	mergedResult := s.mergeByAttributeAndTime(temp)

	return mergedResult, nil
}

// GetRunData 查询运行信息-配网
func (s *microNetworkService) GetRunData(ctx context.Context, powerAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	monitorDataVO := &dataquery_api.StatisticsDataVO{}

	// 查询微网下关联的设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)
	if err := query.Select("mrid", "equipment_type").Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 查询实时遥信或统计数据
	ycList := make(map[string]bool)
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)

	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[*equipment.EquipmentType] = append(equipmentMap[*equipment.EquipmentType], equipment)
		}
	}

	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			switch int(equipmentType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel(), equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				// 光伏\沼气
				ycList[DT_YC_KEY+equipment.Mrid+":TotW"] = true
			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				// 风电
				ycList[DT_YC_KEY+equipment.Mrid+":TotW"] = true
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				// 储能
				ycList[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = true
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				// 充电桩
				ycList[DT_YC_KEY+equipment.Mrid+":ChaW"] = true
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				// 配变
				ycList[DT_YC_KEY+equipment.Mrid+":TotW"] = true
			}
		}
	}

	// 将ycList的键转换为切片
	ycListSlice := make([]string, 0, len(ycList))
	for key := range ycList {
		ycListSlice = append(ycListSlice, key)
	}

	// 从Redis获取数据
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycListSlice)
	if err != nil {
		return nil, err
	}

	// 计算各自功率、电量，可调能力
	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			switch int(equipmentType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW")
				if ok {
					monitorDataVO.PhotovoltaicPac += value
				}
			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW")
				if ok {
					monitorDataVO.WindPac += value
				}
			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW")
				if ok {
					monitorDataVO.BiogasPac += value
				}
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_SE")
				if ok {
					monitorDataVO.StoragePac += value
				}
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":ChaW")
				if ok {
					monitorDataVO.ChargingPac += value
				}
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW")
				if ok {
					monitorDataVO.TransformerPac += value
				}
			}
		}
	}
	// 负荷计算
	transformer := monitorDataVO.TransformerPac
	pv := monitorDataVO.PhotovoltaicPac

	biogas := monitorDataVO.BiogasPac

	storage := monitorDataVO.StoragePac
	wind := monitorDataVO.WindPac

	charging := monitorDataVO.ChargingPac

	load := pv + wind + storage - charging + transformer + biogas
	loadValue := math.Max(0, load) // 确保负荷不小于0
	monitorDataVO.LoadPac = loadValue
	return monitorDataVO, nil
}

// GetAdjustRange 查询可调能力-配网
func (s *microNetworkService) GetAdjustRange(ctx context.Context, powerAreaMrid string) (*dataquery_api.RangeDataVO, error) {
	rangeDataVO := &dataquery_api.RangeDataVO{}

	// 查询微网下关联的设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	if err := query.Select("mrid", "equipment_type", "ledger_case").Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	// 查询实时遥信或统计数据
	ycList := make(map[string]bool)
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)

	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[*equipment.EquipmentType] = append(equipmentMap[*equipment.EquipmentType], equipment)
		}
	}

	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			switch int(equipmentType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel(),
				equipment_type_enum.BIOGAS.GetEquipmentTypeLabel(),
				equipment_type_enum.WIND.GetEquipmentTypeLabel(),
				equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				// 光伏 风电
				ycList[DT_YC_KEY+equipment.Mrid+":TotW"] = true
			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				// 储能
				ycList[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = true
			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				// 充电桩
				ycList[DT_YC_KEY+equipment.Mrid+":ChaW"] = true
			}
		}
	}

	// 将ycList的键转换为切片
	ycListSlice := make([]string, 0, len(ycList))
	for key := range ycList {
		ycListSlice = append(ycListSlice, key)
	}
	// 从Redis获取数据
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycListSlice)
	if err != nil {
		return nil, err
	}
	// 计算各自功率、电量，可调能力
	photovoltaicValue := 0.0
	storageRatedPower := 0.0
	storageTotWValue := 0.0
	chargingValue := 0.0
	windValue := 0.0
	biogasValue := 0.0

	for equipmentType, temp := range equipmentMap {
		for _, equipment := range temp {
			ratedPower := s.getRatePower(equipment)
			ratedVal, _ := strconv.ParseFloat(ratedPower, 64)

			switch int(equipmentType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				if value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
					photovoltaicValue += ratedVal - value
				} else {
					photovoltaicValue += ratedVal
				}

			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				if value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
					windValue += ratedVal - value
				} else {
					windValue += ratedVal
				}

			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				if value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
					biogasValue += ratedVal - value
				} else {
					biogasValue += ratedVal
				}

			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				// 可调能力（上调：装机容量-功率绝对值，下调：-上调）
				storageRatedPower += ratedVal

				if value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_SE"); ok {
					storageTotWValue += value
				}

			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				// 充电桩（上调：额定-功率，下调：0）
				if value, ok := utils.ParseYcFloatValue(ycMap, DT_YC_KEY+equipment.Mrid+":ChaW"); ok {
					chargingValue += ratedVal - value
				} else {
					chargingValue += ratedVal
				}
			}
		}
	}

	// 计算储能可调节能力
	storageAdjustRange := utils.GetStorageAdjustRange(storageTotWValue, storageRatedPower)

	rangeDataVO.PhotovoltaicUp = &photovoltaicValue
	rangeDataVO.PhotovoltaicDown = &[]float64{0}[0] // Go中不能直接创建浮点数地址，需要先创建变量再取地址
	rangeDataVO.WindUp = &windValue
	rangeDataVO.WindDown = &[]float64{0}[0]
	rangeDataVO.BiogasUp = &biogasValue
	rangeDataVO.BiogasDown = &[]float64{0}[0]
	rangeDataVO.StorageDown = storageAdjustRange.DownValue
	rangeDataVO.StorageUp = storageAdjustRange.UpValue
	rangeDataVO.ChargingDown = &[]float64{-chargingValue}[0]
	rangeDataVO.ChargingUp = &[]float64{0}[0]

	sumUp := *rangeDataVO.PhotovoltaicUp + *rangeDataVO.StorageUp + *rangeDataVO.WindUp
	sumDown := *rangeDataVO.StorageDown + *rangeDataVO.ChargingDown
	rangeDataVO.SumUp = &sumUp
	rangeDataVO.SumDown = &sumDown

	return rangeDataVO, nil
}

// GetBreakerStatus 查询可控断路器状态
func (s *microNetworkService) GetBreakerStatus(ctx context.Context, powerAreaMrid string) (*dataquery_api.YxStatusVO, error) {
	rangeDataVO := &dataquery_api.YxStatusVO{}

	// 查询微网下可控断路器，光储充这些设备一定要关联微网，但是断路器只有一个关联到微网
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ? AND equipment_type = ?", powerAreaMrid, 10007) // 10007 是断路器类型

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 断路器开关位置SwitchPos和遥控点CB_RemoteCtl
	mrids := make([]string, 0)
	for _, equipment := range equipmentList {
		mrids = append(mrids, DT_YX_KEY+equipment.Mrid+":SwitchPos")
	}

	// 查询开关状态
	yxMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, mrids)
	if err != nil {
		return nil, err
	}

	for _, equipment := range equipmentList {
		mapData, exists := yxMap[DT_YX_KEY+equipment.Mrid+":SwitchPos"]
		if exists && mapData != nil {
			rangeDataVO.EquipmentId = equipment.Mrid
			if mrid, ok := mapData["mrid"]; ok {
				rangeDataVO.Mrid = mrid
			}
			if value, ok := mapData["value"]; ok {
				rangeDataVO.Value = value
			}
		}
	}

	return rangeDataVO, nil
}

// GetRealTimeData 查询微网当前实时数据
func (s *microNetworkService) GetRealTimeData(ctx context.Context, powerAreaMrid string) (*dataquery_api.RealTimeDataVO, error) {
	realTimeDataVO := &dataquery_api.RealTimeDataVO{}

	statisticsDataVO, err := s.GetRunData(ctx, powerAreaMrid)
	if err != nil {
		return nil, err
	}

	if statisticsDataVO == nil {
		return realTimeDataVO, nil
	}

	// 将StatisticsDataVO的同名字段复制到RealTimeDataVO（对应Java的BeanUtil.copyProperties）
	realTimeDataVO.PhotovoltaicPac = &statisticsDataVO.PhotovoltaicPac
	realTimeDataVO.WindPac = &statisticsDataVO.WindPac
	realTimeDataVO.StoragePac = &statisticsDataVO.StoragePac
	realTimeDataVO.ChargingPac = &statisticsDataVO.ChargingPac
	realTimeDataVO.LoadPac = &statisticsDataVO.LoadPac
	realTimeDataVO.BiogasPac = &statisticsDataVO.BiogasPac
	realTimeDataVO.TransformerPac = &statisticsDataVO.TransformerPac

	// 查询储能设备，获取SOC及其容量
	photovoltaicVO := &dataquery_api.ChargeTimeVO{}
	// 查询光伏设备（实际上是储能设备，Java代码注释有误）
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)
	query = query.Where("equipment_type = ?", equipment_type_enum.STORAGE.GetEquipmentTypeLabel())
	query = query.Select("mrid", "name", "ledger_case")

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return realTimeDataVO, nil
	}

	ycList := make([]string, 0)
	// 容量
	capacityMap := make(map[string]string)
	xmlModelUtil := common.NewXmlModelUtil()

	for _, equipment := range equipmentList {
		ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":SOC")
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
			if err != nil {
				log.Errorf("解析设备台账XML失败: %v", err)
				continue
			}
			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCapacity" {
						capacityMap[equipment.Mrid] = modelXML.Mrid
					}
				}
			}
		}
	}

	// SOC
	ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return realTimeDataVO, nil
	}

	for _, equipment := range equipmentList {
		capacity := capacityMap[equipment.Mrid]
		if capacity == "" {
			log.Errorf("未查询到%s额定容量", equipment.Name)
			continue
		}

		mapData, exists := ycMap[DT_YC_KEY+equipment.Mrid+":SOC"]
		if !exists || mapData == nil {
			log.Errorf("未查询到%sSOC", equipment.Name)
			continue
		}

		// 判断质量码
		quality, qualityExists := mapData["quality"]
		if qualityExists && quality == "0" {
			log.Errorf("%sSOC，质量码为0", equipment.Name)
			continue
		}

		value, valueExists := mapData["value"]
		if !valueExists || value == "" {
			log.Errorf("%sSOC，值为空", equipment.Name)
			continue
		}

		socValue, _ := strconv.ParseFloat(value, 64)
		capacityValue, _ := strconv.ParseFloat(capacity, 64)
		chargeState := socValue * capacityValue / 100

		if photovoltaicVO.ChargeState == nil {
			photovoltaicVO.ChargeState = &chargeState
		} else {
			*photovoltaicVO.ChargeState += chargeState
		}
	}

	if photovoltaicVO.ChargeState == nil {
		log.Error("查询的微网下计算剩余电量为空")
		return realTimeDataVO, nil
	}

	realTimeDataVO.ChargeState = photovoltaicVO.ChargeState

	if realTimeDataVO.LoadPac != nil && *realTimeDataVO.LoadPac > 0 {
		timeState := *photovoltaicVO.ChargeState / *realTimeDataVO.LoadPac
		realTimeDataVO.TimeState = &timeState
	}

	return realTimeDataVO, nil
}

// GetNetworkDataVo 查询微电网实时数据-彭家沟
func (s *microNetworkService) GetNetworkDataVo(ctx context.Context, powerAreaMrid string) (*dataquery_api.NetworkDataVO, error) {
	networkDataVO := &dataquery_api.NetworkDataVO{}

	statisticsDataVO, err := s.GetRunData(ctx, powerAreaMrid)
	if err != nil {
		return nil, err
	}

	if statisticsDataVO == nil {
		return networkDataVO, nil
	}
	// 将StatisticsDataVO的同名字段复制到NetworkDataVO（对应Java的BeanUtil.copyProperties）
	networkDataVO.PhotovoltaicPac = &statisticsDataVO.PhotovoltaicPac
	networkDataVO.StoragePac = &statisticsDataVO.StoragePac
	networkDataVO.LoadPac = &statisticsDataVO.LoadPac
	networkDataVO.BiogasPac = &statisticsDataVO.BiogasPac
	networkDataVO.TransformerPac = &statisticsDataVO.TransformerPac

	// 查询储能设备，获取SOC及其容量
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)
	query = query.Select("mrid", "equipment_type", "equipment_small_type", "name", "ledger_case")

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		return networkDataVO, nil
	}

	// 按设备类型分组
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[*equipment.EquipmentType] = append(equipmentMap[*equipment.EquipmentType], equipment)
		}
	}

	ycList := make([]string, 0)

	for equipmentType, temp := range equipmentMap {
		switch int(equipmentType) {
		case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
			// 光伏
			ratedCapacity := s.getDataByXml("RatedCapacity", temp)
			networkDataVO.PhotovoltaicRatePac = &ratedCapacity
		case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
			// 沼气
			ratedCapacity := s.getDataByXml("RatedCapacity", temp)
			networkDataVO.BiogasRatePac = &ratedCapacity
		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			// 储能
			ratedCapacity := s.getDataByXml("RatedCapacity", temp)
			networkDataVO.StorageRatePac = &ratedCapacity
		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			// 充电桩
			ratedCapacity := s.getDataByXml("RatedCapacity", temp)
			networkDataVO.LoadMaxPac = &ratedCapacity
		default:
			// SCU可视化APP
			for _, equipment := range temp {
				if equipment.EquipmentSmalltype != nil && int(*equipment.EquipmentSmalltype) == equipment_type_enum.SCU_APP.GetEquipmentTypeLabel() {
					ycList = append(ycList, DT_YC_KEY+equipment.Mrid+":TotSOC_StorageD")
					break
				}
			}
		}
	}

	// SOC
	if len(ycList) > 0 {
		ycMap, err := utils.HPipGetData2Map(ctx, s.redisCli.Client, ycList)
		if err != nil {
			log.Errorf("查询Redis数据失败: %v", err)
		} else {
			for _, key := range ycList {
				value, ok := utils.ParseYcFloatValue(ycMap, key)
				if ok {
					networkDataVO.StorageSoc = &value
					break
				}
			}
		}
	}

	return networkDataVO, nil
}

// GetNetworkEquipment 查询微电网下绑定的设备-彭家沟
func (s *microNetworkService) GetNetworkEquipment(ctx context.Context, powerAreaMrid string, equipmentType, smallType *int) ([]*tbaseequipment.TBaseEquipment, error) {
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)

	if equipmentType != nil {
		query = query.Where("equipment_type = ?", *equipmentType)
	}
	if smallType != nil {
		query = query.Where("equipment_smalltype = ?", *smallType)
	}

	query = query.Select("mrid", "name")

	var equipments []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipments).Error; err != nil {
		return nil, err
	}
	return equipments, nil
}

// GetNetworkPower 查询微电网下的用电成本-彭家沟
func (s *microNetworkService) GetNetworkPower(ctx context.Context, powerAreaMrid string) (*dataquery_api.MicroPowerVO, error) {
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)
	query = query.Select("mrid", "equipment_type", "equipment_small_type", "name")

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 按设备类型分组
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[*equipment.EquipmentType] = append(equipmentMap[*equipment.EquipmentType], equipment)
		}
	}
	microPowerVO := &dataquery_api.MicroPowerVO{
		DayGeneration:                   converter.Float64Ptr(0),
		DayGenerationIncome:             converter.Float64Ptr(0),
		DayUpNetwork:                    converter.Float64Ptr(0),
		DayUpNetworkIncome:              converter.Float64Ptr(0),
		DayBuyNetwork:                   converter.Float64Ptr(0),
		DayBuyNetworkCost:               converter.Float64Ptr(0),
		DayTotalPower:                   converter.Float64Ptr(0),
		DayTotalPowerCost:               converter.Float64Ptr(0),
		DayAveragePower:                 converter.Float64Ptr(0),
		DayPhotovoltaicGeneration:       converter.Float64Ptr(0),
		DayPhotovoltaicCarbonEmission:   converter.Float64Ptr(0),
		DayGasGeneration:                converter.Float64Ptr(0),
		DayGasCarbonEmission:            converter.Float64Ptr(0),
		TotalGasGeneration:              converter.Float64Ptr(0),
		TotalGasCarbonEmission:          converter.Float64Ptr(0),
		TotalPhotovoltaicGeneration:     converter.Float64Ptr(0),
		TotalPhotovoltaicCarbonEmission: converter.Float64Ptr(0),
	}
	nowTime := time.Now().Format("15:04")
	buyPrice := 0.3
	// 查询经济策略
	var economicStrategy teconomicstrategy.TEconomicStrategy
	strategyQuery := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&teconomicstrategy.TEconomicStrategy{})
	strategyQuery = strategyQuery.Where("microgrid_mrid = ? AND start_time <= ? AND end_time > ?", powerAreaMrid, nowTime, nowTime)
	strategyQuery = strategyQuery.Order("id DESC").Limit(1)

	if err := strategyQuery.First(&economicStrategy).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Info("未找到该微网下的策略")
		}
	} else {
		if economicStrategy.ElectricityPrice != nil {
			buyPrice = *economicStrategy.ElectricityPrice
		}
	}
	transformerList := equipmentMap[int64(equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel())]
	solarList := equipmentMap[int64(equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel())]
	biogasList := equipmentMap[int64(equipment_type_enum.BIOGAS.GetEquipmentTypeLabel())]

	s.clcDayBuyNetwork(microPowerVO, transformerList)  // 计算变压器上网电量与下网电量
	s.clcDaySolarGeneration(microPowerVO, solarList)   // 计算光伏日发电量
	s.clcDayBiogasGeneration(microPowerVO, biogasList) // 计算生物发电日发电量

	buyNetworkCost := *microPowerVO.DayBuyNetwork * buyPrice
	microPowerVO.DayBuyNetworkCost = &buyNetworkCost

	totalPower := *microPowerVO.DayGeneration + *microPowerVO.DayTotalPower
	microPowerVO.DayTotalPower = &totalPower

	totalPowerCost := *microPowerVO.DayBuyNetworkCost + *microPowerVO.DayGenerationIncome - *microPowerVO.DayUpNetworkIncome
	microPowerVO.DayTotalPowerCost = &totalPowerCost

	var averagePower float64
	if *microPowerVO.DayTotalPower > 0 {
		averagePower = totalPowerCost / *microPowerVO.DayTotalPower
	} else {
		averagePower = 0
	}
	microPowerVO.DayAveragePower = &averagePower

	return microPowerVO, nil
}

// GetStrategyMonitor 查询策略监视详情
func (s *microNetworkService) GetStrategyMonitor(ctx context.Context, powerAreaMrid string) (*dataquery_api.StrategyMonitorVO, error) {
	var equipmentList []*tbaseequipment.TBaseEquipment
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{})
	query = query.Where("power_area_mrid = ?", powerAreaMrid)
	query = query.Select("mrid", "equipment_type", "equipment_smalltype", "name")

	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	// 按设备类型分组
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentMap[*equipment.EquipmentType] = append(equipmentMap[*equipment.EquipmentType], equipment)
		}
	}

	strategyMonitorVO := &dataquery_api.StrategyMonitorVO{}
	nowTime := time.Now().Format("15:04")

	// 查询经济策略
	var economicStrategy teconomicstrategy.TEconomicStrategy
	strategyQuery := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&teconomicstrategy.TEconomicStrategy{})
	strategyQuery = strategyQuery.Where("microgrid_mrid = ? AND start_time <= ? AND end_time > ?", powerAreaMrid, nowTime, nowTime)
	strategyQuery = strategyQuery.Order("id DESC").Limit(1)

	if err := strategyQuery.First(&economicStrategy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Info("未找到该微网下的策略")
			return strategyMonitorVO, nil
		}
		return nil, err
	}
	startTime := ""
	if economicStrategy.StartTime != nil {
		startTime = *economicStrategy.StartTime
	}
	endTime := ""
	if economicStrategy.EndTime != nil {
		endTime = *economicStrategy.EndTime
	}
	timePeriod := startTime + "-" + endTime
	strategyMonitorVO.StrategyId = economicStrategy.ID
	if economicStrategy.RegulationTarget != nil {
		regulationTargetDesc := enums.GetRegulationTargetDesc(*economicStrategy.RegulationTarget)
		strategyMonitorVO.RegulationTarget = regulationTargetDesc
	}
	strategyMonitorVO.PowerAreaMrid = powerAreaMrid
	strategyMonitorVO.TimePeriod = timePeriod

	// 查询策略详情
	var strategyInfos []*teconomicstrategyinfo.TEconomicStrategyInfo
	infoQuery := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).Model(&teconomicstrategyinfo.TEconomicStrategyInfo{})
	infoQuery = infoQuery.Where("strategy_id = ?", economicStrategy.ID)

	if err := infoQuery.Find(&strategyInfos).Error; err != nil {
		return nil, err
	}

	if len(strategyInfos) == 0 {
		log.Info("未找到该策略下的详情")
		return strategyMonitorVO, nil
	}

	strategyInfoVos := make([]*dataquery_api.EconomicStrategyInfoVo, 0)

	// 获取各类设备
	transformerList := equipmentMap[int64(equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel())]
	solarList := equipmentMap[int64(equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel())]
	biogasList := equipmentMap[int64(equipment_type_enum.BIOGAS.GetEquipmentTypeLabel())]
	storageList := equipmentMap[int64(equipment_type_enum.STORAGE.GetEquipmentTypeLabel())]

	// 计算各类负荷
	s.clcSolarLoad(solarList, strategyMonitorVO)             // 计算光伏负荷
	s.clcStorageLoad(storageList, strategyMonitorVO)         // 计算储能负荷
	s.clcBiomassLoad(biogasList, strategyMonitorVO)          // 计算沼气负荷
	s.clcElectricityLoad(transformerList, strategyMonitorVO) // 计算市电

	for _, economicStrategyInfo := range strategyInfos {
		economicStrategyInfoVo := &dataquery_api.EconomicStrategyInfoVo{}
		economicStrategyInfoVo.Id = economicStrategyInfo.ID
		economicStrategyInfoVo.StrategyId = converter.StringValue(economicStrategyInfo.StrategyID)
		if economicStrategyInfo.RegulationResource != nil {
			regulationResourceDesc := enums.GetRegulationResourceDesc(*economicStrategyInfo.RegulationResource)
			economicStrategyInfoVo.RegulationResource = regulationResourceDesc
		}
		if economicStrategyInfo.TargetStatus != nil {
			targetStatusDesc := enums.GetTargetStatusDesc(*economicStrategyInfo.TargetStatus)
			economicStrategyInfoVo.TargetStatus = targetStatusDesc
		}
		if economicStrategyInfo.Priority != nil {
			priorityLabel := enums.GetPriorityLabel(int(*economicStrategyInfo.Priority))
			economicStrategyInfoVo.Priority = priorityLabel
		}

		if economicStrategyInfo.RegulationResource != nil && *economicStrategyInfo.RegulationResource == enums.REGULATION_RESOURCE_PHOTOVOLTAIC.Code {
			if strategyMonitorVO.PhotovoltaicTotal != nil {
				economicStrategyInfoVo.ActualPower = strategyMonitorVO.PhotovoltaicTotal
			}
			actualStatus := enums.TARGET_STATUS_DISCHARGE.Desc
			economicStrategyInfoVo.ActualStatus = actualStatus
		} else if economicStrategyInfo.RegulationResource != nil && *economicStrategyInfo.RegulationResource == enums.REGULATION_RESOURCE_STORAGE.Code {
			if strategyMonitorVO.StorageTotal != nil {
				economicStrategyInfoVo.ActualPower = strategyMonitorVO.StorageTotal
			}
			if strategyMonitorVO.StorageTotal != nil && *strategyMonitorVO.StorageTotal >= 0 {
				// 储能大于等于0充电
				actualStatus := enums.TARGET_STATUS_CHARGE.Desc
				economicStrategyInfoVo.ActualStatus = actualStatus
			} else {
				actualStatus := enums.TARGET_STATUS_DISCHARGE.Desc
				economicStrategyInfoVo.ActualStatus = actualStatus
			}
		} else if economicStrategyInfo.RegulationResource != nil && *economicStrategyInfo.RegulationResource == enums.REGULATION_RESOURCE_BIOMASS.Code {
			if strategyMonitorVO.BiomassTotal != nil {
				economicStrategyInfoVo.ActualPower = strategyMonitorVO.BiomassTotal
			}
			actualStatus := enums.TARGET_STATUS_DISCHARGE.Desc
			economicStrategyInfoVo.ActualStatus = actualStatus
		} else if economicStrategyInfo.RegulationResource != nil && *economicStrategyInfo.RegulationResource == enums.REGULATION_RESOURCE_ELECTRICITY.Code {
			var transformerPower float64
			if strategyMonitorVO.TransformerPower != nil && *strategyMonitorVO.TransformerPower > 0 {
				transformerPower = *strategyMonitorVO.TransformerPower
			} else {
				transformerPower = 0
			}
			economicStrategyInfoVo.ActualPower = &transformerPower
			actualStatus := enums.TARGET_STATUS_DISCHARGE.Desc
			economicStrategyInfoVo.ActualStatus = actualStatus
		}

		strategyInfoVos = append(strategyInfoVos, economicStrategyInfoVo)
	}

	s.clcRealTimeLoad(strategyMonitorVO) // 计算实时负荷
	strategyMonitorVO.EconomicStrategyInfoVos = strategyInfoVos

	return strategyMonitorVO, nil
}

// NewMicroNetworkService 创建微网服务实例
func NewMicroNetworkService(dasConfigSrv srv_interface.Service) srv_interface.MicroNetworkService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &microNetworkService{
		dasConfigSrv: dasConfigSrv,
		redisCli:     redisCli,
	}
}

// getVo 根据设备类型和历史数据聚合VO
func (s *microNetworkService) getVo(temp []*dataquery_api.HistoryRecordVo, equipmentGroup []*tbaseequipment.TBaseEquipment, equipmentType equipment_type_enum.EquipmentTypeEnum) *dataquery_api.HistoryRecordVo {
	ycVo := &dataquery_api.HistoryRecordVo{
		Mrid: string(equipmentType),
	}

	data := make([]*dataquery_api.HistoryRecordData, 0)
	identify := ":TotW"

	if equipmentType == equipment_type_enum.STORAGE {
		identify = ":TotW_SE"
	} else if equipmentType == equipment_type_enum.CHARGING {
		identify = ":ChaW"
	}

	for _, vo := range temp {
		for _, equipment := range equipmentGroup {
			if strings.Contains(vo.Mrid, equipment.Mrid+identify) {
				data = append(data, vo.Data...)
			}
		}
	}

	// 合并数据
	dataList := s.merge(data)

	// 按时间排序
	sort.Slice(dataList, func(i, j int) bool {
		return dataList[i].Time < dataList[j].Time
	})

	ycVo.Data = dataList
	ycVo.Total = len(dataList)

	return ycVo
}

// merge 合并历史记录数据，相同时间的数据进行合并，值相加
func (s *microNetworkService) merge(data []*dataquery_api.HistoryRecordData) []*dataquery_api.HistoryRecordData {
	// 使用map按时间字符串进行分组和合并
	timeMap := make(map[string]*dataquery_api.HistoryRecordData)

	for _, record := range data {
		if existingRecord, exists := timeMap[record.TimeStr]; exists {
			// 如果存在相同时间的数据，将值相加
			if existingRecord.Value != 0 && record.Value != 0 {
				sum := existingRecord.Value + record.Value
				existingRecord.Value = sum
			} else if existingRecord.Value != 0 {
				// 如果新记录的值为nil，保持现有值
			} else if record.Value != 0 {
				// 如果现有记录的值为nil，使用新记录的值
				existingRecord.Value = record.Value
			}
		} else {
			// 如果不存在相同时间的数据，直接添加到map中
			timeMap[record.TimeStr] = record
		}
	}

	// 将map中的值转换为切片返回
	result := make([]*dataquery_api.HistoryRecordData, 0, len(timeMap))
	for _, record := range timeMap {
		result = append(result, record)
	}

	return result
}

// mergeByAttributeAndTime 将同一属性的同一时刻数据合并（多个设备的相同属性值相加）
// 例如：设备A的:TotW和设备B的:TotW在同一时刻的数据相加合并
func (s *microNetworkService) mergeByAttributeAndTime(list []*dataquery_api.HistoryRecordVo) []*dataquery_api.HistoryRecordVo {
	if len(list) == 0 {
		return []*dataquery_api.HistoryRecordVo{}
	}

	// 提取属性（如 :TotW, :LinV_phsAB, :Hz）
	groupByAttribute := make(map[string][]*dataquery_api.HistoryRecordVo)
	for _, vo := range list {
		mrid := vo.Mrid
		// 提取属性部分（从最后一个冒号开始）
		lastColonIndex := strings.LastIndex(mrid, ":")
		attribute := mrid
		if lastColonIndex >= 0 {
			attribute = mrid[lastColonIndex:]
		}

		groupByAttribute[attribute] = append(groupByAttribute[attribute], vo)
	}

	result := make([]*dataquery_api.HistoryRecordVo, 0)
	for attribute, voList := range groupByAttribute {
		// 合并同一属性的所有数据
		allData := make([]*dataquery_api.HistoryRecordData, 0)
		for _, vo := range voList {
			if vo.Data != nil && len(vo.Data) > 0 {
				allData = append(allData, vo.Data...)
			}
		}

		// 按时间合并数据（同一时刻的数值相加）
		mergedData := s.merge(allData)

		// 按时间字符串排序
		sort.Slice(mergedData, func(i, j int) bool {
			return mergedData[i].TimeStr < mergedData[j].TimeStr
		})

		// 创建合并后的HistoryRecordVo
		mergedVo := &dataquery_api.HistoryRecordVo{
			Mrid:  attribute,
			Data:  mergedData,
			Total: len(mergedData),
		}

		result = append(result, mergedVo)
	}

	return result
}

// getRatePower 获取设备的额定功率
func (s *microNetworkService) getRatePower(equipment *tbaseequipment.TBaseEquipment) string {
	// 台账，额定功率
	if equipment.LedgerCase == nil || *equipment.LedgerCase == "" {
		return ""
	}

	xmlModelUtil := common.NewXmlModelUtil()
	baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
	err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
	if err != nil {
		log.Errorf("解析设备台账XML失败: %v", err)
		return ""
	}

	if baseEquipmentSmalltypeDto.ObjectModelLedger == nil {
		return ""
	}

	for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedPower" {
			return modelXML.Mrid
		}
	}

	return ""
}
func (s *microNetworkService) clcSolarLoad(solarList []*tbaseequipment.TBaseEquipment, strategyMonitorVO *dataquery_api.StrategyMonitorVO) {
	if len(solarList) == 0 {
		log.Info("微网下没有找到光伏")
		return
	}

	solarLoad := 0.0
	keys := make([]string, 0)
	for _, equipment := range solarList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":TotW")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range solarList {
		if totW, ok := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
			solarLoad += totW
		}
	}

	strategyMonitorVO.PhotovoltaicTotal = &solarLoad
}

func (s *microNetworkService) clcStorageLoad(storageList []*tbaseequipment.TBaseEquipment, strategyMonitorVO *dataquery_api.StrategyMonitorVO) {
	if len(storageList) == 0 {
		log.Info("微网下没有找到储能")
		return
	}

	storageLoad := 0.0
	keys := make([]string, 0)
	for _, equipment := range storageList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":TotW_SE")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range storageList {
		if totW, ok := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":TotW_SE"); ok {
			storageLoad += totW
		}
	}

	strategyMonitorVO.StorageTotal = &storageLoad
}
func (s *microNetworkService) clcBiomassLoad(biogasList []*tbaseequipment.TBaseEquipment, strategyMonitorVO *dataquery_api.StrategyMonitorVO) {
	if len(biogasList) == 0 {
		log.Info("微网下没有找到沼气设备")
		return
	}

	biomassLoad := 0.0
	keys := make([]string, 0)
	for _, equipment := range biogasList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":TotW")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range biogasList {
		if totW, ok := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
			biomassLoad += totW
		}
	}

	strategyMonitorVO.BiomassTotal = &biomassLoad
}

func (s *microNetworkService) clcElectricityLoad(transformerList []*tbaseequipment.TBaseEquipment, strategyMonitorVO *dataquery_api.StrategyMonitorVO) {
	if len(transformerList) == 0 {
		log.Info("微网下没有找到变压器")
		return
	}

	electricityLoad := 0.0
	keys := make([]string, 0)
	for _, equipment := range transformerList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":TotW")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range transformerList {
		if totW, ok := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":TotW"); ok {
			electricityLoad += totW
		}
	}
	strategyMonitorVO.TransformerPower = &electricityLoad
}
func (s *microNetworkService) clcRealTimeLoad(strategyMonitorVO *dataquery_api.StrategyMonitorVO) {
	var transformerLoad float64
	if strategyMonitorVO.TransformerPower != nil {
		transformerLoad = *strategyMonitorVO.TransformerPower
	}

	var photovoltaicTotal float64
	if strategyMonitorVO.PhotovoltaicTotal != nil {
		photovoltaicTotal = *strategyMonitorVO.PhotovoltaicTotal
	}

	var storageTotal float64
	if strategyMonitorVO.StorageTotal != nil {
		storageTotal = *strategyMonitorVO.StorageTotal
	}

	var biomassTotal float64
	if strategyMonitorVO.BiomassTotal != nil {
		biomassTotal = *strategyMonitorVO.BiomassTotal
	}

	realTimeLoad := transformerLoad + photovoltaicTotal - storageTotal + biomassTotal
	strategyMonitorVO.RealTimeLoad = &realTimeLoad
}
func (s *microNetworkService) clcDayBuyNetwork(microPowerVO *dataquery_api.MicroPowerVO, transformerList []*tbaseequipment.TBaseEquipment) {
	if len(transformerList) == 0 {
		log.Info("微网下没有找到变压器")
		return
	}

	dayBuyNetwork := 0.0
	dayUpNetwork := 0.0
	keys := make([]string, 0)

	for _, equipment := range transformerList {
		keys = append(keys, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Old") // 正向
		keys = append(keys, DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Old") // 反向
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":SupWh")
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":RevWh")
		mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
		if err != nil {
			log.Errorf("查询Redis数据失败: %v", err)
			return
		}

		for _, equipment := range transformerList {
			yesterdayBuyNetwork, _ := utils.ParseYcFloatValue(mapValue, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Old")
			dayBuyNetworkNow, _ := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":SupWh")
			yesterdayUpNetworkNow, _ := utils.ParseYcFloatValue(mapValue, DT_STATISTICS_KEY+equipment.Mrid+":RevWh_Old")
			dayUpNetworkNow, _ := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":RevWh")
			dayBuyNetwork += (dayBuyNetworkNow - yesterdayBuyNetwork)
			dayUpNetwork += (dayUpNetworkNow - yesterdayUpNetworkNow)
		}

		microPowerVO.DayBuyNetwork = &dayBuyNetwork
		buyNetworkCost := dayBuyNetwork * 0.3
		microPowerVO.DayBuyNetworkCost = &buyNetworkCost
		microPowerVO.DayUpNetwork = &dayUpNetwork
		upNetworkIncome := dayUpNetwork * 0.3
		microPowerVO.DayUpNetworkIncome = &upNetworkIncome
		totalPower := dayBuyNetwork - dayUpNetwork
		microPowerVO.DayTotalPower = &totalPower
	}
}
func (s *microNetworkService) clcDaySolarGeneration(microPowerVO *dataquery_api.MicroPowerVO, solarList []*tbaseequipment.TBaseEquipment) {
	if len(solarList) == 0 {
		log.Info("微网下没有找到光伏设备")
		return
	}

	dayGeneration := 0.0
	totalPhotovoltaicGeneration := 0.0
	keys := make([]string, 0)

	for _, equipment := range solarList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":DWh")
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":TotWh")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range solarList {
		v1, _ := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":DWh")
		dayGeneration += v1
		v2, _ := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":TotWh")
		totalPhotovoltaicGeneration += v2
	}

	microPowerVO.DayGeneration = &dayGeneration
	microPowerVO.DayPhotovoltaicGeneration = &dayGeneration
	generationIncome := dayGeneration * 0.3
	microPowerVO.DayGenerationIncome = &generationIncome
	carbonEmission := dayGeneration * 0.997
	microPowerVO.DayPhotovoltaicCarbonEmission = &carbonEmission
	microPowerVO.TotalPhotovoltaicGeneration = &totalPhotovoltaicGeneration
	totalCarbonEmission := totalPhotovoltaicGeneration * 0.997
	microPowerVO.TotalPhotovoltaicCarbonEmission = &totalCarbonEmission
}
func (s *microNetworkService) clcDayBiogasGeneration(microPowerVO *dataquery_api.MicroPowerVO, biogasList []*tbaseequipment.TBaseEquipment) {
	if len(biogasList) == 0 {
		log.Info("微网下没有找到生物发电")
		return
	}

	dayGeneration := 0.0
	if microPowerVO.DayGeneration != nil {
		dayGeneration = *microPowerVO.DayGeneration
	}
	dayGasGeneration := 0.0
	totalGasGeneration := 0.0
	keys := make([]string, 0)

	for _, equipment := range biogasList {
		keys = append(keys, DT_YC_KEY+equipment.Mrid+":SupWh_Tm")
		keys = append(keys, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Old")
	}

	mapValue, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询Redis数据失败: %v", err)
		return
	}

	for _, equipment := range biogasList {
		yesterdayGeneration, _ := utils.ParseYcFloatValue(mapValue, DT_STATISTICS_KEY+equipment.Mrid+":SupWh_Tm_Old")
		dayGenerationNow, _ := utils.ParseYcFloatValue(mapValue, DT_YC_KEY+equipment.Mrid+":SupWh_Tm")
		dayGeneration += dayGenerationNow - yesterdayGeneration
		dayGasGeneration += dayGenerationNow - yesterdayGeneration
		totalGasGeneration += dayGenerationNow
	}

	microPowerVO.DayGeneration = &dayGeneration
	microPowerVO.TotalGasGeneration = &totalGasGeneration
	microPowerVO.DayGasGeneration = &dayGasGeneration
	generationIncome := dayGeneration * 0.3
	microPowerVO.DayGenerationIncome = &generationIncome
	gasCarbonEmission := dayGasGeneration * 6.6
	microPowerVO.DayGasCarbonEmission = &gasCarbonEmission
	totalGasCarbonEmission := totalGasGeneration * 6.6
	microPowerVO.TotalGasCarbonEmission = &totalGasCarbonEmission
}
func (s *microNetworkService) getDataByXml(key string, equipmentList []*tbaseequipment.TBaseEquipment) float64 {
	result := 0.0
	xmlModelUtil := common.NewXmlModelUtil()

	for _, equipment := range equipmentList {
		if equipment.LedgerCase != nil && *equipment.LedgerCase != "" {
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
			if err != nil {
				log.Errorf("解析设备台账XML失败: %v", err)
				continue
			}

			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == key && modelXML.Mrid != "" {
						if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
							result += val
						}
					}
				}
			}
		}
	}

	return result
}

// getDtDoubleValue 查询实时数据Double
func (s *microNetworkService) getDtDoubleValue(dtMap map[string]map[string]string, key string, result *float64) *float64 {
	mapTotWh, exists := dtMap[key]
	if !exists || mapTotWh == nil {
		return result
	}

	valueStr, valueExists := mapTotWh["value"]
	if !valueExists || valueStr == "" {
		return result
	}

	quality, qualityExists := mapTotWh["quality"]
	if qualityExists && quality == "1" {
		if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			if result == nil {
				return &value
			}
			sum := *result + value
			return &sum
		}
	}

	return result
}
