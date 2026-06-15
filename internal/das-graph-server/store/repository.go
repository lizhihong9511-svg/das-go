package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
)

// TopoGraphRepository 图拓扑数据访问接口
// TopoGraphRepository 图拓扑数据访问接口
type TopoGraphRepository interface {
	List(ctx context.Context, filter map[string]interface{}) ([]*ttopograph.TTopoGraph, error)
	Page(ctx context.Context, filter *api.TopoGraphReq, directoryIds []string) ([]*ttopograph.TTopoGraph, int64, error)
	GetByIds(ctx context.Context, ids []int64) ([]*ttopograph.TTopoGraph, error)
	CountByDirectoryId(ctx context.Context, directoryId int64) (int64, error)
	DelGraph(ctx context.Context, graphId int64) (bool, error)
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)
	GetByGraphName(ctx context.Context, graphName string) (*ttopograph.TTopoGraph, error)
	UpdateById(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error)
	Save(ctx context.Context, entity *ttopograph.TTopoGraph) (bool, error)
	SaveBatch(ctx context.Context, entity []*ttopograph.TTopoGraph) error
	GetById(ctx context.Context, id int64) (*ttopograph.TTopoGraph, error)
}

// FileDirectoryRepository 文件目录数据访问接口
type FileDirectoryRepository interface {
	ListTreeVOs(ctx context.Context) ([]*tfiledirectory.TFileDirectory, error)
	GetById(ctx context.Context, id int64) (*tfiledirectory.TFileDirectory, error)
	ExistByParentIdAndName(ctx context.Context, parentId int64, directoryName string) (bool, error)
	UpdateById(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error)
	Save(ctx context.Context, entity *tfiledirectory.TFileDirectory) (bool, error)
	RemoveById(ctx context.Context, id int64) (bool, error)
	ExistsByParentId(ctx context.Context, parentId int64) (bool, error)
}

// TopoFileRepository 拓扑文件数据访问接口
type TopoFileRepository interface {
	RemoveByGraphId(ctx context.Context, graphId int64) error
	GetByGraphId(ctx context.Context, graphId int64) ([]*ttopofile.TTopoFile, error)
	RemoveByGraphIdAndVersion(ctx context.Context, graphId int64, version int) error
	GetByGraphIdAndVersion(ctx context.Context, graphId int64, version int) ([]*ttopofile.TTopoFile, error)
	RemoveByGraphIds(ctx context.Context, graphIds []int64) error
	ListTopoFileVersion(ctx context.Context, graphId int64) ([]*ttopofile.FileVersionVO, error)
	SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error
	GetByVersionAndType(ctx context.Context, graphId int64, version int, fileType enums.TopoFileTypeEnum) (*ttopofile.TTopoFile, error)
	GetByVersionExcludeType(ctx context.Context, graphId int64, version int, excludeType enums.TopoFileTypeEnum) ([]*ttopofile.TTopoFile, error)
	UpdateById(ctx context.Context, file *ttopofile.TTopoFile) error
	Page(ctx context.Context, filter ttopofile.TTopoFile, pageSize int64, pageIdx int64) ([]*ttopofile.TTopoFile, int64, error)
}
