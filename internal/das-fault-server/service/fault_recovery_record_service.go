package service

/**
 * @author yangdingming
 * @description 故障自愈记录服务
 * @date 2024/7/25 15:21
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// FaultRecoveryRecordService 故障自愈记录服务接口
type FaultRecoveryRecordService interface {
	QueryFaultRecoveryRecordPage(ctx context.Context, dto *api.FaultRecoveryRecordPageReqDTO, region string) ([]*api.FaultRecoveryRecordDTO, int, error)
	QueryExecutingRecoveryRecordList(ctx context.Context, region string) ([]*api.FaultRecoveryRecordDTO, error)
	CreateFaultRecoveryRecord(ctx context.Context, graphId, tripEquipId string,
		faultInfoDTO *api.FaultInfoDTO, protectInfoDevIDs []string, faultType enums.FaultRecoveryTypeEnum) error
	CreateFaultRecoveryRecord2(ctx context.Context, graphId, tripEquipId string,
		faultInfoDTO *api.FaultInfoDTO, yxDataList []*api.YxItem, faultType enums.FaultRecoveryTypeEnum) error
}

type faultRecoveryRecordService struct {
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository
	redisClientDB1          *redis.Client
	faBasicFunction         *FaBasicFunction
}

func newFaultRecoveryRecordService(
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	faBasicFunction *FaBasicFunction,
) *faultRecoveryRecordService {
	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		log.Error("init redis db1 failed", zap.Error(err))
	}
	return &faultRecoveryRecordService{
		faultRecoveryRecordRepo: faultRecoveryRecordRepo,
		redisClientDB1:          redisDB1,
		faBasicFunction:         faBasicFunction,
	}
}

// QueryFaultRecoveryRecordPage 分页查询故障自愈记录
//
// region 过滤值以 dto.RegionId（请求体业务字段）为准，缺失时回退到传输层 header。
// 历史实现只认 header，导致调用方在 body 里传 regionId 被静默丢弃。
func (s *faultRecoveryRecordService) QueryFaultRecoveryRecordPage(
	ctx context.Context,
	dto *api.FaultRecoveryRecordPageReqDTO,
	region string,
) ([]*api.FaultRecoveryRecordDTO, int, error) {
	conds := buildFaultRecoveryRecordQueryConds(dto, resolveRegion(dto.RegionId, region))

	list, total, err := s.faultRecoveryRecordRepo.Page(ctx, dto.PageIndex, dto.PageSize, conds...)
	if err != nil {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "分页查询故障自愈记录失败: %v", err)
	}

	dtoList := make([]*api.FaultRecoveryRecordDTO, 0, len(list))
	for _, record := range list {
		dtoList = append(dtoList, convertToFaultRecoveryRecordDTO(record))
	}

	return dtoList, int(total), nil
}

// QueryExecutingRecoveryRecordList 查询执行中的自愈记录
func (s *faultRecoveryRecordService) QueryExecutingRecoveryRecordList(
	ctx context.Context,
	region string,
) ([]*api.FaultRecoveryRecordDTO, error) {
	list, err := s.faultRecoveryRecordRepo.ListExecuting(ctx, region)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询执行中自愈记录失败: %v", err)
	}

	dtoList := make([]*api.FaultRecoveryRecordDTO, 0, len(list))
	for _, record := range list {
		dtoList = append(dtoList, convertToFaultRecoveryRecordDTO(record))
	}

	return dtoList, nil
}

// resolveRegion 确定区域过滤值：优先请求体中的业务字段 RegionId，
// 为空时回退到 header（兼容仅透传 header、body 不带 regionId 的既有调用方）。
//
// 注意：t_fault_recovery_record.region_id 落库写的是 subregion mrid
// （见 task/fault_trip_task.go 中 FaultInfoDTO.RegionId = subregionMrid），
// 所以调用方传进来的 RegionId 语义上就是子区域标识，与本列直接对齐。
func resolveRegion(dtoRegionId, headerRegion string) string {
	if v := strings.TrimSpace(dtoRegionId); v != "" {
		return v
	}
	return strings.TrimSpace(headerRegion)
}

// buildFaultRecoveryRecordQueryConds 构建分页查询条件
func buildFaultRecoveryRecordQueryConds(
	dto *api.FaultRecoveryRecordPageReqDTO,
	region string,
) []func(*gorm.DB) *gorm.DB {
	var conds []func(*gorm.DB) *gorm.DB

	// 操作结果
	if dto.OperateResult != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("operate_result = ?", dto.OperateResult)
		})
	}

	// 故障线路id
	if dto.FeederId != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("feeder_id = ?", dto.FeederId)
		})
	}

	// 变电站id
	if dto.StationId != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("station_id = ?", dto.StationId)
		})
	}

	// 区域ID
	conds = append(conds, func(db *gorm.DB) *gorm.DB {
		return db.Where("region_id = ?", region)
	})

	// 故障来源类型
	conds = append(conds, func(db *gorm.DB) *gorm.DB {
		return db.Where("fault_type = ?", dto.FaultRecoveryTypeEnum)
	})

	// 设备名称模糊查询（跳闸开关名称）
	if strings.TrimSpace(dto.FaultDevice) != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("trip_gate_name LIKE ?", "%"+dto.FaultDevice+"%")
		})
	}

	if strings.TrimSpace(dto.FaultDeviceId) != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("trip_gate_id = ?", dto.FaultDeviceId)
		})
	}

	// 开始时间
	if strings.TrimSpace(dto.BeginTime) != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("create_time >= ?", dto.BeginTime)
		})
	}

	// 结束时间
	if strings.TrimSpace(dto.EndTime) != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("create_time <= ?", dto.EndTime)
		})
	}

	return conds
}

func (s *faultRecoveryRecordService) CreateFaultRecoveryRecord(ctx context.Context, graphId, tripEquipId string,
	faultInfoDTO *api.FaultInfoDTO, protectInfoDevIDs []string, faultType enums.FaultRecoveryTypeEnum) error {

	if graphId == "" || tripEquipId == "" {
		return errors.WithCode(code.ErrBusinessCode, "参数错误,图id/设备id为空")
	}
	faultId := faultInfoDTO.FaultID
	if faultId == "" {
		return errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	feederId := faultInfoDTO.FeederID
	regionId := faultInfoDTO.RegionId
	faultRecord, recErr := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if recErr != nil {
		faultRecord = nil
	}
	if faultRecord == nil {
		return errors.WithCode(code.ErrBusinessCode, "faultRecord为空,faultId:%s", faultId)
	}

	dasGraphHttpClient := dasclient.NewDasGraphHttpClient()
	// 查询节点间topo关系
	proDevNodeMap, err := dasGraphHttpClient.TopoAnalysisService().QueryNodeMapByIds(ctx, protectInfoDevIDs)
	if proDevNodeMap == nil || err != nil {
		return errors.WithCode(code.ErrBusinessCode, "查询节点间topo关系失败: %v", err)
	}
	// 获取故障开关信息
	yfkHttpClient := yfkclient.NewYfkHttpClient()

	faultEquipmentInfo, err := yfkHttpClient.EquipmentService().ListVo(ctx, tripEquipId)
	if err != nil {
		log.Error("通过配置服务-获取故障开关信息失败", zap.Error(err))
	}
	if faultEquipmentInfo == nil {
		node, err := dasGraphHttpClient.TopoAnalysisService().QuerySingleNode(ctx, tripEquipId)
		if err != nil {
			return errors.WithCode(code.ErrBusinessCode, "查询节点信息失败: %v", err)
		}
		faultEquipmentInfo = &equipment.EquipmentPageVO{
			Mrid: node.ID,
			Name: node.Name,
		}
		log.Info("通过拓扑服务-查询节点信息成功（QuerySingleNode）", zap.String("Mrid", node.ID), zap.String("Name", node.Name))
	}

	// 1. 遍历保护开关，构建 保护动作 判定依据
	var judgeBasisItemDTOList []api.JudgeBasisItemDTO
	now := time.Now().Format("2006-01-02 15:04:05")
	for _, node := range proDevNodeMap {
		judgeBasisItemDTOList = append(judgeBasisItemDTOList, api.JudgeBasisItemDTO{
			Time:       now,
			SignalType: enums.SignalProtectAction,
			DeviceId:   node.ID,
			DeviceName: node.Name,
		})
	}

	judgeBasisItemDTOList = append(judgeBasisItemDTOList, api.JudgeBasisItemDTO{
		Time:       now,
		SignalType: enums.SignalBreakerOpen,
		DeviceId:   faultEquipmentInfo.Mrid,
		DeviceName: faultEquipmentInfo.Name,
	})
	startCondition := faultRecord.Protype
	// 跳闸描述
	faTripDesc := fmt.Sprintf("%s %s跳闸", faultRecord.HappenTime, faultRecord.TripEquipmentName)
	faultTypeEnum := enums.FaultTypeTrip
	if faultRecord.KeepClose == 1 {
		faultTypeEnum = enums.FaultTypeTransient
	}

	faultTime := faultInfoDTO.FaultList[0].Datetime
	parseTime, err := time.Parse("2006-01-02 15:04:05.000", faultTime)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "解析故障时间失败: %v", err)
	}

	intGraphId, _ := strconv.ParseUint(graphId, 10, 64)
	judgeBasisJSON, _ := json.Marshal(judgeBasisItemDTOList)

	faultRecoveryRecord := api.FaultRecoveryRecord{
		FaultId:          faultId,
		RecordNumber:     faultRecord.RecordID,
		ErrorMessage:     faTripDesc,
		StartCondition:   startCondition,
		SnapName:         faultRecord.AreaDescribe,
		RegionId:         regionId,
		StationId:        faultRecord.StationID,
		StationName:      faultRecord.StationName,
		FeederId:         feederId,
		FeederName:       faultRecord.FeederName,
		GraphId:          intGraphId,
		OperateResult:    enums.OperateResultUnExecute,
		ExecuteMethod:    enums.ExecuteMethodAutomatic,
		TripGateId:       faultEquipmentInfo.Mrid,
		TripGateName:     faultEquipmentInfo.Name,
		OperationVersion: 1,
		FaultType:        faultType,
		FaultTypeEnum:    faultTypeEnum,
		JudgeBasisJson:   string(judgeBasisJSON),
		CreateTime:       &parseTime,
	}
	err = s.faultRecoveryRecordRepo.CreateFaultRecoveryRecord(ctx, &faultRecoveryRecord)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "创建故障自愈记录失败: %v", err)
	}
	return nil
}

// CreateFaultRecoveryRecord2 创建故障自愈记录（对应 Java createFaultRecoveryRecord2）。
// 与 CreateFaultRecoveryRecord 的差异：判定依据中保护动作的时间取遥信真实信号时间
// （yxItem.LastTime），断路器分闸时间取故障记录的 happentime；并将判定依据同步写入
// Redis（FA_JUDGE_SIGNAL+faultId，有效期180天）。
func (s *faultRecoveryRecordService) CreateFaultRecoveryRecord2(ctx context.Context, graphId, tripEquipId string,
	faultInfoDTO *api.FaultInfoDTO, yxDataList []*api.YxItem, faultType enums.FaultRecoveryTypeEnum) error {

	if graphId == "" {
		return errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	faultId := faultInfoDTO.FaultID
	if faultId == "" {
		return errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	if tripEquipId == "" {
		log.Error("tripSwitchId为空")
	}
	if len(yxDataList) == 0 {
		log.Error("yxDataList为空", zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "保护信号为空")
	}
	redisClient := s.redisClientDB1
	faultRecord, recErr := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if recErr != nil {
		faultRecord = nil
	}
	if faultRecord == nil {
		return errors.WithCode(code.ErrBusinessCode, "faultRecord为空,faultId:%s", faultId)
	}

	// 保护信号归属设备ID集合
	protectionSwitchIds := make([]string, 0, len(yxDataList))
	for _, item := range yxDataList {
		if item != nil && item.EquipmentMrid != "" {
			protectionSwitchIds = append(protectionSwitchIds, item.EquipmentMrid)
		}
	}

	dasGraphHttpClient := dasclient.NewDasGraphHttpClient()
	// 查询保护开关节点信息
	proDevNodeMap, err := dasGraphHttpClient.TopoAnalysisService().QueryNodeMapByIds(ctx, protectionSwitchIds)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "查询保护开关节点信息失败: %v", err)
	}
	// 获取故障开关信息
	yfkHttpClient := yfkclient.NewYfkHttpClient()
	faultEquipmentInfo, err := yfkHttpClient.EquipmentService().ListVo(ctx, tripEquipId)
	if err != nil {
		log.Error("通过配置服务-获取故障开关信息失败", zap.Error(err))
	}
	if faultEquipmentInfo == nil {
		node, err := dasGraphHttpClient.TopoAnalysisService().QuerySingleNode(ctx, tripEquipId)
		if err != nil {
			return errors.WithCode(code.ErrBusinessCode, "查询节点信息失败: %v", err)
		}
		faultEquipmentInfo = &equipment.EquipmentPageVO{
			Mrid: node.ID,
			Name: node.Name,
		}
		log.Info("通过拓扑服务-查询节点信息成功（QuerySingleNode）", zap.String("Mrid", node.ID), zap.String("Name", node.Name))
	}

	// 构建判定依据：保护动作项使用遥信真实信号时间
	var judgeBasisItemDTOList []api.JudgeBasisItemDTO
	if len(proDevNodeMap) > 0 {
		for _, item := range yxDataList {
			if item == nil {
				continue
			}
			node := proDevNodeMap[item.EquipmentMrid]
			if node == nil {
				continue
			}
			judgeBasisItemDTOList = append(judgeBasisItemDTOList, api.JudgeBasisItemDTO{
				Time:       time.UnixMilli(item.LastTime).Format("2006-01-02 15:04:05.000"),
				SignalType: enums.SignalProtectAction,
				DeviceId:   item.EquipmentMrid,
				DeviceName: node.Name,
			})
		}
		// 断路器分闸项，时间取故障记录 happentime
		judgeBasisItemDTOList = append(judgeBasisItemDTOList, api.JudgeBasisItemDTO{
			Time:       faultRecord.HappenTime,
			SignalType: enums.SignalBreakerOpen,
			DeviceId:   faultEquipmentInfo.Mrid,
			DeviceName: faultEquipmentInfo.Name,
		})
	}
	if len(judgeBasisItemDTOList) > 0 {
		judgeBasisJSON, _ := json.Marshal(judgeBasisItemDTOList)
		// 判定依据存入Redis，有效期180天
		if err := redisClient.Set(ctx, constant.FA_JUDGE_SIGNAL+faultId, string(judgeBasisJSON), 180*24*time.Hour).Err(); err != nil {
			log.Error("判定依据写入Redis失败", zap.String("faultId", faultId), zap.Error(err))
		}
	}

	startCondition := faultRecord.Protype
	// 跳闸描述
	faTripDesc := fmt.Sprintf("%s %s跳闸", faultRecord.HappenTime, faultRecord.TripEquipmentName)
	faultTypeEnum := enums.FaultTypeTrip
	if faultRecord.KeepClose == 1 {
		faultTypeEnum = enums.FaultTypeTransient
	}

	faultTime := faultInfoDTO.FaultList[0].Datetime
	parseTime, err := time.Parse("2006-01-02 15:04:05.000", faultTime)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "解析故障时间失败: %v", err)
	}

	intGraphId, _ := strconv.ParseUint(graphId, 10, 64)
	judgeBasisJSON, _ := json.Marshal(judgeBasisItemDTOList)

	faultRecoveryRecord := api.FaultRecoveryRecord{
		FaultId:          faultId,
		RecordNumber:     faultRecord.RecordID,
		ErrorMessage:     faTripDesc,
		StartCondition:   startCondition,
		SnapName:         faultRecord.AreaDescribe,
		RegionId:         faultInfoDTO.RegionId,
		StationId:        faultRecord.StationID,
		StationName:      faultRecord.StationName,
		FeederId:         faultInfoDTO.FeederID,
		FeederName:       faultRecord.FeederName,
		GraphId:          intGraphId,
		OperateResult:    enums.OperateResultUnExecute,
		ExecuteMethod:    enums.ExecuteMethodAutomatic,
		TripGateId:       faultEquipmentInfo.Mrid,
		TripGateName:     faultEquipmentInfo.Name,
		OperationVersion: 1,
		FaultType:        faultType,
		FaultTypeEnum:    faultTypeEnum,
		JudgeBasisJson:   string(judgeBasisJSON),
		CreateTime:       &parseTime,
	}
	err = s.faultRecoveryRecordRepo.CreateFaultRecoveryRecord(ctx, &faultRecoveryRecord)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "创建故障自愈记录失败[createFaultRecoveryRecord2]: %v", err)
	}
	return nil
}

// convertToFaultRecoveryRecordDTO Entity 转 DTO
func convertToFaultRecoveryRecordDTO(record *api.FaultRecoveryRecord) *api.FaultRecoveryRecordDTO {
	if record == nil {
		return nil
	}

	return &api.FaultRecoveryRecordDTO{
		FaultId:        record.FaultId,
		RecordNumber:   record.RecordNumber,
		CreateTime:     record.CreateTime.Format("2006-01-02 15:04:05.000"),
		ErrorMessage:   record.ErrorMessage,
		StartCondition: record.StartCondition,
		SnapName:       record.SnapName,
		GraphName:      record.GraphName,
		GraphId:        fmt.Sprintf("%d", record.GraphId),
		RegionId:       record.RegionId,
		FeederId:       record.FeederId,
		OperateResult:  record.OperateResult,
		ExecuteMethod:  record.ExecuteMethod.String(),
		FaultTypeEnum:  record.FaultTypeEnum,
		FeederName:     record.FeederName,
		StationName:    record.StationName,
		StationId:      record.StationId,
		TripGateId:     record.TripGateId,
	}
}

// formatTime 格式化时间
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05.000")
}
