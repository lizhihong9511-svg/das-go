package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"gorm.io/gorm"
)

type topoGraphRepository struct {
	db *gorm.DB
}

func newTopoGraphRepository(ds *datastore) store.TopoGraphRepository {
	return &topoGraphRepository{
		db: ds.db,
	}
}
func (r *topoGraphRepository) List(ctx context.Context, filter map[string]interface{}) ([]*ttopograph.TTopoGraph, error) {
	var list []*ttopograph.TTopoGraph
	query := r.db.WithContext(ctx).
		Table((&ttopograph.TTopoGraph{}).TableName()).
		Where("del_tag = 0")
	for key, val := range filter {
		query.Where(key+" = ?", val)
	}
	err := query.Find(&list).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return list, nil
}
func (r *topoGraphRepository) GetByIds(ctx context.Context, ids []int64) ([]*ttopograph.TTopoGraph, error) {
	var list []*ttopograph.TTopoGraph
	err := r.db.WithContext(ctx).
		Where("id IN ? AND del_tag = 0", ids).
		Find(&list).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return list, nil
}
func (r *topoGraphRepository) Page(ctx context.Context, filter *api.TopoGraphReq, directoryIds []string) ([]*ttopograph.TTopoGraph, int64, error) {
	query := r.db.WithContext(ctx)
	if filter.GraphStatus != nil && *filter.GraphStatus != "" {
		query = query.Where("graph_status = ?", filter.GraphStatus)
	}
	if filter.GraphName != nil && *filter.GraphName != "" {
		query = query.Where("graph_name LIKE ?", "%"+*filter.GraphName+"%")
	}
	if len(directoryIds) != 0 {
		// 该目录下的所有子目录
		query = query.Where("directory_id in ?", directoryIds)
	}
	// 获取总数
	var total int64
	if err := query.Table((&ttopograph.TTopoGraph{}).TableName()).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	// 查询数据
	var records []*ttopograph.TTopoGraph
	pageIdx := int64(filter.PageIndex)
	pageSize := int64(filter.PageSize)
	pageConf := gormutil.GetLimitAndOffset(&pageIdx, &pageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("update_time desc").
		Find(&records).Error; err != nil {
		return nil, 0, errors.WithStack(err)
	}
	return records, total, nil
}

func (r *topoGraphRepository) CountByDirectoryId(ctx context.Context, directoryId int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&ttopograph.TTopoGraph{}).
		Where("directory_id = ?", directoryId).
		Count(&count).Error
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return count, nil
}

func (r *topoGraphRepository) DelGraph(ctx context.Context, graphId int64) (bool, error) {
	result := r.db.WithContext(ctx).
		Where("id = ?", graphId).
		Delete(&ttopograph.TTopoGraph{})
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected >= 0, nil
}

func (r *topoGraphRepository) DelGraphs(ctx context.Context, graphIds []string) (bool, error) {
	result := r.db.WithContext(ctx).
		Where("id IN ?", graphIds).
		Delete(&ttopograph.TTopoGraph{})
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected >= 0, nil
}

func (r *topoGraphRepository) GetByGraphName(ctx context.Context, graphName string) (*ttopograph.TTopoGraph, error) {
	var list []*ttopograph.TTopoGraph
	err := r.db.WithContext(ctx).
		Where("graph_name = ?", graphName).
		Order("id desc").
		Limit(1).
		Find(&list).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}

func (r *topoGraphRepository) UpdateById(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&ttopograph.TTopoGraph{}).
		Where("id = ?", entity.ID).
		Updates(entity)

	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected > 0, nil
}

func (r *topoGraphRepository) Save(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error) {
	if entity.ID == 0 {
		entity.ID = int64(idutil.GetIntID())
	}
	result := r.db.WithContext(ctx).Create(entity)
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected > 0, nil
}
func (r *topoGraphRepository) SaveBatch(ctx context.Context, entities []*ttopograph.TTopoGraph) error {
	result := r.db.WithContext(ctx).Create(entities)
	if result.Error != nil {
		return errors.WithStack(result.Error)
	}
	return nil
}
func (r *topoGraphRepository) GetById(ctx context.Context, id int64) (*ttopograph.TTopoGraph, error) {
	var entity ttopograph.TTopoGraph
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&entity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.WithStack(err)
	}
	return &entity, nil
}
