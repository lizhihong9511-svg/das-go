package service

/**
* @author wangshuo1
* @version 1.0
* @description: 断面记录服务（对齐Java das-inversion SectionRecordServiceImpl）
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	dasbasicapi "git.utapp.cn/das-go/internal/das-basic-server/api"
	dataquery_api "git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	dasgraphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	hcapi "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	// sectionGenerateTypeManual 断面产生类型-手动保存（对齐Java generateType="5"）
	sectionGenerateTypeManual = "5"

	// sectionSnapNameCachePrefix 快照名缓存key后缀（redis key = sectionId + ":snapName"）
	sectionSnapNameCachePrefix = ":snapName"

	// sectionSnapNameCacheTTL 快照名缓存有效期90天
	sectionSnapNameCacheTTL = 90 * 24 * time.Hour

	// sectionTtmpControlLock 遥控封锁设备集合 redis key 前缀（对应Java ControlConstant.T_TMP_CONTROL_LOCK）
	sectionTtmpControlLock = "t_tmp_control_lock:"

	// 断面数据类型（SectionDataTypeEnum值）
	sectionDataTypeRealTime = "3"
	sectionDataTypeModel    = "2"
	sectionDataTypeTag      = "7"
)

// SectionRecordService 断面记录服务
type SectionRecordService interface {
	// ManualSaveSection 手动保存断面（对应Java manualSaveSection）
	ManualSaveSection(ctx context.Context, req *api.SaveSectionDTO, status string) (string, error)
	// Status 断面状态（对应Java status，快照岛着色结果）
	Status(ctx context.Context, sectionId string) ([]*dasgraphapi.IslandDTO, error)
	// GetYcDataList 获取断面遥测数据（对应Java SectionYcDataServiceImpl.getYcDataList）
	GetYcDataList(ctx context.Context, sectionId string) ([]*api.SectionYcData, error)
	// UpdateYxData 修改遥信数据（对应Java SectionYxDataServiceImpl.updateYxData）
	UpdateYxData(ctx context.Context, req *api.SectionYxDataDTO) (bool, error)
	// GetYxData 查询遥信数据（对应Java SectionYxDataServiceImpl.getYxData）
	GetYxData(ctx context.Context, req *api.SectionYxDataDTO) (*api.SectionYxData, error)
	// GetSectionDeviceHangTagList 获取设备挂牌断面数据列表（对应Java SectionDeviceHangTagImpl.getSectionDeviceHangTagList）
	GetSectionDeviceHangTagList(ctx context.Context, req *api.DeviceHangTagDTO) ([]*api.SectionDeviceHangTag, error)
	// DeleteSection 删除断面（对应Java deleteSection，仅删除Go侧保存断面涉及的表）
	DeleteSection(ctx context.Context, sectionId string) (bool, error)
}

type sectionRecordService struct {
	store                 store.Factory
	topoGraphService      httpclient.TopoGraphService
	baseFeederService     httpclient.BaseFeederService
	queryEquipmentService httpclient.QueryEquipmentService
	newTagService         httpclient.NewTagService
	snapService           httpclient.SnapService
	redisClientDB0        *redis.Client // 主Redis（快照名缓存，对应Java customRedisTemplate）
	redisClientDB1        *redis.Client // 副Redis（遥控封锁，对应Java secondaryRedisTemplate）
}

func newSectionRecordService(
	storeFactory store.Factory,
	yfkHttpClient httpclient.YfkHttpClient,
	dasGraphClient httpclient.DasGraphClient,
) (*sectionRecordService, error) {
	redisDB0, err := utils.RedisDB("DB0")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db0 failed: %v", err)
	}
	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	return &sectionRecordService{
		store:                 storeFactory,
		topoGraphService:      yfkHttpClient.TopoGraphService(),
		baseFeederService:     yfkHttpClient.BaseFeederService(),
		queryEquipmentService: yfkHttpClient.QueryEquipmentService(),
		newTagService:         yfkHttpClient.NewTagService(),
		snapService:           dasGraphClient.SnapService(),
		redisClientDB0:        redisDB0,
		redisClientDB1:        redisDB1,
	}, nil
}

// ManualSaveSection 手动保存断面
// 流程对齐Java：校验 → 获取图形/馈线信息 → 保存主表 → 保存5条基础数据记录 →
// 遥测 → 遥信 → 挂牌 → 遥控封锁 → 拓扑快照 → 更新数据类型说明 → 更新快照名
func (s *sectionRecordService) ManualSaveSection(ctx context.Context, req *api.SaveSectionDTO, status string) (string, error) {
	begin := time.Now()
	if status == "" {
		status = "RealTimeState"
	}
	graphId := req.GraphId
	if strings.TrimSpace(graphId) == "" {
		return "", errors.WithCode(code.ErrBusinessCode, "graphId不能为空")
	}

	// 获取图形信息（Java：无try-catch，失败直接抛出）
	topoGraph, err := s.topoGraphService.GetGraphInfoByGraphId(ctx, graphId)
	if err != nil {
		return "", errors.WithCode(code.ErrBusinessCode, "调用图形服务-根据图Id获取图类型失败: %v", err)
	}
	if topoGraph == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "调用图形服务-根据图Id获取图类型失败")
	}
	feederId := topoGraph.PsrId
	// 如果没有对应的馈线名，则取图形名替代
	feederName := topoGraph.GraphName
	if strings.TrimSpace(feederId) != "" {
		baseFeeder, err := s.baseFeederService.GetFeeder(ctx, feederId)
		if err != nil {
			return "", errors.WithCode(code.ErrBusinessCode, "调用配置服务-根据馈线Id获取馈线信息失败: %v", err)
		}
		if baseFeeder == nil {
			return "", errors.WithCode(code.ErrBusinessCode, "调用配置服务-根据馈线Id获取馈线信息失败")
		}
		feederName = baseFeeder.Name
	}

	// 前端传入的设备id列表
	if len(req.EquipmentIds) == 0 {
		return "", errors.WithCode(code.ErrBusinessCode, "保存断面的设备列表不能为空")
	}

	// ---------- 保存前先采集所有外部数据（遥测/遥信/遥锁/挂牌/遥控封锁/拓扑快照） ----------
	ycList, _ := s.fetchYcData(ctx, req.EquipmentIds)
	yxList, _ := s.fetchYxData(ctx, req.EquipmentIds)
	//dtYxStatusMap := s.fetchYxDtStatusMap(ctx, req.EquipmentIds)
	tagList, _ := s.fetchHangTagData(ctx, graphId)
	remoteCtlSet, _ := s.fetchRemoteCtlData(ctx, status)
	snapName, _ := s.fetchSnapName(ctx, graphId)

	// ---------- 事务内完成所有落库（对应Java @Transactional） ----------
	sectionId := utils.NewUUID()
	now := time.Now()
	timeStr := now.Format("2006-01-02 15:04:05")
	sectionRecord := &api.SectionRecord{
		SectionId:         sectionId,
		SectionName:       feederName,
		SectionDesc:       timeStr + ":" + feederName + "序列控制手动创建断面",
		RelatedAccident:   timeStr + ":" + feederName + "序列控制手动创建断面",
		AccidentStartTime: &now,
		AccidentEndTime:   ptrTime(now.Add(30 * 24 * time.Hour)),
		GenerateType:      sectionGenerateTypeManual,
		GraphId:           graphId,
		FeederId:          feederId,
	}

	// 基础数据记录：仅保存实际查询到数据的数据类型（遥信/遥测/遥控封锁(实时) + 挂牌 + 拓扑(模型)）
	var sectionDataList []*api.SectionData
	if len(yxList) > 0 {
		sectionDataList = append(sectionDataList, buildSectionData(sectionId, feederName+"遥信数据", sectionDataTypeRealTime, now, graphId, feederId))
	}
	if len(ycList) > 0 {
		sectionDataList = append(sectionDataList, buildSectionData(sectionId, feederName+"遥测数据", sectionDataTypeRealTime, now, graphId, feederId))
	}
	if len(remoteCtlSet) > 0 {
		sectionDataList = append(sectionDataList, buildSectionData(sectionId, feederName+"遥控封锁", sectionDataTypeRealTime, now, graphId, feederId))
	}
	if len(tagList) > 0 {
		sectionDataList = append(sectionDataList, buildSectionData(sectionId, feederName+"挂牌数据", sectionDataTypeTag, now, graphId, feederId))
	}
	if snapName != "" {
		sectionDataList = append(sectionDataList, buildSectionData(sectionId, feederName+"拓扑数据", sectionDataTypeModel, now, graphId, feederId))
	}

	// 遥测数据映射（Java quirk：description为空时mridName存null，否则存mrid）
	var sectionYcDataList []*api.SectionYcData
	for _, ycData := range ycList {
		item := &api.SectionYcData{
			Id:            utils.NewUUID(),
			SectionId:     sectionId,
			Mrid:          ycData.Mrid,
			MridName:      ycData.Name,
			EquipmentName: ycData.EquipmentMrid,
			QualityCode:   ycData.DtQuality,
		}

		if ycData.UpdateTime != "" {
			ts, parseErr := strconv.ParseInt(ycData.UpdateTime, 10, 64)
			if parseErr != nil {
				return "", errors.WithCode(code.ErrBusinessCode, "遥测更新时间格式转换失败: %v", parseErr)
			}
			item.Time = ptrInt64(ts)
			item.TimeStr = ptrTime(time.UnixMilli(ts))
		}
		if ycData.DtValue != "" {
			val, parseErr := strconv.ParseFloat(ycData.DtValue, 64)
			if parseErr != nil {
				return "", errors.WithCode(code.ErrBusinessCode, "遥测采集值格式转换失败: %v", parseErr)
			}
			item.Value = ptrFloat64(val)
		}
		sectionYcDataList = append(sectionYcDataList, item)
	}

	// 遥信数据映射（遥锁状态：不存在时按false保存）
	var sectionYxDataList []*api.SectionYxData
	for _, yxData := range yxList {
		item := &api.SectionYxData{
			Id:            utils.NewUUID(),
			SectionId:     sectionId,
			Mrid:          yxData.Mrid,
			MridName:      yxData.Description,
			EquipmentName: yxData.EquipmentName,
			QualityCode:   yxData.DtQuality,
		}
		if yxData.UpdateTime != "" {
			ts, parseErr := strconv.ParseInt(yxData.UpdateTime, 10, 64)
			if parseErr != nil {
				return "", errors.WithCode(code.ErrBusinessCode, "遥信更新时间格式转换失败: %v", parseErr)
			}
			item.Time = ptrInt64(ts)
			item.TimeStr = ptrTime(time.UnixMilli(ts))
		}
		if yxData.DtValue != "" {
			val, parseErr := strconv.ParseFloat(yxData.DtValue, 64)
			if parseErr != nil {
				return "", errors.WithCode(code.ErrBusinessCode, "遥信采集值格式转换失败: %v", parseErr)
			}
			item.Value = ptrFloat64(val)
		}
		sectionYxDataList = append(sectionYxDataList, item)
	}

	// 挂牌数据映射
	var sectionHangTagList []*api.SectionDeviceHangTag
	for _, tagDTO := range tagList {
		sectionHangTagList = append(sectionHangTagList, &api.SectionDeviceHangTag{
			Id:            utils.NewUUID(),
			SectionId:     sectionId,
			EquipmentMrid: tagDTO.DeviceId,
			EquipmentName: tagDTO.DeviceName,
			TagTypeId:     tagDTO.Mrid,
			TagName:       tagDTO.TagName,
			Reason:        tagDTO.Reason,
			Operator:      tagDTO.Operator,
		})
	}

	// 遥控封锁数据映射
	var sectionRemoteCtlList []*api.SectionRemoteCtl
	for mrid := range remoteCtlSet {
		sectionRemoteCtlList = append(sectionRemoteCtlList, &api.SectionRemoteCtl{
			Id:        utils.NewUUID(),
			SectionId: sectionId,
			Mrid:      mrid,
			Status:    status,
		})
	}

	// 构造保存的数据类型列表
	var dataTypeList []string
	if len(sectionYcDataList) > 0 {
		dataTypeList = append(dataTypeList, "遥测")
	}
	if len(sectionYxDataList) > 0 {
		dataTypeList = append(dataTypeList, "遥信")
	}
	if len(sectionHangTagList) > 0 {
		dataTypeList = append(dataTypeList, "挂牌")
	}
	if len(sectionRemoteCtlList) > 0 {
		dataTypeList = append(dataTypeList, "遥控封锁")
	}
	if snapName != "" {
		dataTypeList = append(dataTypeList, "拓扑")
	}
	dataType := strings.Join(dataTypeList, "/")

	txErr := s.store.WithTransaction(func(tx store.Factory) error {
		// 保存主表
		if err := tx.SectionRecordRepository().Save(ctx, sectionRecord); err != nil {
			log.Error("保存断面记录失败", zap.Error(err))
			return errors.WithCode(code.ErrBusinessCode, "保存断面记录失败: %v", err)
		}
		log.Info("保存断面记录成功")
		// 保存基础数据记录（仅包含实际查询到数据的类型）
		if len(sectionDataList) > 0 {
			if err := tx.SectionDataRepository().SaveBatch(ctx, sectionDataList); err != nil {
				log.Error("保存断面数据失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存断面数据失败: %v", err)
			}
			log.Info("保存断面数据(SectionData)成功")
		} else {
			log.Info("无断面基础数据记录")
		}
		// 保存遥测数据
		if len(sectionYcDataList) > 0 {
			if err := tx.SectionYcDataRepository().SaveBatch(ctx, sectionYcDataList); err != nil {
				log.Error("保存遥测断面数据失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存遥测断面数据失败: %v", err)
			}
			log.Info("保存遥测断面数据成功")
		} else {
			log.Info("无遥测数据")
		}
		// 保存遥信数据
		if len(sectionYxDataList) > 0 {
			if err := tx.SectionYxDataRepository().SaveBatch(ctx, sectionYxDataList); err != nil {
				log.Error("保存遥信断面数据失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存遥信断面数据失败: %v", err)
			}
			log.Info("保存遥信断面数据成功")
		} else {
			log.Info("无遥信数据")
		}
		// 保存挂牌断面数据
		if len(sectionHangTagList) > 0 {
			if err := tx.SectionDeviceHangTagRepository().SaveBatch(ctx, sectionHangTagList); err != nil {
				log.Error("保存挂牌数据失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存挂牌数据失败: %v", err)
			}
			log.Info("保存设备挂牌断面数据成功")
		} else {
			log.Info("无挂牌数据")
		}
		// 保存遥控封锁数据
		if len(sectionRemoteCtlList) > 0 {
			if err := tx.SectionRemoteCtlRepository().SaveBatch(ctx, sectionRemoteCtlList); err != nil {
				log.Info("保存遥控封锁数据失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存遥控封锁数据失败: %v", err)
			}
			log.Info("断面遥控封锁记录已保存")
		} else {
			log.Info("无遥控封锁数据")
		}
		// 保存拓扑数据：快照名写入缓存
		if snapName != "" {
			if err := s.redisClientDB0.Set(ctx, sectionId+sectionSnapNameCachePrefix, snapName, sectionSnapNameCacheTTL).Err(); err != nil {
				log.Error("保存快照名缓存失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "保存快照名缓存失败: %v", err)
			}
		}
		// 更新断面数据类型
		if dataType != "" {
			if err := tx.SectionRecordRepository().UpdateDataType(ctx, sectionId, dataType); err != nil {
				log.Error("断面数据类型更新失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "断面数据类型更新失败: %v", err)
			}
			log.Info("断面数据类型更新成功")
		}
		// 将snapName更新到断面数据表中
		if snapName != "" {
			if err := tx.SectionDataRepository().UpdateOperationBySectionId(ctx, sectionId, snapName); err != nil {
				log.Error("snapName更新到断面数据表失败", zap.Error(err))
				return errors.WithCode(code.ErrBusinessCode, "snapName更新到断面数据表失败: %v", err)
			}
			log.Info("snapName已更新到断面数据表中")
		}
		return nil
	})
	if txErr != nil {
		return "", txErr
	}

	log.Info(fmt.Sprintf("手动保存断面成功，耗时: %v", time.Since(begin)))
	return sectionId, nil
}

// fetchYcData 查询遥测实时数据
func (s *sectionRecordService) fetchYcData(ctx context.Context, equipmentIds []string) ([]*hcapi.YcPageVo, error) {
	begin := time.Now()
	equipmentMrids := strings.Join(equipmentIds, ",")
	ycDataList, err := s.queryEquipmentService.GetDtYc(ctx, "", "", equipmentMrids, "", "")
	if err != nil {
		log.Error("调用配置服务-查询实时遥测数据异常", zap.Error(err))
		return nil, err
	}
	log.Info(fmt.Sprintf("查询遥测数据(getDtYc)，耗时： %v", time.Since(begin)))
	return ycDataList, nil
}

// fetchYxData 查询遥信实时数据
func (s *sectionRecordService) fetchYxData(ctx context.Context, equipmentIds []string) ([]*dataquery_api.YxPageVo, error) {
	begin := time.Now()
	equipmentMrids := strings.Join(equipmentIds, ",")
	yxDataList, err := s.queryEquipmentService.GetDtYx(ctx, "", "", equipmentMrids, "", "")
	if err != nil {
		log.Error("调用配置服务-查询实时遥信数据异常", zap.Error(err))
		return nil, err
	}
	log.Info(fmt.Sprintf("查询遥信数据(getDtYx)，耗时： %v", time.Since(begin)))
	return yxDataList, nil
}

//// fetchYxDtStatusMap 批量查询遥信封锁状态（对应Java realTimeDataDubbo.getAllDtYxStatus，异常时仅记录日志）
//func (s *sectionRecordService) fetchYxDtStatusMap(ctx context.Context, equipmentIds []string) map[string]bool {
//	dtYxStatusMap := make(map[string]bool)
//	statusList, err := s.queryEquipmentService.GetAllDtYxStatus(ctx, equipmentIds)
//	if err != nil {
//		log.Error("调用配置服务-查询实时遥信遥锁数据异常", zap.Error(err))
//		return dtYxStatusMap
//	}
//	for _, item := range statusList {
//		dtYxStatusMap[item.Mrid] = item.Lock
//	}
//	return dtYxStatusMap
//}

// fetchHangTagData 查询图上挂牌数据（对应Java newTagDubbo.queryTagsByGraphId，异常时仅记录日志）
func (s *sectionRecordService) fetchHangTagData(ctx context.Context, graphId string) ([]*dasbasicapi.BaseTagDeviceDTO, error) {
	tagList, err := s.newTagService.QueryTagsByGraphId(ctx, graphId)
	if err != nil {
		log.Error("调用运行操作服务-查询挂牌数据异常", zap.Error(err))
		return nil, err
	}
	return tagList, nil
}

// fetchRemoteCtlData 查询遥控封锁设备集合（对应Java secondaryRedisTemplate key=t_tmp_control_lock:{status}）
// 注意：该key与Java端序列化格式保持一致（JSON Set<string>）
func (s *sectionRecordService) fetchRemoteCtlData(ctx context.Context, status string) (map[string]struct{}, error) {
	remoteCtlSet := make(map[string]struct{})
	key := sectionTtmpControlLock + status
	val, err := s.redisClientDB1.Get(ctx, key).Result()
	if err != nil {
		return remoteCtlSet, nil
	}
	if val == "" {
		return remoteCtlSet, nil
	}
	var mridList []string
	if err := json.Unmarshal([]byte(val), &mridList); err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "Redis数据格式转换失败%v", err)
	}
	for _, mrid := range mridList {
		remoteCtlSet[mrid] = struct{}{}
	}
	return remoteCtlSet, nil
}

// fetchSnapName 导出拓扑快照（对应Java snapDubbo.exportSnapGraphToFile，异常时仅记录日志）
func (s *sectionRecordService) fetchSnapName(ctx context.Context, graphId string) (string, error) {
	snapName, err := s.snapService.ExportSnapGraphToFile(ctx, graphId)
	if err != nil {
		log.Error("保存拓扑断面失败", zap.Error(err))
		return "", err
	}
	return snapName, nil
}

// Status 断面状态（对应Java status）：快照名 → 构建开关遥信map → 断面遥信覆盖 → 快照岛着色
func (s *sectionRecordService) Status(ctx context.Context, sectionId string) ([]*dasgraphapi.IslandDTO, error) {
	if strings.TrimSpace(sectionId) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "sectionId不能为空")
	}

	// 1. 获取快照名：优先Redis缓存，兜底查t_section_data（data_type=MODEL的operation）
	snapName, _ := s.redisClientDB0.Get(ctx, sectionId+sectionSnapNameCachePrefix).Result()
	if strings.TrimSpace(snapName) == "" {
		snapName, _ = s.store.SectionDataRepository().GetOperationBySectionId(ctx, sectionId, sectionDataTypeModel)
	}
	if strings.TrimSpace(snapName) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到对应的断面拓扑数据，请重新保存断面重试")
	}

	// 2. 构建开关遥信基础数据（对应Java buildDeviceYxDataMap）
	deviceYxDataMap, err := s.buildDeviceYxDataMap(ctx, snapName)
	if err != nil {
		return nil, err
	}

	// 3. 用断面保存的开关位置遥信覆盖（对应Java like ":SwitchPos" 查询）
	sectionYxDataList, err := s.store.SectionYxDataRepository().GetSwitchPosBySectionId(ctx, sectionId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询断面遥信数据失败: %v", err)
	}
	for _, item := range sectionYxDataList {
		if _, ok := deviceYxDataMap[item.Mrid]; ok {
			value := "0"
			if item.Value != nil {
				// 对齐Java String.valueOf(value.intValue())：数值截断
				value = strconv.FormatInt(int64(*item.Value), 10)
			}
			deviceYxDataMap[item.Mrid] = &dasgraphapi.DeviceYxData{
				Mrid:    item.Mrid,
				Quality: "1",
				Value:   value,
			}
		}
	}

	// 4. 快照岛着色（对应Java colorDubbo.snapIslandColor）
	return s.snapService.SnapIslandColor(ctx, snapName, deviceYxDataMap)
}

// buildDeviceYxDataMap 构建快照中开关设备遥信map（对应Java buildDeviceYxDataMap）
// key = {开关id}:SwitchPos，value = {mrid, quality="1", value=closed?"1":"0"}
func (s *sectionRecordService) buildDeviceYxDataMap(ctx context.Context, snapName string) (map[string]*dasgraphapi.DeviceYxData, error) {
	switchIds, err := s.snapService.GetSwitchIdsFromSnap(ctx, snapName)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "调用图形服务-获取快照开关设备失败: %v", err)
	}
	snapGraph, err := s.snapService.GetSnapGraphFromFile(ctx, snapName)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "调用图形服务-读取快照图形失败: %v", err)
	}
	if snapGraph == nil || len(snapGraph.NodeIdMap) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未在拓扑图中找到对应的开关设备")
	}

	result := make(map[string]*dasgraphapi.DeviceYxData)
	for _, id := range switchIds {
		node, ok := snapGraph.NodeIdMap[id]
		if !ok || node == nil {
			continue
		}
		switchStatus := "0"
		if node.Closed {
			switchStatus = "1"
		}
		result[id+":SwitchPos"] = &dasgraphapi.DeviceYxData{
			Mrid:    id + ":SwitchPos",
			Quality: "1",
			Value:   switchStatus,
		}
	}
	if len(result) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未在拓扑图中找到对应的开关设备")
	}
	return result, nil
}

// GetYcDataList 获取断面遥测数据（对应Java SectionYcDataServiceImpl.getYcDataList：按sectionId全量查询）
func (s *sectionRecordService) GetYcDataList(ctx context.Context, sectionId string) ([]*api.SectionYcData, error) {
	if strings.TrimSpace(sectionId) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "sectionId不能为空")
	}
	return s.store.SectionYcDataRepository().GetBySectionId(ctx, sectionId)
}

// UpdateYxData 修改遥信数据（对应Java SectionYxDataServiceImpl.updateYxData）
// 校验更新值非空 → 按条件查询确认记录存在 → 按sectionId+mrid更新value/qualityCode
func (s *sectionRecordService) UpdateYxData(ctx context.Context, req *api.SectionYxDataDTO) (bool, error) {
	if req == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	if req.Value == nil && req.QualityCode == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "更新值不能为空")
	}

	// 先按查询条件确认存在要修改的记录
	list, err := s.store.SectionYxDataRepository().ListByCondition(ctx, req)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "查询遥信断面数据失败: %v", err)
	}
	if len(list) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "未找到要修改的遥信断面记录")
	}

	result, err := s.store.SectionYxDataRepository().UpdateValueAndQuality(ctx, req.SectionId, req.Mrid, req.Value, req.QualityCode)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "修改遥信断面数据失败: %v", err)
	}
	return result, nil
}

// GetYxData 查询遥信数据（对应Java SectionYxDataServiceImpl.getYxData：按条件查询，结果必须唯一）
func (s *sectionRecordService) GetYxData(ctx context.Context, req *api.SectionYxDataDTO) (*api.SectionYxData, error) {
	if req == nil || strings.TrimSpace(req.SectionId) == "" || strings.TrimSpace(req.Mrid) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	list, err := s.store.SectionYxDataRepository().ListByCondition(ctx, req)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询遥信断面数据失败: %v", err)
	}
	if len(list) > 1 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该遥信断面查询结果有多条")
	}
	if len(list) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到该遥信断面记录")
	}
	return list[0], nil
}

// GetSectionDeviceHangTagList 获取设备挂牌断面数据列表
// 对应Java SectionDeviceHangTagImpl.getSectionDeviceHangTagList：按sectionId+equipmentMrid精确查询
func (s *sectionRecordService) GetSectionDeviceHangTagList(ctx context.Context, req *api.DeviceHangTagDTO) ([]*api.SectionDeviceHangTag, error) {
	if req == nil || strings.TrimSpace(req.SectionId) == "" || strings.TrimSpace(req.EquipmentMrid) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "断面id和设备Mrid不能为空!")
	}
	list, err := s.store.SectionDeviceHangTagRepository().GetBySectionIdAndEquipmentMrid(ctx, req.SectionId, req.EquipmentMrid)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询设备挂牌断面数据失败: %v", err)
	}
	return list, nil
}

// DeleteSection 删除断面
// 实际落库的6张表：主表、数据记录、遥测、遥信、挂牌、遥控封锁
func (s *sectionRecordService) DeleteSection(ctx context.Context, sectionId string) (bool, error) {
	// 1. 参数校验
	if strings.TrimSpace(sectionId) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "sectionId不能为空")
	}

	// 2. 清理Redis中该断面的缓存（对应Java redisTemplate.keys(sectionId+":*")）
	cacheKeys, err := s.redisClientDB0.Keys(ctx, sectionId+":*").Result()
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "查询断面缓存失败: %v", err)
	}
	if len(cacheKeys) > 0 {
		if err := s.redisClientDB0.Del(ctx, cacheKeys...).Err(); err != nil {
			return false, errors.WithCode(code.ErrBusinessCode, "删除断面缓存失败: %v", err)
		}
	}

	// 3. 事务内多表删除：先关联表，最后主表（对齐Java deleteSection SQL顺序）
	err = s.store.WithTransaction(func(txStore store.Factory) error {
		if err := txStore.SectionDataRepository().DeleteBySectionId(ctx, sectionId); err != nil {
			return err
		}
		if err := txStore.SectionYcDataRepository().DeleteBySectionId(ctx, sectionId); err != nil {
			return err
		}
		if err := txStore.SectionYxDataRepository().DeleteBySectionId(ctx, sectionId); err != nil {
			return err
		}
		if err := txStore.SectionDeviceHangTagRepository().DeleteBySectionId(ctx, sectionId); err != nil {
			return err
		}
		if err := txStore.SectionRemoteCtlRepository().DeleteBySectionId(ctx, sectionId); err != nil {
			return err
		}
		return txStore.SectionRecordRepository().DeleteBySectionId(ctx, sectionId)
	})
	if err != nil {
		log.Error("删除断面失败", zap.String("sectionId", sectionId), zap.Error(err))
		return false, errors.WithCode(code.ErrBusinessCode, "删除断面失败: %v", err)
	}
	return true, nil
}

// buildSectionData 构造断面基础数据记录
func buildSectionData(sectionId, dataName, dataType string, saveTime time.Time, graphId, feederId string) *api.SectionData {
	saveTimeCopy := saveTime
	return &api.SectionData{
		DataId:    utils.NewUUID(),
		DataName:  dataName,
		SectionId: sectionId,
		DataType:  dataType,
		SaveTime:  &saveTimeCopy,
		GraphId:   graphId,
		FeederId:  feederId,
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func ptrInt64(v int64) *int64 {
	return &v
}

func ptrFloat64(v float64) *float64 {
	return &v
}
