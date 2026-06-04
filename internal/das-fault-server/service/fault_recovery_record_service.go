package service

/**
 * @author yangdingming
 * @description 故障自愈记录服务
 * @date 2024/7/25 15:21
 */

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"gorm.io/gorm"
)

// FaultRecoveryRecordService 故障自愈记录服务接口
type FaultRecoveryRecordService interface {
	QueryFaultRecoveryRecordPage(ctx context.Context, dto *api.FaultRecoveryRecordPageReqDTO, region string) (*PageResult[*api.FaultRecoveryRecordDTO], error)
	QueryExecutingRecoveryRecordList(ctx context.Context, region string) ([]*api.FaultRecoveryRecordDTO, error)
}

type faultRecoveryRecordService struct {
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository
}

func newFaultRecoveryRecordService(
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
) *faultRecoveryRecordService {
	return &faultRecoveryRecordService{
		faultRecoveryRecordRepo: faultRecoveryRecordRepo,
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
