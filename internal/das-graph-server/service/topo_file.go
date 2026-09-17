// internal/das-graph-server/service/topo_file_service.go

package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"os"
	"strconv"
)

// TopoFileService 拓扑文件服务接口。
//
// 管理图形版本下的 CIM / SVG / USF 等文件元数据与本地存储路径。
type TopoFileService interface {
	// GetGraphFileVersion 获取指定图形各类型文件的最新版本号。
	GetGraphFileVersion(ctx context.Context, graphId int64) (map[enums.TopoFileTypeEnum]int, error)

	// SaveBatch 批量保存文件元数据记录。
	SaveBatch(ctx context.Context, files []*ttopofile.TTopoFile) error

	// GraphVersionPageQuery 分页查询图形的版本历史。
	GraphVersionPageQuery(ctx context.Context, req *api.GraphVersionPageQuery) ([]*api.GraphVersionVO, int64, error)

	// GetDisplaySVGPath 获取用于展示的 SVG 文件路径（带缓存）。
	GetDisplaySVGPath(ctx context.Context, graphId int64, version int) (string, error)

	// DeleteGraphFile 删除指定版本的所有文件（含本地存储）。
	DeleteGraphFile(ctx context.Context, graphId int64, version int) (bool, error)

	// GetFileStoragePath 拼接文件的本地存储绝对路径（不入库，仅路径计算）。
	GetFileStoragePath(ctx context.Context, graphId int64, version int, fileType string) (string, error)

	// GetByGraphIdAndVersion 获取指定图形+版本的所有类型文件。
	GetByGraphIdAndVersion(ctx context.Context, graphId int64, version int) ([]*ttopofile.TTopoFile, error)

	// GetByVersionAndType 获取指定图形+版本+类型的单个文件记录。
	GetByVersionAndType(ctx context.Context, graphId int64, version int, fileType enums.TopoFileTypeEnum) (*ttopofile.TTopoFile, error)
}

type topoFileService struct {
	srv   *Service
	store store.Factory
	repo  store.TopoFileRepository
}

func newTopoFileService(srv *Service) TopoFileService {
	return &topoFileService{
		srv:   srv,
		store: srv.store,
		repo:  srv.store.TopoFileRepository(),
	}
}
func (s *topoFileService) GetByVersionAndType(ctx context.Context, graphId int64, version int, fileType enums.TopoFileTypeEnum) (*ttopofile.TTopoFile, error) {
	return s.repo.GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeEnum(fileType))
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
func (s *topoFileService) GraphVersionPageQuery(ctx context.Context, req *api.GraphVersionPageQuery) ([]*api.GraphVersionVO, int64, error) {
	graphEntity, err := s.store.TopoGraphRepository().GetById(ctx, req.GraphID)
	if err != nil {
		return nil, 0, err
	}
	if graphEntity == nil {
		return []*api.GraphVersionVO{}, 0, nil
	}
	records, total, err := s.repo.Page(ctx, ttopofile.TTopoFile{GraphID: req.GraphID, FileType: converter.StringPtr(string(enums.TopoFileTypeSVG))}, int64(req.PageSize), int64(req.PageIndex))
	if err != nil {
		return nil, 0, err
	}
	result := make([]*api.GraphVersionVO, 0)
	for _, record := range records {
		vo := &api.GraphVersionVO{
			Version:    converter.IntValue(record.Version),
			CreateTime: converter.TimeValue(record.UpdateTime),
			GraphID:    strconv.FormatInt(record.GraphID, 10),
			GraphName:  graphEntity.GraphName,
		}
		result = append(result, vo)
	}
	return result, total, nil
}

func (s *topoFileService) GetDisplaySVGPath(ctx context.Context, graphId int64, version int) (string, error) {
	// 查询SVG文件
	svgFile, err := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeSVG)
	if err != nil {
		return "", err
	}
	if svgFile == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "SVG文件不存在")
	}
	return converter.StringValue(svgFile.FilePath), nil
}

func (s *topoFileService) DeleteGraphFile(ctx context.Context, graphId int64, version int) (bool, error) {
	graphEntity, err := s.store.TopoGraphRepository().GetById(ctx, graphId)
	if err != nil {
		return false, err
	}
	if graphEntity != nil {
		// 删除的是当前版本
		if converter.IntValue(graphEntity.CurrentVersion) == version {
			_ = s.srv.GraphModelService().cleanModel(ctx, strconv.FormatInt(graphId, 10))
			// 更新图形状态
			updateEntity := &ttopograph.TTopoGraph{
				ID:             graphId,
				CurrentVersion: converter.IntPtr(-1),
				GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
			}
			s.store.TopoGraphRepository().UpdateById(ctx, updateEntity)
		}
	}
	files, err := s.repo.GetByGraphIdAndVersion(ctx, graphId, version)
	if err != nil {
		return false, err
	}
	if err := s.repo.RemoveByGraphIdAndVersion(ctx, graphId, version); err != nil {
		return false, err
	}
	for _, f := range files {
		os.Remove(converter.StringValue(f.FilePath))
	}
	return true, nil
}
func (s *topoFileService) GetFileStoragePath(ctx context.Context, graphId int64, version int, fileType string) (string, error) {
	// 查询文件
	file, err := s.repo.GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeEnum(fileType))
	if err != nil {
		return "", err
	}

	// 检查文件是否存在
	if file == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "该版本的%s类型文件不存在！", fileType)
	}

	// 检查文件路径
	filePath := converter.StringValue(file.FilePath)
	if filePath == "" {
		return "", errors.WithCode(code.ErrBusinessCode, "该版本的%s类型文件不存在！", fileType)
	}

	// 检查物理文件是否存在
	_, err = os.Stat(filePath)
	if os.IsNotExist(err) {
		return "", errors.WithCode(code.ErrBusinessCode, "该版本的%s类型文件异常！", fileType)
	}
	if err != nil {
		return "", errors.WithStack(err)
	}

	return converter.StringValue(file.FilePath), nil
}

func (s *topoFileService) GetByGraphIdAndVersion(ctx context.Context, graphId int64, version int) ([]*ttopofile.TTopoFile, error) {
	return s.repo.GetByGraphIdAndVersion(ctx, graphId, version)
}
