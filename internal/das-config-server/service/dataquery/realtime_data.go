package dataquery

import (
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_equipment_type_enum"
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

func (r *realtimeDataQueryService) GetEquipmentFiveValue(c *gin.Context, dto *dataquery_api.FiveValueDateDTO) ([]*dataquery_api.FiveValueDate, int64, error) {
	if dto.EquipmentMrid == "" {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "设备ID不能为空")
	}
	resVo := make([]*dataquery_api.FiveValueDate, 0)
	var total int
	switch dto.Type {
	case "YX":
		yxTypes, _ := r.dasConfigSrv.Store().ScadaYxTypeRepository().List(c, "")
		yxTypeMap := make(map[int64]string)
		for _, yxType := range yxTypes {
			yxTypeMap[yxType.ID] = yxType.Name
		}
		var queryDto scada_api.ScadaYxPageQueryDTO
		queryDto.EquipmentMrid = dto.EquipmentMrid
		queryDto.Page = dto.Page
		queryDto.Rows = dto.Rows
		queryDto.Keyword = dto.Keyword
		yxList, totalYx, _ := r.dasConfigSrv.Store().ScadaYxRepository().Page(c, queryDto)
		total = totalYx
		if len(yxList) == 0 {
			return make([]*dataquery_api.FiveValueDate, 0), 0, nil
		}

		var keys []string
		for _, yx := range yxList {
			keys = append(keys, DT_YX_KEY+yx.Mrid)
		}
		dataMap, _ := utils.HPipGetData2Map(c, r.redisCli.Client, keys)
		for _, yx := range yxList {
			vo := &dataquery_api.FiveValueDate{}
			vo.Mrid = yx.Mrid
			vo.Name = yx.Name
			vo.Type = yxTypeMap[int64(yx.Type)]
			if data, exists := dataMap[DT_YX_KEY+yx.Mrid]; exists && data != nil {
				if valueStr, ok := data["value"]; ok {
					vo.Value = valueStr
				}
				if quality, ok := data["quality"]; ok {
					vo.Quality = quality
				}
				if timestamp, ok := data["time_stamp"]; ok {
					//将时间戳转换为时间
					timestampInt, _ := strconv.ParseInt(timestamp, 10, 64)
					timestamp = utils.DateFormatTimestamp(timestampInt)
					vo.LastTime = timestamp
				}
			}
			resVo = append(resVo, vo)
		}
		break
	case "YC":
		ycTypes, _ := r.dasConfigSrv.Store().ScadaYcTypeRepository().List(c, "")
		ycTypeMap := make(map[int64]string)
		for _, ycType := range ycTypes {
			ycTypeMap[ycType.ID] = ycType.Name
		}
		var queryDto scada_api.ScadaYxPageQueryDTO
		queryDto.EquipmentMrid = dto.EquipmentMrid
		queryDto.Page = dto.Page
		queryDto.Rows = dto.Rows
		queryDto.Keyword = dto.Keyword
		ycList, totalYc, _ := r.dasConfigSrv.Store().ScadaYcRepository().Page(c, queryDto)
		if len(ycList) == 0 {
			return make([]*dataquery_api.FiveValueDate, 0), 0, nil
		}
		total = totalYc
		var keys []string
		for _, yc := range ycList {
			keys = append(keys, DT_YC_KEY+yc.Mrid)
		}
		dataMap, _ := utils.HPipGetData2Map(c, r.redisCli.Client, keys)
		for _, yc := range ycList {
			vo := &dataquery_api.FiveValueDate{}
			vo.Mrid = yc.Mrid
			vo.Name = yc.Name
			vo.Type = ycTypeMap[int64(yc.Type)]
			if data, exists := dataMap[DT_YC_KEY+yc.Mrid]; exists && data != nil {
				if valueStr, ok := data["value"]; ok {
					vo.Value = valueStr + yc.UnitText
				}
				if quality, ok := data["quality"]; ok {
					vo.Quality = quality
				}
				if timestamp, ok := data["time_stamp"]; ok {
					//将时间戳转换为时间
					timestampInt, _ := strconv.ParseInt(timestamp, 10, 64)
					timestamp = utils.DateFormatTimestamp(timestampInt)
					vo.LastTime = timestamp
				}
			}
			resVo = append(resVo, vo)
		}
		break
	case "YK":
		ykTypes, _ := r.dasConfigSrv.Store().ScadaYkTypeRepository().List(c, "")
		ykTypeMap := make(map[int32]string)
		for _, ykType := range ykTypes {
			ykTypeMap[ykType.ID] = ykType.Name
		}
		var queryDto scada_api.ScadaYkPageQueryDTO
		queryDto.EquipmentMrid = dto.EquipmentMrid
		queryDto.Page = dto.Page
		queryDto.Rows = dto.Rows
		queryDto.Keyword = dto.Keyword
		ykList, totalYk, _ := r.dasConfigSrv.Store().ScadaYkRepository().Page(c, queryDto)
		if len(ykList) == 0 {
			return make([]*dataquery_api.FiveValueDate, 0), 0, nil
		}
		total = totalYk
		var keys []string
		for _, yk := range ykList {
			keys = append(keys, DT_YK_KEY+yk.Mrid)
		}
		dataMap, _ := utils.HPipGetData2Map(c, r.redisCli.Client, keys)
		for _, yk := range ykList {
			vo := &dataquery_api.FiveValueDate{}
			vo.Mrid = yk.Mrid
			vo.Name = yk.Name
			vo.Type = ykTypeMap[int32(yk.Type)]
			if data, exists := dataMap[DT_YK_KEY+yk.Mrid]; exists && data != nil {
				if valueStr, ok := data["value"]; ok {
					vo.Value = valueStr
				}
				if quality, ok := data["quality"]; ok {
					vo.Quality = quality
				}
				//遥控点时间不同
				if timestamp, ok := data["time_stamp"]; ok {
					//将时间戳转换为时间
					timestampInt, _ := strconv.ParseInt(timestamp, 10, 64)
					timestamp = utils.DateFormatTimestamp(timestampInt)
					vo.LastTime = timestamp
				}
			}
			resVo = append(resVo, vo)
		}
		break
	case "SET":
		var queryDto scada_api.ScadaYkPageQueryDTO
		queryDto.EquipmentMrid = dto.EquipmentMrid
		queryDto.Page = dto.Page
		queryDto.Rows = dto.Rows
		queryDto.Keyword = dto.Keyword
		setList, totalSet, _ := r.dasConfigSrv.Store().ScadaSetRepository().Page(c, queryDto)
		if len(setList) == 0 {
			return make([]*dataquery_api.FiveValueDate, 0), 0, nil
		}
		total = totalSet
		//设置点没有实时数据
		for _, set := range setList {
			vo := &dataquery_api.FiveValueDate{}
			vo.Mrid = set.Mrid
			vo.Name = set.Name
			resVo = append(resVo, vo)
		}
		break
	case "DD":
		var queryDto scada_api.ScadaYkPageQueryDTO
		queryDto.EquipmentMrid = dto.EquipmentMrid
		queryDto.Page = dto.Page
		queryDto.Rows = dto.Rows
		queryDto.Keyword = dto.Keyword
		ddList, totalDd, _ := r.dasConfigSrv.Store().ScadaDdRepository().Page(c, queryDto)
		if len(ddList) == 0 {
			return make([]*dataquery_api.FiveValueDate, 0), 0, nil
		}
		total = totalDd
		var keys []string
		for _, dd := range ddList {
			keys = append(keys, DT_YK_KEY+dd.Mrid)
		}
		dataMap, _ := utils.HPipGetData2Map(c, r.redisCli.Client, keys)
		for _, dd := range ddList {
			vo := &dataquery_api.FiveValueDate{}
			vo.Mrid = dd.Mrid
			vo.Name = dd.Name
			if data, exists := dataMap[DT_YK_KEY+dd.Mrid]; exists && data != nil {
				if valueStr, ok := data["value"]; ok {
					vo.Value = valueStr
				}
				if quality, ok := data["quality"]; ok {
					vo.Quality = quality
				}
				//遥控点时间不同
				if timestamp, ok := data["time_stamp"]; ok {
					//将时间戳转换为时间
					timestampInt, _ := strconv.ParseInt(timestamp, 10, 64)
					timestamp = utils.DateFormatTimestamp(timestampInt)
					vo.LastTime = timestamp
				}
			}
			resVo = append(resVo, vo)
		}
		break
	default:
		break
	}
	return resVo, int64(total), nil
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

	list, total, err := r.dasConfigSrv.Store().ScadaYxRepository().PageQuery(ctx, dto.Page, dto.Rows, dto.StationMrid, equipmentMrids, typeList, dto.Keyword, dto.SourceType)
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

			key := fmt.Sprintf("%d:%s", item.Type, item.DtValue)
			if glossaryName, ok := yxGlossaryMap[key]; ok {
				item.GlossaryName = glossaryName
			}
		}
	}
	return list, total, nil
}

