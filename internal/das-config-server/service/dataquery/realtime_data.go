package dataquery

import (
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

type realtimeDataQueryService struct {
	dasConfigSrv srv_interface.Service
	dataQuerySrv srv_interface.DataQueryService
	redisCli     *redis.Redis
}

func newRealTimDataQueryService(srv srv_interface.Service) srv_interface.RealtimeDataQueryService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &realtimeDataQueryService{
		dasConfigSrv: srv,
		dataQuerySrv: srv.DataQueryService(),
		redisCli:     redisCli,
	}
}
func (r *realtimeDataQueryService) GetRealTimeData(ctx context.Context, typeParam string, mridList string) (interface{}, error) {
	redisPrefixKey := getRedisPrefixKeyByType(typeParam)
	if redisPrefixKey == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "%s", "非法类型参数")
	}
	redisKeys := make([]string, 0)
	mRIDs := strings.Split(mridList, ",")
	for _, mRID := range mRIDs {
		redisKeys = append(redisKeys, redisPrefixKey+mRID)
	}
	dataMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, redisKeys)
	if err != nil {
		return nil, err
	}
	// 将数据转换为RealTimeData结构
	realTimeDataList := make([]interface{}, 0, len(dataMap))
	for _, value := range dataMap {
		if value == nil {
			continue
		}
		// 将map转换为JSON再转回对象（对应Java的JSON.toJSONString和parseObject）
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			continue
		}

		var dataObj interface{}
		if err := json.Unmarshal(jsonBytes, &dataObj); err != nil {
			continue
		}

		realTimeDataList = append(realTimeDataList, dataObj)
	}

	// 构建响应
	realTimeData := &dataquery_api.RealTimeData{
		// 删除后缀:
		Code: strings.TrimSuffix(redisPrefixKey, ":"),

		Total: len(realTimeDataList),
		Data:  realTimeDataList,
	}

	return realTimeData, nil
}
func (r *realtimeDataQueryService) GetDtYxPage(ctx context.Context, dto *dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, int, error) {
	var typeList []string
	if dto.Types != "" {
		typeList = strings.Split(dto.Types, ",")
	}
	var equipmentMrids []string
	if dto.EquipmentMrids != "" {
		equipmentMrids = strings.Split(dto.EquipmentMrids, ",")
	}

	list, total, err := r.dasConfigSrv.Store().ScadaYxRepository().Page2(ctx, dto.Page, dto.Rows, dto.StationMrid, equipmentMrids, typeList, dto.Keyword, dto.SourceType)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return make([]*dataquery_api.YxPageVo, 0), 0, nil
	}

	ids := make([]string, 0, len(list))
	for _, vo := range list {
		ids = append(ids, DT_YX_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	yxGlossaryMap, err := r.getYxGlossaryMap(ctx)
	if err != nil {
		return nil, 0, err
	}

	for _, item := range list {
		redisKey := DT_YX_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			if valueStr, ok := data["value"]; ok {
				item.DtValue = valueStr
			}
			if quality, ok := data["quality"]; ok {
				item.DtQuality = quality
			}
			if timestamp, ok := data["time_stamp"]; ok {
				item.UpdateTime = timestamp
			}

			var value *int
			if item.DtValue != "" {
				if v, err := strconv.Atoi(item.DtValue); err == nil {
					value = &v
				}
			}

			key := fmt.Sprintf("%d:%v", item.Type, value)
			if glossaryName, ok := yxGlossaryMap[key]; ok {
				item.GlossaryName = glossaryName
			}
		}
	}
	return list, total, nil
}
func (r *realtimeDataQueryService) GetDtYx(ctx context.Context, dto *dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error) {

	var typeList []string
	if dto.Types != "" {
		typeList = strings.Split(dto.Types, ",")
	}
	var equipmentMrids []string
	if dto.EquipmentMrids != "" {
		equipmentMrids = strings.Split(dto.EquipmentMrids, ",")
	}

	list, err := r.dasConfigSrv.Store().ScadaYxRepository().List2(ctx, dto.StationMrid, equipmentMrids, typeList, dto.Keyword, dto.SourceType)
	if err != nil {
		return nil, err
	}

	if len(list) == 0 {
		return make([]*dataquery_api.YxPageVo, 0), nil
	}

	ids := make([]string, 0, len(list))
	for _, vo := range list {
		ids = append(ids, DT_YX_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, err
	}

	yxGlossaryMap, err := r.getYxGlossaryMap(ctx)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		redisKey := DT_YX_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			if valueStr, ok := data["value"]; ok {
				item.DtValue = valueStr
			}
			if quality, ok := data["quality"]; ok {
				item.DtQuality = quality
			}
			if timestamp, ok := data["time_stamp"]; ok {
				item.UpdateTime = timestamp
			}

			var value *int
			if item.DtValue != "" {
				if v, err := strconv.Atoi(item.DtValue); err == nil {
					value = &v
				}
			}

			key := fmt.Sprintf("%d:%v", item.Type, value)
			if glossaryName, ok := yxGlossaryMap[key]; ok {
				item.GlossaryName = glossaryName
			}
		}
	}
	return list, nil
}
func (r *realtimeDataQueryService) GetDtCalcPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, evalTypes string, keyword string) ([]*dataquery_api.CalcPageVO, int, error) {
	var evalTypeList []int32
	if evalTypes != "" {
		evalTypesArr := strings.Split(evalTypes, ",")
		for _, et := range evalTypesArr {
			if val, err := strconv.ParseInt(et, 10, 32); err == nil {
				evalTypeList = append(evalTypeList, int32(val))
			}
		}
	}

	var equipmentMridList []string
	if equipmentMrids != "" {
		equipmentMridList = strings.Split(equipmentMrids, ",")
	}

	calcPageVos, total, err := r.dasConfigSrv.Store().CalculationRepository().Page2(ctx, converter.Int64Ptr(int64(page)), converter.Int64Ptr(int64(rows)), keyword, stationMrid, equipmentMridList, evalTypeList)
	if err != nil {
		return nil, 0, err
	}

	if len(calcPageVos) == 0 {
		return make([]*dataquery_api.CalcPageVO, 0), 0, nil
	}

	ids := make([]string, 0, len(calcPageVos))
	for _, vo := range calcPageVos {
		ids = append(ids, DT_CALC_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	for _, item := range calcPageVos {
		redisKey := DT_CALC_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			if valueStr, ok := data["value"]; ok {
				item.DtValue = valueStr
			}
			if quality, ok := data["quality"]; ok {
				item.DtQuality = quality
			}
		}
	}

	return calcPageVos, total, nil
}

func (r *realtimeDataQueryService) GetStatisticsData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetStatisticDataPlus(ctx context.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetRangeData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error) {
	rangeDataVO := &dataquery_api.RangeDataVO{}
	//查馈线类型
	var baseFeeder *tbasefeeder.TBaseFeeder
	if feederMrid != "" {
		var err error
		baseFeeder, err = r.dasConfigSrv.FeederService().GetFeeder(&gin.Context{}, feederMrid)
		if err != nil {
			return nil, err
		}
		if baseFeeder == nil {
			return rangeDataVO, nil
		}
	}
	//设备台账信息
	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IS NOT NULL").
		Where("equipment_type != ?", equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel())

	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if feederMrid != "" {
		if baseFeeder.Type == 100012 {
			query = query.Where("power_grid_unit_mrid = ?", feederMrid)
		} else {
			query = query.Where("feeder_mrid = ?", feederMrid)
		}
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}

	equipmentTypes := []int{
		equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel(),
		equipment_type_enum.NORMAL_LOAD.GetEquipmentTypeLabel(),
		equipment_type_enum.BREAKER.GetEquipmentTypeLabel(),
		equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel(),
		equipment_type_enum.BIOGAS.GetEquipmentTypeLabel(),
		equipment_type_enum.STORAGE.GetEquipmentTypeLabel(),
		equipment_type_enum.CHARGING.GetEquipmentTypeLabel(),
		equipment_type_enum.QYCOMMBOARD.GetEquipmentTypeLabel(),
		equipment_type_enum.WIND.GetEquipmentTypeLabel(),
		equipment_type_enum.SCU_APP.GetEquipmentTypeLabel(),
		equipment_type_enum.HVDC_FLEXANA.GetEquipmentTypeLabel(),
	}
	query = query.Where("equipment_type IN ?", equipmentTypes)

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	ycKeys := make(map[string]struct{})
	for _, equipment := range equipmentList {
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":ChaW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = struct{}{}
	}

	ycKeyList := make([]string, 0, len(ycKeys))
	for key := range ycKeys {
		ycKeyList = append(ycKeyList, key)
	}

	ycMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ycKeyList)
	if err != nil {
		return nil, err
	}

	equipmentByType := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.EquipmentType != nil {
			equipmentByType[*equipment.EquipmentType] = append(equipmentByType[*equipment.EquipmentType], equipment)
		}
	}
	xmlUtil := common.NewXmlModelUtil()
	for equipType, equipments := range equipmentByType {
		switch int(equipType) {
		// 光伏（上调：0，下调：额定-功率）
		case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":TotW"
				if value := parseYcFloatValue(ycMap, keyValue); value != nil {
					power += *value
				}
			}
			rangeDO := utils.GetPvAdjustRange(power, rated)
			rangeDataVO.PhotovoltaicUp = rangeDO.UpValue
			rangeDataVO.PhotovoltaicDown = rangeDO.DownValue
			rangeDataVO.Photovoltaic = power
			rangeDataVO.PhotovoltaicRated = rated

		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_SE"
				if value := parseYcFloatValue(ycMap, keyValue); value != nil {
					power += *value
				}
			}
			rangeDO := utils.GetStorageAdjustRange(power, rated)
			rangeDataVO.StorageUp = rangeDO.UpValue
			rangeDataVO.StorageDown = rangeDO.DownValue
			rangeDataVO.Storage = power
			rangeDataVO.StorageRated = rated

		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":ChaW"
				if value := parseYcFloatValue(ycMap, keyValue); value != nil {
					power += *value
				}
			}
			rangeDO := utils.GetChargingPileAdjustRange(power, rated)
			rangeDataVO.ChargingUp = rangeDO.UpValue
			rangeDataVO.ChargingDown = rangeDO.DownValue
			rangeDataVO.Charging = power
		}
	}
	return rangeDataVO, nil
}

