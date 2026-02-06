package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"gorm.io/gorm"
)

type topoGraphRepository struct {
	db *gorm.DB
}

func NewTopoGraphRepository(ds *datastore) store.TopoGraphRepository {
	return &topoGraphRepository{
		db: ds.db,
	}
}
func (r *topoGraphRepository) Page(ctx context.Context, filter *api.TopoGraphReq) ([]*ttopograph.TTopoGraph, int64, error) {
	query := r.db.WithContext(ctx)
	if filter.GraphStatus != nil && *filter.GraphStatus != "" {
		query = query.Where("graph_status = ?", filter.GraphStatus)
	}
	if filter.DirectoryID != nil && *filter.DirectoryID != "" {
		query = query.Where("directory_id = ?", filter.DirectoryID)
	}
	if filter.GraphName != nil && *filter.GraphName != "" {
		query = query.Where("graph_name LIKE ?", "%"+*filter.DirectoryID+"%")
	}
	// 获取总数
	var total int64
	if err := query.Table((&ttopograph.TTopoGraph{}).TableName()).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	// 查询数据
	var records []*ttopograph.TTopoGraph
	pageConf := gormutil.GetLimitAndOffset(filter.PageNo, filter.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("update_time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}