// GetDtYxPageStatus 分页查询实时遥信数据(多态)
// 对应 Java: getDtYxPageStatus
//
// 从遥信配置表分页 + 实时库批量取实时值/质量码，并补充术语、遥信封锁、告警抑制。
// 多态状态仅用于拼接告警抑制 Key 的命名空间，为空时默认实时态(RealTimeState)。
// 说明：研究态(ResearchState)在 Java 侧走断面服务(sectionYxDataDubbo)从断面表取数，
// Go 侧暂不支持跨库截面访问，因此各状态均按实时库装配。
func (r *realtimeDataQueryService) GetDtYxPageStatus(ctx context.Context, dto *dataquery_api.YxPageStatusQueryDTO) ([]*dataquery_api.YxPageStatusVo, int, error) {
	if dto == nil {
		return make([]*dataquery_api.YxPageStatusVo, 0), 0, nil
	}
	return r.getRealtimeYxPageStatus(ctx, dto, normalizeMultiStatus(dto.Status))
}

// normalizeMultiStatus 归一化多态状态，为空时默认实时态
func normalizeMultiStatus(status string) string {
	if status == "" {
		return common.STATUS_REALTIME
	}
	return status
}

// pickLockFlag 从实时库 Hash 中取封锁标志。
// 数据处理服务实际写入的字段名是 rt_lock_flag（1=封锁，0=未封锁），
// 早期实现按 "lock" 读取，字段名不匹配导致 lock 恒为 false，故两者都兼容。
func pickLockFlag(data map[string]string) (string, bool) {
	if v, ok := data[YX_FIELD_RT_LOCK_FLAG]; ok {
		return v, true
	}
	if v, ok := data[YX_FIELD_LOCK]; ok {
		return v, true
	}
	return "", false
}

