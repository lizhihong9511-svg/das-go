package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"gorm.io/gorm"
)

type topoFileRepository struct {
	ds *datastore
}

func newTopoFileRepository(ds *datastore) store.TopoFileRepository {
	return &topoFileRepository{ds: ds}
}

func (r *topoFileRepository) RemoveByGraphId(ctx context.Context, graphId int64) error {
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ?", graphId).
		Delete(&ttopofile.TTopoFile{}).Error
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}
func (r *topoFileRepository) GetByGraphId(ctx context.Context, graphId int64) ([]*ttopofile.TTopoFile, error) {
	var entities []*ttopofile.TTopoFile
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ?", graphId).
		Find(&entities).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return entities, nil
}
func (r *topoFileRepository) RemoveByGraphIdAndVersion(ctx context.Context, graphId int64, version int) error {
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ?", graphId).
		Where("version = ?", version).
		Delete(&ttopofile.TTopoFile{}).Error
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}
func (r *topoFileRepository) GetByGraphIdAndVersion(ctx context.Context, graphId int64, version int) ([]*ttopofile.TTopoFile, error) {
	var entities []*ttopofile.TTopoFile
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ? AND version = ?", graphId, version).
		Find(&entities).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return entities, nil
}

// RemoveByGraphIds 根据ID列表批量删除文件记录（物理删除）
func (r *topoFileRepository) RemoveByGraphIds(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	err := r.ds.db.WithContext(ctx).
		Where("id IN ?", ids).
		Delete(&ttopofile.TTopoFile{}).Error
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

func (r *topoFileRepository) ListTopoFileVersion(ctx context.Context, graphId int64) ([]*ttopofile.FileVersionVO, error) {
	var list []*ttopofile.FileVersionVO
	err := r.ds.db.WithContext(ctx).
		Raw("SELECT file_type as file_type, max(version) as current_version FROM t_topo_file WHERE graph_id = ? group by file_type", graphId).
		Scan(&list).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return list, nil
}
func (r *topoFileRepository) SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error {
	for _, f := range files {
		if f.ID == 0 {
			f.ID = int64(idutil.GetIntID())
		}
	}
	err := r.ds.db.WithContext(ctx).CreateInBatches(files, 100).Error
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

func (r *topoFileRepository) GetByVersionAndType(ctx context.Context, graphId int64, version int, fileType enums.TopoFileTypeEnum) (*ttopofile.TTopoFile, error) {
	var entity ttopofile.TTopoFile
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ? AND version = ? AND file_type = ? AND del_tag = 0", graphId, version, fileType).
		First(&entity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.WithStack(err)
	}
	return &entity, nil
}
func (r *topoFileRepository) GetByVersionExcludeType(ctx context.Context, graphId int64, version int, excludeType enums.TopoFileTypeEnum) ([]*ttopofile.TTopoFile, error) {
	var entities []*ttopofile.TTopoFile
	err := r.ds.db.WithContext(ctx).
		Where("graph_id = ? AND version = ? AND file_type != ? AND del_tag = 0", graphId, version, excludeType).
		Find(&entities).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return entities, nil
}
func (r *topoFileRepository) UpdateById(ctx context.Context, file *ttopofile.TTopoFile) error {
	err := r.ds.db.WithContext(ctx).Model(&ttopofile.TTopoFile{}).Where("id = ?", file.ID).Updates(file).Error
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

func (r *topoFileRepository) Page(ctx context.Context, filter ttopofile.TTopoFile, pageSize int64, pageIdx int64) ([]*ttopofile.TTopoFile, int64, error) {
	var list []*ttopofile.TTopoFile
	var total int64

	query := r.ds.db.WithContext(ctx).
		Table((&ttopofile.TTopoFile{}).TableName()).
		Where("del_tag = 0")
	if filter.GraphID != 0 {
		query = query.Where("graph_id = ?", filter.GraphID)
	}
	if filter.Version != nil {
		query = query.Where("version = ?", filter.Version)
	}
	if filter.FileType != nil {
		query = query.Where("file_type = ?", filter.FileType)
	}
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, errors.WithStack(err)
	}
	pageConf := gormutil.GetLimitAndOffset(&pageIdx, &pageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("version DESC").
		Find(&list).Error; err != nil {
		return nil, 0, errors.WithStack(err)
	}

	return list, total, nil
}