func (r *realtimeDataQueryService) GetRangeDataList(ctx context.Context, radioAreaMrids []string) ([]*dataquery_api.RangeDataVO, error) {
	if len(radioAreaMrids) == 0 {
		return []*dataquery_api.RangeDataVO{}, nil
	}
	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IS NOT NULL").
		Select("mrid", "radio_area_mrid", "equipment_type", "ledger_case")
	query = query.Where("radio_area_mrid IN ?", radioAreaMrids)
	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	ycKeys := make(map[string]struct{})
	for _, equipment := range equipmentList {
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":ChaW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = struct{}{}
	}
	ycKeyList := make([]string, 0, len(ycKeys))
	for key := range ycKeys {
		ycKeyList = append(ycKeyList, key)
	}
	ycMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ycKeyList)
	if err != nil {
		return nil, err
	}
	equipmentByRadioArea := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil && *equipment.RadioAreaMrid != "" {
			equipmentByRadioArea[*equipment.RadioAreaMrid] = append(equipmentByRadioArea[*equipment.RadioAreaMrid], equipment)
		}
	}
	xmlUtil := common.NewXmlModelUtil()
	res := make([]*dataquery_api.RangeDataVO, 0, len(radioAreaMrids))

	for _, radioAreaMrid := range radioAreaMrids {
		rangeDataVO := &dataquery_api.RangeDataVO{
			RadioAreaMrid: radioAreaMrid,
		}

		equipments, exists := equipmentByRadioArea[radioAreaMrid]
		if !exists || len(equipments) == 0 {
			res = append(res, rangeDataVO)
			continue
		}

		equipmentByType := make(map[int64][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range equipments {
			if equipment.EquipmentType != nil {
				equipmentByType[*equipment.EquipmentType] = append(equipmentByType[*equipment.EquipmentType], equipment)
			}
		}

		for equipType, equipList := range equipmentByType {
			switch int(equipType) {
			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":TotW"
					if value := parseYcFloatValue(ycMap, keyValue); value != nil {
						power += *value
					}
				}
				rangeDO := utils.GetPvAdjustRange(power, rated)
				rangeDataVO.PhotovoltaicUp = rangeDO.UpValue
				rangeDataVO.PhotovoltaicDown = rangeDO.DownValue
				rangeDataVO.Photovoltaic = power

			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_SE"
					if value := parseYcFloatValue(ycMap, keyValue); value != nil {
						power += *value
					}
				}
				rangeDO := utils.GetStorageAdjustRange(power, rated)
				rangeDataVO.StorageUp = rangeDO.UpValue
				rangeDataVO.StorageDown = rangeDO.DownValue
				rangeDataVO.Storage = power

			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":ChaW"
					if value := parseYcFloatValue(ycMap, keyValue); value != nil {
						power += *value
					}
				}
				rangeDO := utils.GetChargingPileAdjustRange(power, rated)
				rangeDataVO.ChargingUp = rangeDO.UpValue
				rangeDataVO.ChargingDown = rangeDO.DownValue
				rangeDataVO.Charging = power
			}
		}

		res = append(res, rangeDataVO)
	}

	return res, nil
}