// resolveRealtimeEquipmentMrid 计算实时库 Key 中应使用的设备 mrid(二次设备)。
// t_scada_yx/t_scada_yc 的点 mrid 形如 "{设备mrid}:{点名}"，其中的设备在配网场景下通常是一次设备；
// 而实时库 t_dt_yx/t_dt_yc 的数据由采集侧按二次设备(RTU/FTU/DTU)写入，
// 因此读取时设备前缀必须换成二次设备 mrid，否则取不到实时值(表现为 value 为空、lock 恒 false)。
// 规则与二次设备封锁适配一致：父设备存在且不是配电融合终端(20002)时取父设备，否则取自身。
func (r *realtimeDataQueryService) resolveRealtimeEquipmentMrid(ctx context.Context, equipmentMrid string, cache map[string]string) string {
	if equipmentMrid == "" {
		return ""
	}
	if resolved, ok := cache[equipmentMrid]; ok {
		return resolved
	}

	resolved := equipmentMrid
	repo := r.dasConfigSrv.Store().EquipmentRepository()
	if equipment, err := repo.GetByIdContext(ctx, equipmentMrid); err == nil && equipment != nil &&
		equipment.ParentMrid != nil && *equipment.ParentMrid != "" {
		parentMrid := *equipment.ParentMrid
		// 父设备是配电融合终端时说明自身就是二次设备，仍用自身；否则取父设备(二次设备)
		if parent, pErr := repo.GetByIdContext(ctx, parentMrid); pErr != nil || parent == nil ||
			parent.EquipmentType == nil || *parent.EquipmentType != int64(alarm_equipment_type_enum.TerminalUnit.Label) {
			resolved = parentMrid
		}
	}
	cache[equipmentMrid] = resolved
	return resolved
}

// buildRealtimePointKey 组装实时库 Key：{prefix}{设备mrid}:{点名}。
// pointMrid 形如 "{原设备mrid}:{点名}"，点名部分保持不变，仅把设备前缀替换为实时库实际使用的设备 mrid。
func buildRealtimePointKey(prefix, equipmentMrid, pointMrid string) string {
	idx := strings.Index(pointMrid, ":")
	if equipmentMrid == "" || idx < 0 || idx+1 >= len(pointMrid) {
		return prefix + pointMrid
	}
	return prefix + equipmentMrid + ":" + pointMrid[idx+1:]
}

// buildMultiStatusInhibitionKey 按多态状态拼接告警抑制 Key
// 对应 Java: CombinationInhibitionKey(mrid, YX_TYPE)，最终格式 t_dt_inhibition:{status}:1:{mrid}
func buildMultiStatusInhibitionKey(status, mrid string) string {
	if mrid == "" {
		return ""
	}
	return common.INHIBITION_HEADER + normalizeMultiStatus(status) + ":" +
		strconv.Itoa(common.YX_TYPE) + ":" + mrid
}

