// internal/das-topo-server/service/topo_file_service.go

package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-topo-server/store"
)

// TopoFileService 拓扑文件服务接口
type TopoFileService interface {
	GetGraphFileVersion(ctx context.Context, graphId int64) (map[enums.TopoFileTypeEnum]int, error)
	SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error
}

type topoFileService struct {
	repo store.TopoFileRepository
}

func newTopoFileService(repo store.TopoFileRepository) TopoFileService {
	return &topoFileService{
		repo: repo,
	}
}

// GetGraphFileVersion 获取图的文件版本
func (s *topoFileService) GetGraphFileVersion(ctx context.Context, graphId int64) (map[enums.TopoFileTypeEnum]int, error) {
	list, err := s.repo.ListTopoFileVersion(ctx, graphId)
	if err != nil {
		return nil, err
	}

	res := make(map[enums.TopoFileTypeEnum]int)
	for _, vo := range list {
		res[enums.TopoFileTypeEnum(vo.FileType)] = vo.CurrentVersion
	}

	return res, nil
}

// SaveBatch 批量保存文件
func (s *topoFileService) SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error {
	if len(files) == 0 {
		return nil
	}
	return s.repo.SaveBatch(ctx, files)
}
