package store

import (
	"context"
	"database/sql"
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopograph"
)

// TopoGraphRepository 图拓扑数据访问接口
// TopoGraphRepository 图拓扑数据访问接口
type TopoGraphRepository interface {
	Page(ctx context.Context, filter *api.TopoGraphReq) ([]*ttopograph.TTopoGraph, int64, error)
	CountByDirectoryId(ctx context.Context, directoryId int64) (int64, error)
	DelGraph(ctx context.Context, graphId int64) (bool, error)
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)
	GetByGraphName(ctx context.Context, graphName string) (*ttopograph.TTopoGraph, error)
	UpdateById(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error)
	Save(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error)
}

// FileDirectoryRepository 文件目录数据访问接口
type FileDirectoryRepository interface {
	ListTreeVOs(ctx context.Context) ([]*tfiledirectory.TFileDirectory, error)
	GetById(ctx context.Context, id int64) (*tfiledirectory.TFileDirectory, error)
	ExistByParentIdAndName(ctx context.Context, parentId sql.NullInt64, directoryName string) (bool, error)
	UpdateById(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error)
	Save(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error)
	RemoveById(ctx context.Context, id int64) (bool, error)
	ExistsByParentId(ctx context.Context, parentId int64) (bool, error)
}

// TopoFileRepository 拓扑文件数据访问接口
type TopoFileRepository interface {
	RemoveByGraphId(ctx context.Context, graphId int64) error
	ListTopoFileVersion(ctx context.Context, graphId int64) ([]*ttopofile.FileVersionVO, error)
	SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error
}