// getRealtimeYxPageStatus 分页取遥信配置并装配实时值、术语、封锁、告警抑制
func (r *realtimeDataQueryService) getRealtimeYxPageStatus(ctx context.Context, dto *dataquery_api.YxPageStatusQueryDTO, status string) ([]*dataquery_api.YxPageStatusVo, int, error) {
	list, total, err := r.dasConfigSrv.Store().ScadaYxRepository().
		PageQueryByEquipment(ctx, dto.Page, dto.Rows, dto.EquipmentMrid, dto.Keyword)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return make([]*dataquery_api.YxPageStatusVo, 0), 0, nil
	}

	// 批量取实时遥信数据
	// 实时库按二次设备组织，Key 中的设备前缀必须换成二次设备 mrid，
	// 否则用配置点的一次设备前缀取不到实时值(value、rt_lock_flag 均为空)
	secMrids := make(map[string]string, len(list))
	mridCache := make(map[string]string, len(list))
	ids := make([]string, 0, len(list))
	for _, item := range list {
		secMrids[item.Mrid] = r.resolveRealtimeEquipmentMrid(ctx, item.EquipmentMrid, mridCache)
		ids = append(ids, buildRealtimePointKey(DT_YX_KEY, secMrids[item.Mrid], item.Mrid))
	}
	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	// 批量取告警抑制数据
	suppressIds := make([]string, 0, len(list))
	for _, item := range list {
		suppressIds = append(suppressIds, buildMultiStatusInhibitionKey(status, item.Mrid))
	}
	suppressMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, suppressIds)
	if err != nil {
		return nil, 0, err
	}

	yxGlossaryMap, err := r.getYxGlossaryMap(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*dataquery_api.YxPageStatusVo, 0, len(list))
	for _, item := range list {
		redisKey := buildRealtimePointKey(DT_YX_KEY, secMrids[item.Mrid], item.Mrid)
		vo := &dataquery_api.YxPageStatusVo{
			Mrid: item.Mrid,
			Name: item.Name,
			Type: item.Type,
		}

		// 注意：HGetAll 对不存在的 key 返回非 nil 空 map，必须用 len 判断
		if data, exists := dtMap[redisKey]; exists && len(data) > 0 {
			vo.DtValue = data[YX_FIELD_VALUE]
			vo.DtQuality = data[YX_FIELD_QUALITY]
			vo.UpdateTime = data[YX_FIELD_TIME_STAMP]

			// 术语：按 "类型:值" 匹配
			key := fmt.Sprintf("%d:%s", item.Type, vo.DtValue)
			vo.GlossaryName = yxGlossaryMap[key]

			// 遥信封锁：Key 已定位到二次设备，封锁标志就在同一个 hash 中
			lock, _ := pickLockFlag(data)
			if lock != "" {
				lockValue, convErr := strconv.Atoi(lock)
				vo.Lock = convErr == nil && lockValue == 1
			}
		}

		// 是否抑制告警：抑制以 key 存在为标志，HGetAll 未命中时返回非 nil 空 map，
		// 故必须用 len 判断，不能判 nil
		suppressKey := buildMultiStatusInhibitionKey(status, item.Mrid)
		vo.Suppress = suppressKey != "" && len(suppressMap[suppressKey]) > 0

		result = append(result, vo)
	}

	return result, total, nil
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

	list, err := r.dasConfigSrv.Store().ScadaYxRepository().ListQuery(ctx, dto.StationMrid, equipmentMrids, typeList, dto.Keyword, dto.SourceType)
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

			key := fmt.Sprintf("%d:%s", item.Type, item.DtValue)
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

	calcPageVos, total, err := r.dasConfigSrv.Store().CalculationRepository().PageQuery(ctx, converter.Int64Ptr(int64(page)), converter.Int64Ptr(int64(rows)), keyword, stationMrid, equipmentMridList, evalTypeList)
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
func (r *realtimeDataQueryService) GetDtStatPage(ctx context.Context, page int, rows int, stationMrid string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.StatisticsPageVO, int, error) {
	var typeList []int32
	if types != "" {
		typesArr := strings.Split(types, ",")
		for _, t := range typesArr {
			if val, err := strconv.ParseInt(t, 10, 32); err == nil {
				typeList = append(typeList, int32(val))
			}
		}
	}

	var equipmentMridList []string
	if equipmentMrids != "" {
		equipmentMridList = strings.Split(equipmentMrids, ",")
	}

	list, total, err := r.dasConfigSrv.Store().StatisticsCfgRepository().PageQuery(ctx, int64(page), int64(rows), stationMrid, equipmentMridList, typeList, keyword)
	if err != nil {
		return nil, 0, err
	}

	if len(list) == 0 {
		return make([]*dataquery_api.StatisticsPageVO, 0), 0, nil
	}

	ids := make([]string, 0, len(list))
	for _, vo := range list {
		ids = append(ids, DT_STATISTICS_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	for _, item := range list {
		redisKey := DT_STATISTICS_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			if valueStr, ok := data["value"]; ok {
				item.DtValue = valueStr
			}
			if quality, ok := data["quality"]; ok {
				item.DtQuality = quality
			}
		}
	}

	return list, total, nil
}

func (r *realtimeDataQueryService) GetStatisticsData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "radio_area_mrid")

	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	return r.getStatisticsDataVO(ctx, equipmentList)
}
func (r *realtimeDataQueryService) GetStatisticDataPlus(ctx context.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	query := r.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "equipment_type", "radio_area_mrid")

	if subregionMrid != "" {
		query = query.Where("subregion_mrid = ?", subregionMrid)
	}
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}

	equipmentTypes := equipment_type_enum.GetAllEquipmentTypeLabels()
	query = query.Where("equipment_type IN ?", equipmentTypes)

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	return r.getStatisticsDataVO(ctx, equipmentList)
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
	if feederMrid != "" {
		if baseFeeder.Type == 100012 {
			query = query.Where("power_grid_unit_mrid = ?", feederMrid)
		} else {
			query = query.Where("feeder_mrid = ?", feederMrid)
		}
	}
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	ycKeys := make(map[string]struct{})
	for _, equipment := range equipmentList {
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":ChaW"] = struct{}{}
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_SE"] = struct{}{}
		// 油机出力点（临时点表，台账模板上线后替换）
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_DG"] = struct{}{}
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
				if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
					power += value
				}
			}
			rangeDO := utils.GetPvAdjustRange(power, rated)
			rangeDataVO.PhotovoltaicUp = rangeDO.UpValue
			rangeDataVO.PhotovoltaicDown = rangeDO.DownValue
			rangeDataVO.Photovoltaic = converter.Float64Ptr(power)
			rangeDataVO.PhotovoltaicRated = converter.Float64Ptr(rated)

		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_SE"
				if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
					power += value
				}
			}
			rangeDO := utils.GetStorageAdjustRange(power, rated)
			rangeDataVO.StorageUp = rangeDO.UpValue
			rangeDataVO.StorageDown = rangeDO.DownValue
			rangeDataVO.Storage = converter.Float64Ptr(power)
			rangeDataVO.StorageRated = converter.Float64Ptr(rated)

		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":ChaW"
				if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
					power += value
				}
			}
			rangeDO := utils.GetChargingPileAdjustRange(power, rated)
			rangeDataVO.ChargingUp = rangeDO.UpValue
			rangeDataVO.ChargingDown = rangeDO.DownValue
			rangeDataVO.Charging = converter.Float64Ptr(power)

		// 油机（柴油发电机）：上调=额定-当前出力，下调=-当前出力（最低到0停机）
		case equipment_type_enum.DIESEL.GetEquipmentTypeLabel():
			var power, rated float64
			for _, equipment := range equipments {
				ratedPower := extractRatedPower(equipment, xmlUtil)
				rated += ratedPower

				keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_DG"
				if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
					power += value
				}
			}
			rangeDO := utils.GetDieselAdjustRange(power, rated)
			rangeDataVO.DieselUp = rangeDO.UpValue
			rangeDataVO.DieselDown = rangeDO.DownValue
			rangeDataVO.Diesel = converter.Float64Ptr(power)
			rangeDataVO.DieselRated = converter.Float64Ptr(rated)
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
		// 油机出力点（临时点表，台账模板上线后替换）
		ycKeys[DT_YC_KEY+equipment.Mrid+":TotW_DG"] = struct{}{}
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
					if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
						power += value
					}
				}
				rangeDO := utils.GetPvAdjustRange(power, rated)
				rangeDataVO.PhotovoltaicUp = rangeDO.UpValue
				rangeDataVO.PhotovoltaicDown = rangeDO.DownValue
				rangeDataVO.Photovoltaic = converter.Float64Ptr(power)

			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_SE"
					if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
						power += value
					}
				}
				rangeDO := utils.GetStorageAdjustRange(power, rated)
				rangeDataVO.StorageUp = rangeDO.UpValue
				rangeDataVO.StorageDown = rangeDO.DownValue
				rangeDataVO.Storage = converter.Float64Ptr(power)

			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":ChaW"
					if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
						power += value
					}
				}
				rangeDO := utils.GetChargingPileAdjustRange(power, rated)
				rangeDataVO.ChargingUp = rangeDO.UpValue
				rangeDataVO.ChargingDown = rangeDO.DownValue
				rangeDataVO.Charging = &power

			// 油机（柴油发电机）：上调=额定-当前出力，下调=-当前出力（最低到0停机）
			case equipment_type_enum.DIESEL.GetEquipmentTypeLabel():
				var power, rated float64
				for _, equipment := range equipList {
					ratedPower := extractRatedPower(equipment, xmlUtil)
					rated += ratedPower

					keyValue := DT_YC_KEY + equipment.Mrid + ":TotW_DG"
					if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
						power += value
					}
				}
				rangeDO := utils.GetDieselAdjustRange(power, rated)
				rangeDataVO.DieselUp = rangeDO.UpValue
				rangeDataVO.DieselDown = rangeDO.DownValue
				rangeDataVO.Diesel = &power
				rangeDataVO.DieselRated = &rated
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
	// 以下查台区下的变压器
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
	for _, transformer := range transformers {
		if transformer.RadioAreaMrid == nil || *transformer.RadioAreaMrid == "" {
			continue
		}

		if _, exists := radioAreaAndTransformerMap[*transformer.RadioAreaMrid]; !exists {
			continue
		}
		radioAreaAndTransformerVO := radioAreaAndTransformerMap[*transformer.RadioAreaMrid]
		radioAreaAndTransformerVO.TransformerIds = append(radioAreaAndTransformerVO.TransformerIds, transformer.Mrid)
		radioAreaAndTransformerMap[*transformer.RadioAreaMrid] = radioAreaAndTransformerVO
	}

	result := make([]*dataquery_api.RadioAreaAndTransformerVO, 0, len(radioAreaAndTransformerMap))
	for _, vo := range radioAreaAndTransformerMap {
		ids := vo.TransformerIds
		// 去重：用map[string]struct{}做临时集合
		uniqueMap := make(map[string]struct{})
		var uniqueIds []string

		for _, id := range ids {
			uniqueMap[id] = struct{}{}
		}

		// 遍历map还原切片
		for k := range uniqueMap {
			uniqueIds = append(uniqueIds, k)
		}

		// 赋值回VO
		vo.TransformerIds = uniqueIds
		result = append(result, vo)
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
	vo.StorageUp = up
	vo.StorageDown = down

	return vo, nil
}

