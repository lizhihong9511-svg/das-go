package database

import (
	"context"
	"database/sql"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-topo-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"gorm.io/gorm"
)

type fileDirectoryRepository struct {
	ds *datastore
}

func newFileDirectoryRepository(ds *datastore) store.FileDirectoryRepository {
	return &fileDirectoryRepository{ds: ds}
}

func (r *fileDirectoryRepository) ListTreeVOs(ctx context.Context) ([]*tfiledirectory.TFileDirectory, error) {
	var records []*tfiledirectory.TFileDirectory
	err := r.ds.db.WithContext(ctx).
		Select("id, directory_name, parent_id, create_time").
		Where("del_tag = ?", 0).
		Order("create_time asc").
		Find(&records).Error
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return records, nil
}

func (r *fileDirectoryRepository) GetById(ctx context.Context, id int64) (*tfiledirectory.TFileDirectory, error) {
	var record tfiledirectory.TFileDirectory
	err := r.ds.db.WithContext(ctx).
		Where("id = ? AND del_tag = ?", id, 0).
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.WithStack(err)
	}
	return &record, nil
}

func (r *fileDirectoryRepository) ExistByParentIdAndName(ctx context.Context, parentId sql.NullInt64, directoryName string) (bool, error) {
	var count int64
	query := r.ds.db.WithContext(ctx).
		Model(&tfiledirectory.TFileDirectory{}).
		Where("directory_name = ? AND del_tag = ?", directoryName, 0)

	if !parentId.Valid || parentId.Int64 == 0 {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", parentId.Int64)
	}

	err := query.Count(&count).Error
	if err != nil {
		return false, errors.WithStack(err)
	}
	return count > 0, nil
}

func (r *fileDirectoryRepository) UpdateById(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error) {
	result := r.ds.db.WithContext(ctx).Save(entity)
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected > 0, nil
}
func (r *fileDirectoryRepository) Save(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error) {
	result := r.ds.db.WithContext(ctx).Create(entity)
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected > 0, nil
}
func (r *fileDirectoryRepository) RemoveById(ctx context.Context, id int64) (bool, error) {
	result := r.ds.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&tfiledirectory.TFileDirectory{})
	if result.Error != nil {
		return false, errors.WithStack(result.Error)
	}
	return result.RowsAffected > 0, nil
}

func (r *fileDirectoryRepository) ExistsByParentId(ctx context.Context, parentId int64) (bool, error) {
	var count int64
	err := r.ds.db.WithContext(ctx).
		Model(&tfiledirectory.TFileDirectory{}).
		Where("parent_id = ? AND del_tag = ?", parentId, 0).
		Count(&count).Error
	if err != nil {
		return false, errors.WithStack(err)
	}
	return count > 0, nil
}
