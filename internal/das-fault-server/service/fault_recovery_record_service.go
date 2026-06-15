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

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// FaultRecoveryRecordService 故障自愈记录服务接口
type FaultRecoveryRecordService interface {
	QueryFaultRecoveryRecordPage(ctx context.Context, dto *api.FaultRecoveryRecordPageReqDTO, region string) (*PageResult[*api.FaultRecoveryRecordDTO], error)
	QueryExecutingRecoveryRecordList(ctx context.Context, region string) ([]*api.FaultRecoveryRecordDTO, error)
	CreateFaultRecoveryRecord(ctx context.Context, graphId, tripEquipId string,
		faultInfoDTO *api.FaultInfoDTO, protectInfoDevIDs []string, faultType enums.FaultRecoveryTypeEnum) error
}

type faultRecoveryRecordService struct {
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository
	redisClientDB1          *redis.Client
}

func newFaultRecoveryRecordService(
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
) *faultRecoveryRecordService {
	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		log.Error("init redis db1 failed", zap.Error(err))
	}
	return &faultRecoveryRecordService{
		faultRecoveryRecordRepo: faultRecoveryRecordRepo,
		redisClientDB1:          redisDB1,
	}
}

// QueryFaultRecoveryRecordPage 分页查询故障自愈记录
func (s *faultRecoveryRecordService) QueryFaultRecoveryRecordPage(
	ctx context.Context,
	dto *api.FaultRecoveryRecordPageReqDTO,
	region string,
) (*PageResult[*api.FaultRecoveryRecordDTO], error) {
	conds := buildFaultRecoveryRecordQueryConds(dto, region)

	list, total, err := s.faultRecoveryRecordRepo.Page(ctx, dto.PageIndex, dto.PageSize, conds...)
	if err != nil {
		return nil, fmt.Errorf("分页查询故障自愈记录失败: %w", err)
	}

	dtoList := make([]*api.FaultRecoveryRecordDTO, 0, len(list))
	for _, record := range list {
		dtoList = append(dtoList, convertToFaultRecoveryRecordDTO(record))
	}

	return &PageResult[*api.FaultRecoveryRecordDTO]{
		List:     dtoList,
		Total:    total,
		Page:     int64(dto.PageIndex),
		PageSize: int64(dto.PageSize),
	}, nil
}

// QueryExecutingRecoveryRecordList 查询执行中的自愈记录
func (s *faultRecoveryRecordService) QueryExecutingRecoveryRecordList(
	ctx context.Context,
	region string,
) ([]*api.FaultRecoveryRecordDTO, error) {
	list, err := s.faultRecoveryRecordRepo.ListExecuting(ctx, region)
	if err != nil {
		return nil, fmt.Errorf("查询执行中自愈记录失败: %w", err)
	}

	dtoList := make([]*api.FaultRecoveryRecordDTO, 0, len(list))
	for _, record := range list {
		dtoList = append(dtoList, convertToFaultRecoveryRecordDTO(record))
	}

	return dtoList, nil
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
		return fmt.Errorf("参数错误,图id/设备id为空")
	}
	faultId := faultInfoDTO.FaultID
	if faultId == "" {
		return fmt.Errorf("faultId为空")
	}
	feederId := faultInfoDTO.FeederID
	regionId := faultInfoDTO.RegionId
	redisClient := s.redisClientDB1
	faultRecord := utils.GetSingleFaultRecordTable(ctx, faultId, redisClient)

	dasGraphHttpClient := dasclient.NewDasGraphHttpClient()
	// 查询节点间topo关系
	proDevNodeMap, err := dasGraphHttpClient.TopoAnalysisService().QueryNodeMapByIds(protectInfoDevIDs)
	if proDevNodeMap == nil || err != nil {
		return fmt.Errorf("查询节点间topo关系失败: %w", err)
	}
	// 获取故障开关信息
	yfkHttpClient := yfkclient.NewYfkHttpClient()
	faultEquipmentInfo, err := yfkHttpClient.EquipmentService().ListVo(tripEquipId)
	if faultEquipmentInfo == nil || err != nil {
		return fmt.Errorf("获取故障开关信息失败: %w", err)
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
	parseTime, err := time.Parse("2006-01-02 15:04:05", faultTime)
	if err != nil {
		return fmt.Errorf("解析故障时间失败: %w", err)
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
		CreateTime:       parseTime,
		InversionStatus:  "UN_EXECUTE",
	}
	err = s.faultRecoveryRecordRepo.CreateFaultRecoveryRecord(ctx, &faultRecoveryRecord)
	if err != nil {
		return fmt.Errorf("创建故障自愈记录失败: %w", err)
	}
	return nil
}

// convertToFaultRecoveryRecordDTO Entity 转 DTO
func convertToFaultRecoveryRecordDTO(record *api.FaultRecoveryRecord) *api.FaultRecoveryRecordDTO {
	if record == nil {
		return nil
	}

	return &api.FaultRecoveryRecordDTO{
		FaultId:         record.FaultId,
		RecordNumber:    record.RecordNumber,
		CreateTime:      record.CreateTime.Format("2006-01-02 15:04:05.000"),
		ErrorMessage:    record.ErrorMessage,
		StartCondition:  record.StartCondition,
		SnapName:        record.SnapName,
		GraphName:       record.GraphName,
		GraphId:         fmt.Sprintf("%d", record.GraphId),
		RegionId:        record.RegionId,
		FeederId:        record.FeederId,
		OperateResult:   record.OperateResult,
		ExecuteMethod:   record.ExecuteMethod.String(),
		FaultTypeEnum:   record.FaultTypeEnum,
		FeederName:      record.FeederName,
		StationName:     record.StationName,
		StationId:       record.StationId,
		TripGateId:      record.TripGateId,
		InversionStatus: record.InversionStatus,
	}
}

// formatTime 格式化时间
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05.000")
}