// GetDtYcPageStatus 分页查询实时遥测数据(多态)
// 对应 Java: getDtYcPageStatus
//
// 从遥测配置表分页 + 实时库批量取实时值/质量码，并补充单位、遥测封锁。
// 说明：Go 侧暂不支持跨库断面访问，各状态均按实时库装配；研究态回退为实时态取值。
func (r *realtimeDataQueryService) GetDtYcPageStatus(ctx context.Context, dto *dataquery_api.YcPageStatusQueryDTO) ([]*dataquery_api.YcPageStatusVo, int, error) {
	if dto == nil {
		return make([]*dataquery_api.YcPageStatusVo, 0), 0, nil
	}
	return r.getRealtimeYcPageStatus(ctx, dto, normalizeMultiStatus(dto.Status))
}

// getRealtimeYcPageStatus 分页取遥测配置并装配实时值、单位、封锁
func (r *realtimeDataQueryService) getRealtimeYcPageStatus(ctx context.Context, dto *dataquery_api.YcPageStatusQueryDTO, status string) ([]*dataquery_api.YcPageStatusVo, int, error) {
	// Java 侧研究态直接按实时态(黑态)取数，这里保留归一逻辑以对齐调用链
	if status == common.STATUS_RESEARCH {
		status = common.STATUS_REALTIME
	}

	list, total, err := r.dasConfigSrv.Store().YcRepository().
		PageQueryByEquipment(ctx, dto.Page, dto.Rows, dto.EquipmentMrid, dto.Keyword)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return make([]*dataquery_api.YcPageStatusVo, 0), 0, nil
	}

	// 批量取实时遥测数据
	// 同遥信：Key 前缀必须是二次设备 mrid，否则取不到实时值
	secMrids := make(map[string]string, len(list))
	mridCache := make(map[string]string, len(list))
	ids := make([]string, 0, len(list))
	for _, item := range list {
		secMrids[item.Mrid] = r.resolveRealtimeEquipmentMrid(ctx, item.EquipmentMrid, mridCache)
		ids = append(ids, buildRealtimePointKey(DT_YC_KEY, secMrids[item.Mrid], item.Mrid))
	}
	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	// 遥测类型单位映射
	ycTypeList, err := r.dasConfigSrv.Store().ScadaYcTypeRepository().List(&gin.Context{}, "")
	if err != nil {
		return nil, 0, err
	}
	ycTypeUnitMap := make(map[int64]string)
	for _, ycType := range ycTypeList {
		ycTypeUnitMap[ycType.ID] = ycType.Unit
	}

	result := make([]*dataquery_api.YcPageStatusVo, 0, len(list))
	for _, item := range list {
		redisKey := buildRealtimePointKey(DT_YC_KEY, secMrids[item.Mrid], item.Mrid)
		vo := &dataquery_api.YcPageStatusVo{
			Mrid: item.Mrid,
			Name: item.Name,
			Unit: item.UnitText,
		}
		// 单位以遥测类型配置为准，缺失时回退到点表冗余字段
		if unit, ok := ycTypeUnitMap[int64(item.Type)]; ok && unit != "" {
			vo.Unit = unit
		}

		data, exists := dtMap[redisKey]
		if exists && data != nil {
			vo.DtValue = data[YX_FIELD_VALUE]
			vo.DtQuality = data[YX_FIELD_QUALITY]
			vo.UpdateTime = data[YX_FIELD_TIME_STAMP]

			// 遥测封锁：Key 已定位到二次设备，封锁标志就在同一个 hash 中
			lock, _ := pickLockFlag(data)
			if lock != "" {
				lockValue, convErr := strconv.Atoi(lock)
				vo.Lock = convErr == nil && lockValue == 1
			}
		}

		result = append(result, vo)
	}

	return result, total, nil
}

