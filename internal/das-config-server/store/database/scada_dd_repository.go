package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"gorm.io/gorm"
)

type scadaDdRepository struct {
	db *gorm.DB
}

func (r *scadaDdRepository) PageByEquipmentMRID(ctx context.Context, page int64, rows int64, equipmentMrid string, keyword string) ([]*dataquery_api.DtYmVO, int, error) {
	// 1. 构建基础查询
	query := r.db.WithContext(ctx).Table("t_scada_dd AS dd").
		Select(`dd.name AS name_cn,
				dd.unit,
				dd.mrid,
				dd.type,
				dd.description`).
		Order("dd.mrid asc")

	// 2. 应用筛选条件
	if keyword != "" {
		query = query.Where("(dd.name LIKE ? ESCAPE '\\' OR dd.description LIKE ? ESCAPE '\\' OR dd.mrid LIKE ? ESCAPE '\\')", keyword, keyword, keyword)
	}

	if equipmentMrid != "" {
		query = query.Where("dd.equipment_mrid = ?", equipmentMrid)
	}

	// 3. 统计总数
	countQuery := r.db.WithContext(ctx).Table("t_scada_dd AS dd")
	if keyword != "" {
		countQuery = countQuery.Where("(dd.name LIKE ? ESCAPE '\\' OR dd.description LIKE ? ESCAPE '\\' OR dd.mrid LIKE ? ESCAPE '\\')", keyword, keyword, keyword)
	}
	if equipmentMrid != "" {
		countQuery = countQuery.Where("dd.equipment_mrid = ?", equipmentMrid)
	}

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计遥脉数据总数失败: %w", err)
	}

	// 4. 分页查询
	var ddList []*dataquery_api.DtYmVO
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Order("dd.mrid ASC").Find(&ddList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询遥脉数据失败: %w", err)
	}

	return ddList, int(total), nil
}

func NewScadaDdRepository(ds *datastore) store.ScadaDdRepository {
	return &scadaDdRepository{
		db: ds.db,
	}
}
