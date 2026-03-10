package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-topo-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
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