// GetDtYkPageStatus 分页查询实时遥控数据(多态)
// 对应 Java: getDtYkPageStatus
//
// 从遥控配置表分页 + 实时库批量取实时值/质量码，并补充遥控闭锁。
// 说明：研究态(ResearchState)在 Java 侧由断面服务(sectionRemoteCtlDubbo)提供遥控封锁集合，
// Go 侧暂未接入断面服务，因此研究态下闭锁固定为 false、质量码置 "0"(与 Java 断面集合为空时一致)。
func (r *realtimeDataQueryService) GetDtYkPageStatus(ctx context.Context, dto *dataquery_api.YkPageStatusQueryDTO) ([]*dataquery_api.YkPageStatusVo, int, error) {
	if dto == nil {
		return make([]*dataquery_api.YkPageStatusVo, 0), 0, nil
	}
	return r.getRealtimeYkPageStatus(ctx, dto, normalizeMultiStatus(dto.Status))
}

// getRealtimeYkPageStatus 分页取遥控配置并装配实时值、遥控闭锁
func (r *realtimeDataQueryService) getRealtimeYkPageStatus(ctx context.Context, dto *dataquery_api.YkPageStatusQueryDTO, status string) ([]*dataquery_api.YkPageStatusVo, int, error) {
	list, total, err := r.dasConfigSrv.Store().ScadaYkRepository().
		PageQueryByEquipment(ctx, dto.Page, dto.Rows, dto.EquipmentMrid, dto.Keyword)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return make([]*dataquery_api.YkPageStatusVo, 0), 0, nil
	}

	// 批量取实时遥控数据
	ids := make([]string, 0, len(list))
	for _, item := range list {
		ids = append(ids, DT_YK_KEY+item.Mrid)
	}
	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	// 查询遥控闭锁设备集合(对应 Java: redisUtil.get(t_tmp_control_lock:{tempStatus}))
	lockSet, err := r.getControlLockSet(ctx, status)
	if err != nil {
		return nil, 0, err
	}

	isResearch := status == common.STATUS_RESEARCH
	result := make([]*dataquery_api.YkPageStatusVo, 0, len(list))
	for _, item := range list {
		redisKey := DT_YK_KEY + item.Mrid
		vo := &dataquery_api.YkPageStatusVo{
			Mrid: item.Mrid,
			Name: item.Name,
		}

		if data, exists := dtMap[redisKey]; exists && data != nil {
			vo.DtValue = data[YX_FIELD_VALUE]
			vo.DtQuality = data[YX_FIELD_QUALITY]
			vo.UpdateTime = data[YX_FIELD_TIME_STAMP]
		}

		// 是否遥控闭锁
		if isResearch {
			// 研究态：Go 侧暂未接入断面遥控封锁集合，闭锁固定为 false、质量码置 "0"
			vo.Lock = false
			vo.DtQuality = "0"
		} else {
			vo.Lock = lockSet[item.Mrid]
		}

		result = append(result, vo)
	}

	return result, total, nil
}

// getControlLockSet 获取遥控闭锁设备集合
// 对应 Java: 从 t_tmp_control_lock:{status} 读取 Set<String>(序列化为 JSON 数组)；
// key 不存在或格式异常时按无闭锁处理。
func (r *realtimeDataQueryService) getControlLockSet(ctx context.Context, status string) (map[string]bool, error) {
	lockSet := make(map[string]bool)
	key := T_TMP_CONTROL_LOCK + normalizeMultiStatus(status)
	val, err := r.redisCli.Client.Get(ctx, key).Result()
	if err != nil || val == "" {
		return lockSet, nil
	}
	var mridList []string
	if err := json.Unmarshal([]byte(val), &mridList); err != nil {
		return lockSet, nil
	}
	for _, mrid := range mridList {
		lockSet[mrid] = true
	}
	return lockSet, nil
}