func (r *realtimeDataQueryService) GetRadioAreaByType(ctx context.Context, dto *dataquery_api.RadioAreaDTO) ([]*dataquery_api.RadioAreaAndTransformerVO, error) {
	feeder, err := r.dasConfigSrv.FeederService().GetFeeder(&gin.Context{}, dto.FeederMrid)
	if err != nil {
		return nil, err
	}
	if feeder == nil {
		return []*dataquery_api.RadioAreaAndTransformerVO{}, nil
	}
	if dto.FeederMrid == "" {
		return []*dataquery_api.RadioAreaAndTransformerVO{}, nil
	}

	if len(dto.Types) == 0 {
		return []*dataquery_api.RadioAreaAndTransformerVO{}, nil
	}
	// 是否是特殊类型;类型是：LineModel-MockBalance
	isSpecialType := feeder.Type == 100012

	equipmentTypes := make([]int, 0, len(dto.Types))
	for _, equipType := range dto.Types {
		if label := equipType.GetEquipmentTypeLabel(); label > 0 {
			equipmentTypes = append(equipmentTypes, label)
		}
	}
	if len(equipmentTypes) == 0 {
		return []*dataquery_api.RadioAreaAndTransformerVO{}, nil
	}

	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("radio_area_mrid IS NOT NULL")

	if isSpecialType {
		query = query.Where("area_mrid = ?", dto.FeederMrid)
	} else {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	query = query.Where("equipment_type IN ?", equipmentTypes)
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	radioAreaAndTransformerMap := make(map[string]*dataquery_api.RadioAreaAndTransformerVO)
	radioAreaMridOrder := make([]string, 0)

	// 台区id -> 变电站列表
	for _, equip := range equipmentList {
		if equip.RadioAreaMrid == nil || *equip.RadioAreaMrid == "" {
			continue
		}

		if _, exists := radioAreaAndTransformerMap[*equip.RadioAreaMrid]; exists {
			continue
		}

		radioAreaAndTransformerMap[*equip.RadioAreaMrid] = &dataquery_api.RadioAreaAndTransformerVO{
			RadioAreaMrid:  *equip.RadioAreaMrid,
			TransformerIds: make([]string, 0),
		}
	}

	if len(radioAreaAndTransformerMap) == 0 {
		return []*dataquery_api.RadioAreaAndTransformerVO{}, nil
	}

	radioAreaMrids := make([]string, 0, len(radioAreaAndTransformerMap))
	for mrid := range radioAreaAndTransformerMap {
		radioAreaMrids = append(radioAreaMrids, mrid)
	}
	// 以下查台区下的变电站
	transformerQuery := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()).
		Where("radio_area_mrid IN ?", radioAreaMrids)

	if isSpecialType {
		transformerQuery = transformerQuery.Where("area_mrid = ?", dto.FeederMrid)
	} else {
		transformerQuery = transformerQuery.Where("feeder_mrid = ?", dto.FeederMrid)
	}

	var transformers []*tbaseequipment.TBaseEquipment
	if err := transformerQuery.Find(&transformers).Error; err != nil {
		return nil, err
	}

	transformerIdSet := make(map[string]map[string]struct{})
	for _, transformer := range transformers {
		if transformer.RadioAreaMrid == nil || *transformer.RadioAreaMrid == "" {
			continue
		}

		if _, exists := radioAreaAndTransformerMap[*transformer.RadioAreaMrid]; !exists {
			continue
		}

		if _, exists := transformerIdSet[*transformer.RadioAreaMrid]; !exists {
			transformerIdSet[*transformer.RadioAreaMrid] = make(map[string]struct{})
		}
		transformerIdSet[*transformer.RadioAreaMrid][transformer.Mrid] = struct{}{}
	}

	for _, mrid := range radioAreaMridOrder {
		vo := radioAreaAndTransformerMap[mrid]
		if ids, exists := transformerIdSet[mrid]; exists {
			for id := range ids {
				vo.TransformerIds = append(vo.TransformerIds, id)
			}
		}
	}

	result := make([]*dataquery_api.RadioAreaAndTransformerVO, 0, len(radioAreaAndTransformerMap))
	for _, mrid := range radioAreaMridOrder {
		result = append(result, radioAreaAndTransformerMap[mrid])
	}

	return result, nil
}
func (r *realtimeDataQueryService) GetRangeDataFromRedis(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error) {
	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", 20003)

	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	ycSet := make(map[string]struct{})
	for _, equipment := range equipmentList {
		ycSet[DT_YC_KEY+equipment.Mrid+":TotW_plus_StorageD"] = struct{}{}
		ycSet[DT_YC_KEY+equipment.Mrid+":TotW_minus_StorageD"] = struct{}{}
	}

	ycKeys := make([]string, 0, len(ycSet))
	for key := range ycSet {
		ycKeys = append(ycKeys, key)
	}

	ycMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ycKeys)
	if err != nil {
		return nil, err
	}

	var up *float64
	var down *float64

	for _, equipment := range equipmentList {
		up = getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_plus_StorageD", up)
		down = getDtDoubleValue(ycMap, DT_YC_KEY+equipment.Mrid+":TotW_minus_StorageD", down)
	}

	vo := &dataquery_api.RangeDataVO{}
	vo.StorageUp = converter.Float64Value(up)
	vo.StorageDown = converter.Float64Value(down)

	return vo, nil
}
func (r *realtimeDataQueryService) getYxGlossaryMap(ctx context.Context) (map[string]string, error) {
	var glossaryList []*tscadayxglossary.TScadaYxGlossary
	if err := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Table("t_scada_yx_glossary").
		Find(&glossaryList).Error; err != nil {
		return nil, err
	}

	glossaryMap := make(map[string]string)
	for _, g := range glossaryList {
		key := fmt.Sprintf("%d:%d", g.Type, g.Value)
		glossaryMap[key] = g.Term
	}

	return glossaryMap, nil
}
func getDtDoubleValue(ycMap map[string]map[string]string, key string, currentValue *float64) *float64 {
	if data, exists := ycMap[key]; exists && data != nil {
		if valueStr, ok := data["value"]; ok && valueStr != "" {
			if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
				if currentValue == nil {
					return &value
				}
				sum := *currentValue + value
				return &sum
			}
		}
	}
	return currentValue
}

func extractRatedPower(equipment *tbaseequipment.TBaseEquipment, xmlUtil *common.XmlModelUtil) float64 {
	if equipment.LedgerCase == nil || *equipment.LedgerCase == "" {
		return 0
	}

	var dto common.XmlTypeDto
	if err := xmlUtil.ParseXMLToModel(*equipment.LedgerCase, &dto); err != nil {
		return 0
	}

	if dto.ObjectModelLedger == nil {
		return 0
	}

	for _, modelXML := range dto.ObjectModelLedger {
		if modelXML.Name == "RatedPower" && modelXML.Mrid != "" {
			if value, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				return value
			}
		}
	}
	return 0
}
func parseYcFloatValue(ycMap map[string]map[string]string, key string) *float64 {
	if data, exists := ycMap[key]; exists && data != nil {
		if valueStr, ok := data["value"]; ok && valueStr != "" {
			if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
				return &value
			}
		}
	}
	return nil
}
