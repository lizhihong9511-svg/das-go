// @File history_operate_service.go
// @Description 历史操作记录服务实现
// @Author  liuweihao
// @Create  2026/09/23

package service

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/das-go/internal/pkg/response"
	"gorm.io/gorm"
)

// HistoryOperateService 历史操作记录服务接口
type HistoryOperateService interface {
	GetHistoryOperatePage(ctx context.Context, token, status string, dto *api.HistoryOperateQueryDTO) (interface{}, error)
	GetHistoryOperateList(ctx context.Context, token, status string, dto *api.HistoryOperateQueryDTO) ([]*api.HistoryOperateVO, error)
	GetHistoryOperateById(ctx context.Context, token, status, id string) (*api.HistoryOperateVO, error)
}

type historyOperateService struct {
	repo store.HistoryOperateRepository
}

func newHistoryOperateService(repo store.HistoryOperateRepository) HistoryOperateService {
	return &historyOperateService{repo: repo}
}

func (s *historyOperateService) GetHistoryOperatePage(ctx context.Context, token, status string, dto *api.HistoryOperateQueryDTO) (interface{}, error) {
	if dto == nil || dto.SubregionMrid == "" {
		return nil, fmt.Errorf("子区域MRID为空")
	}

	pageIndex := dto.PageIndex
	pageSize := dto.PageSize
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	conds := buildQueryConditions(status, dto)
	list, total, err := s.repo.Page(ctx, pageIndex, pageSize, conds...)
	if err != nil {
		return nil, err
	}

	vos := make([]*api.HistoryOperateVO, 0, len(list))
	for _, record := range list {
		vos = append(vos, convertToVO(record))
	}

	return response.WrapDasResponsePage(vos, pageIndex, pageSize, int(total)), nil
}

func (s *historyOperateService) GetHistoryOperateList(ctx context.Context, token, status string, dto *api.HistoryOperateQueryDTO) ([]*api.HistoryOperateVO, error) {
	if dto == nil || dto.SubregionMrid == "" {
		return nil, fmt.Errorf("子区域MRID为空")
	}

	conds := buildQueryConditions(status, dto)
	listLength := dto.ListLength
	if listLength <= 0 {
		listLength = 10000
	}
	conds = append(conds, func(db *gorm.DB) *gorm.DB {
		return db.Limit(listLength)
	})

	list, err := s.repo.List(ctx, conds...)
	if err != nil {
		return nil, err
	}

	vos := make([]*api.HistoryOperateVO, 0, len(list))
	for _, record := range list {
		vos = append(vos, convertToVO(record))
	}

	return vos, nil
}

func (s *historyOperateService) GetHistoryOperateById(ctx context.Context, token, status, id string) (*api.HistoryOperateVO, error) {
	if id == "" {
		return nil, fmt.Errorf("ID为空")
	}

	record, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	return convertToVO(record), nil
}

func buildQueryConditions(status string, dto *api.HistoryOperateQueryDTO) []func(*gorm.DB) *gorm.DB {
	conds := make([]func(*gorm.DB) *gorm.DB, 0)

	if dto.BeginTime != "" && dto.EndTime != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("operate_time BETWEEN ? AND ?", dto.BeginTime, dto.EndTime)
		})
	}

	if dto.EquipmentMrid != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("equipment_mrid = ?", dto.EquipmentMrid)
		})
	}

	if dto.StationMrid != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("station_mrid = ?", dto.StationMrid)
		})
	}

	if dto.FeederMrid != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("feeder_id = ?", dto.FeederMrid)
		})
	}

	if dto.Operator != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("operator LIKE ?", "%"+dto.Operator+"%")
		})
	}

	if dto.Type != "" {
		operateType := enums.GetByCode(dto.Type)
		if operateType != nil {
			conds = append(conds, func(db *gorm.DB) *gorm.DB {
				return db.Where("type = ?", operateType.Value)
			})
		}
	}

	conds = append(conds, func(db *gorm.DB) *gorm.DB {
		return db.Where("subregion_mrid = ?", dto.SubregionMrid)
	})

	if status != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", status)
		})
	}

	conds = append(conds, func(db *gorm.DB) *gorm.DB {
		return db.Order("operate_time DESC")
	})

	return conds
}

func convertToVO(record *model.HistoryOperate) *api.HistoryOperateVO {
	vo := &api.HistoryOperateVO{
		Id:                 record.Id,
		Mrid:               record.Mrid,
		Name:               record.Name,
		Operator:           record.Operator,
		Content:            record.Content,
		EquipmentMrid:      record.EquipmentMrid,
		EquipmentName:      record.EquipmentName,
		StationMrid:        record.StationMrid,
		StationName:        record.StationName,
		FeederId:           record.FeederId,
		FeederName:         record.FeederName,
		GraphId:            record.GraphId,
		GraphName:          record.GraphName,
		Reason:             record.Reason,
		Value:              record.Value,
		EquipmentType:      record.EquipmentType,
		EquipmentSmallType: record.EquipmentSmallType,
		TagId:              record.TagId,
		TagName:            record.TagName,
		TagTypeId:          record.TagTypeId,
		TagTypeName:        record.TagTypeName,
	}

	// 操作类型映射
	if record.Type != 0 {
		operateType := enums.GetByValue(record.Type)
		if operateType != nil {
			vo.Type = operateType.Code
		}
	}

	// 时间格式化
	if record.OperateTime != nil {
		vo.OperateTime = record.OperateTime.Format("2006-01-02 15:04:05")
	}

	return vo
}