func (r *realtimeDataQueryService) GetDtYcPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.YcPageVO, int, error) {
	// 1. 解析types参数
	var typeList []int
	if types != "" {
		typesArr := strings.Split(types, ",")
		for _, t := range typesArr {
			if val, err := strconv.Atoi(t); err == nil {
				typeList = append(typeList, val)
			}
		}
	}

	// 2. 解析equipmentMrids参数
	var equipmentMridList []string
	if equipmentMrids != "" {
		equipmentMridList = strings.Split(equipmentMrids, ",")
	}

	// 3. 分页查询遥测配置数据
	list, total, err := r.dasConfigSrv.Store().YcRepository().PageQuery(ctx, int64(page), int64(rows), stationMrid, equipmentMridList, typeList, keyword)
	if err != nil {
		return nil, 0, err
	}

	if len(list) == 0 {
		return make([]*dataquery_api.YcPageVO, 0), 0, nil
	}
	if _, err := r.enhanceYcListWithRedisData(ctx, list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *realtimeDataQueryService) GetDtYc(ctx context.Context, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.YcPageVO, error) {
	// 1. 解析types参数
	var typeList []int
	if types != "" {
		typesArr := strings.Split(types, ",")
		for _, t := range typesArr {
			if val, err := strconv.Atoi(t); err == nil {
				typeList = append(typeList, val)
			}
		}
	}

	// 2. 解析equipmentMrids参数
	var equipmentMridList []string
	if equipmentMrids != "" {
		equipmentMridList = strings.Split(equipmentMrids, ",")
	}

	// 3. 列表查询遥测配置数据
	list, err := r.dasConfigSrv.Store().YcRepository().ListQuery(ctx, stationMrid, equipmentMridList, typeList, keyword)
	if err != nil {
		return nil, err
	}

	if len(list) == 0 {
		return make([]*dataquery_api.YcPageVO, 0), nil
	}

	if _, err := r.enhanceYcListWithRedisData(ctx, list); err != nil {
		return nil, err
	}

	return list, nil
}

// enhanceYcListWithRedisData 补充遥测数据的实时值和单位信息
func (r *realtimeDataQueryService) enhanceYcListWithRedisData(ctx context.Context, list []*dataquery_api.YcPageVO) ([]*dataquery_api.YcPageVO, error) {
	// 1. 查询遥测类型获取单位映射
	ycTypeList, err := r.dasConfigSrv.Store().ScadaYcTypeRepository().List(&gin.Context{}, "")
	if err != nil {
		return nil, err
	}

	// 构建映射表
	ycTypeUnitMap := make(map[int64]string)
	for _, ycType := range ycTypeList {
		ycTypeUnitMap[ycType.ID] = ycType.Unit
	}

	// 2. Redis批量查询实时数据
	ids := make([]string, 0, len(list))
	for _, vo := range list {
		ids = append(ids, DT_YC_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, err
	}

	// 3. 补充实时数据和单位
	for _, item := range list {
		redisKey := DT_YC_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			// 设置单位
			if unit, ok := ycTypeUnitMap[int64(item.Type)]; ok {
				item.UnitText = unit
			}

			// 设置实时值
			if valueStr, ok := data["value"]; ok {
				item.DtValue = valueStr
			}
			if quality, ok := data["quality"]; ok {
				item.DtQuality = quality
			}
			if timestamp, ok := data["time_stamp"]; ok {
				item.UpdateTime = timestamp
			}
		}
	}
	return list, nil
}

func (r *realtimeDataQueryService) PageDtYm(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.DtYmVO, int, error) {
	// 1. 处理keyword前后模糊匹配
	if keyword != "" {
		keyword = "%" + keyword + "%"
	}

	// 2. 分页查询遥脉配置数据
	list, total, err := r.dasConfigSrv.Store().ScadaDdRepository().PageByEquipmentMRID(ctx, int64(page), int64(rows), equipmentMrid, keyword)
	if err != nil {
		return nil, 0, err
	}

	if len(list) == 0 {
		return make([]*dataquery_api.DtYmVO, 0), 0, nil
	}

	// 3. Redis批量查询实时数据（T_DT_DD:{mrid}）
	ids := make([]string, 0, len(list))
	for _, vo := range list {
		ids = append(ids, DT_DD_KEY+vo.Mrid)
	}

	dtMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, ids)
	if err != nil {
		return nil, 0, err
	}

	// 4. 查询遥测类型获取单位映射
	ycTypeList, err := r.dasConfigSrv.Store().ScadaYcTypeRepository().List(&gin.Context{}, "")
	if err != nil {
		return nil, 0, err
	}

	// 构建映射表
	ycTypeUnitMap := make(map[int64]string)
	for _, ycType := range ycTypeList {
		ycTypeUnitMap[ycType.ID] = ycType.Unit
	}

	// 5. 补充实时数据和单位信息
	for _, item := range list {
		// 设置Redis实时数据
		redisKey := DT_DD_KEY + item.Mrid
		if data, exists := dtMap[redisKey]; exists && data != nil {
			item.LatestValue = data["value"]
			item.DtQuality = data["quality"]
			item.UpdateTime = data["time_stamp"]
		}

		// 设置单位
		if unit, ok := ycTypeUnitMap[int64(item.Type)]; ok {
			item.Units = unit
			item.UnitText = unit
		}

		// 提取NameEn（从mrid最后一个冒号后）
		if idx := strings.LastIndex(item.Mrid, ":"); idx != -1 {
			item.NameEn = item.Mrid[idx+1:]
		} else {
			item.NameEn = item.Mrid
		}
	}
	return list, total, nil
}

func (r *realtimeDataQueryService) GetSCDtYxPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string, sourceType int) ([]*dataquery_api.ScDtYxPageVO, int, error) {
	//TODO implement me
	panic("implement me")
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

func (r *realtimeDataQueryService) getStatisticsDataVO(ctx context.Context, equipmentList []*tbaseequipment.TBaseEquipment) (*dataquery_api.StatisticsDataVO, error) {
	if len(equipmentList) == 0 {
		return &dataquery_api.StatisticsDataVO{}, nil
	}

	areaMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		if equipment.RadioAreaMrid != nil {
			// TODO 这个判断原来的逻辑没有，这里继续保留
			//&& *equipment.RadioAreaMrid != ""
			areaMap[*equipment.RadioAreaMrid] = append(areaMap[*equipment.RadioAreaMrid], equipment)
		}
	}

	var genPac, photovoltaicPac, storagePac, chargingPac, loadPac, biogasPac, transformerPac, upValuePac, normalLoadPac float64

	for _, areaEquipments := range areaMap {
		vo := &dataquery_api.StatisticsDataVO{}

		ycKeys := make(map[string]struct{})
		for _, equipment := range areaEquipments {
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

		listMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range areaEquipments {
			if equipment.EquipmentType != nil {
				listMap[*equipment.EquipmentType] = append(listMap[*equipment.EquipmentType], equipment)
			}
		}

		for equipType, equipments := range listMap {
			switch int(equipType) {
			case equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel():
				transformerPower, upValue := r.getUpValue(equipments, ycMap)
				vo.TransformerPac = transformerPower
				vo.UpValuePac = upValue

			case equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel():
				vo.PhotovoltaicPac = r.getValue(equipType, equipments, ycMap)

			case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
				vo.StoragePac = r.getValue(equipType, equipments, ycMap)

			case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
				vo.ChargingPac = r.getValue(equipType, equipments, ycMap)

			case equipment_type_enum.BIOGAS.GetEquipmentTypeLabel():
				vo.BiogasPac = r.getValue(equipType, equipments, ycMap)

			case equipment_type_enum.WIND.GetEquipmentTypeLabel():
				vo.WindPac = r.getValue(equipType, equipments, ycMap)

			case equipment_type_enum.BREAKER.GetEquipmentTypeLabel():
				filteredEquipments := make([]*tbaseequipment.TBaseEquipment, 0)
				for _, e := range equipments {
					if e.ElectricityUserMrid != nil && *e.ElectricityUserMrid != "" {
						filteredEquipments = append(filteredEquipments, e)
					}
				}
				vo.NormalLoadPac = r.getValueByEquipments(filteredEquipments, ycMap)
			}
		}

		vo.GenPac = vo.PhotovoltaicPac + vo.BiogasPac

		loadValue := vo.GenPac + vo.TransformerPac + vo.StoragePac - vo.ChargingPac
		if loadValue > 0 {
			vo.LoadPac = loadValue
		} else {
			vo.LoadPac = 0
		}

		genPac += vo.GenPac
		photovoltaicPac += vo.PhotovoltaicPac
		storagePac += vo.StoragePac
		biogasPac += vo.BiogasPac
		chargingPac += vo.ChargingPac
		transformerPac += vo.TransformerPac
		upValuePac += vo.UpValuePac
		loadPac += vo.LoadPac
		normalLoadPac += vo.NormalLoadPac
	}

	statisticsDataVO := &dataquery_api.StatisticsDataVO{
		GenPac:          genPac,
		PhotovoltaicPac: photovoltaicPac,
		StoragePac:      storagePac,
		ChargingPac:     chargingPac,
		LoadPac:         loadPac,
		BiogasPac:       biogasPac,
		TransformerPac:  transformerPac,
		UpValuePac:      upValuePac,
		WindPac:         0,
		NormalLoadPac:   loadPac - normalLoadPac,
	}

	if statisticsDataVO.NormalLoadPac < 0 {
		statisticsDataVO.NormalLoadPac = 0
	}

	return statisticsDataVO, nil
}

func (r *realtimeDataQueryService) getUpValue(equipments []*tbaseequipment.TBaseEquipment, ycMap map[string]map[string]string) (float64, float64) {
	var result, upValue float64
	for _, equipment := range equipments {
		keyValue := DT_YC_KEY + equipment.Mrid + ":TotW"
		if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
			temp := value
			result += temp
			if temp < 0 {
				upValue += temp
			}
		}
	}
	return result, upValue
}

func (r *realtimeDataQueryService) getValue(equipType int64, equipments []*tbaseequipment.TBaseEquipment, ycMap map[string]map[string]string) float64 {
	var power float64
	for _, equipment := range equipments {
		var keyValue string
		switch int(equipType) {
		case equipment_type_enum.CHARGING.GetEquipmentTypeLabel():
			keyValue = DT_YC_KEY + equipment.Mrid + ":ChaW"
		case equipment_type_enum.STORAGE.GetEquipmentTypeLabel():
			keyValue = DT_YC_KEY + equipment.Mrid + ":TotW_SE"
		default:
			keyValue = DT_YC_KEY + equipment.Mrid + ":TotW"
		}
		if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
			power += value
		}
	}
	return power
}

func (r *realtimeDataQueryService) getValueByEquipments(equipments []*tbaseequipment.TBaseEquipment, ycMap map[string]map[string]string) float64 {
	var power float64
	for _, equipment := range equipments {
		keyValue := DT_YC_KEY + equipment.Mrid + ":TotW"
		if value, ok := utils.ParseYcFloatValue(ycMap, keyValue); ok {
			power += value
		}
	}
	return power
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
