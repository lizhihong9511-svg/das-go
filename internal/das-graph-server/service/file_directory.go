package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"sort"
	"strconv"
	"strings"
)

// FileDirectoryService 图文件目录服务接口。
//
// 用于目录的增删改查与树形结构展示。
type FileDirectoryService interface {
	// AddDirectory 新增目录节点。
	AddDirectory(ctx context.Context, dto api.AddDirectoryDTO) (bool, error)
	// DelDirectory 删除目录节点（递归检查子节点与图形引用）。
	DelDirectory(ctx context.Context, dto api.DelDirectoryDTO) (bool, error)
	// UpdateDirectory 更新目录元数据（名称、图标、描述等）。
	UpdateDirectory(ctx context.Context, dto api.UpdateDirectoryDTO) (bool, error)
	// Tree 获取完整目录树（按 parentId 层级构建）。
	Tree(ctx context.Context) ([]*api.FileDirectoryTreeVO, error)
}

func newFileDirectoryService(store store.Factory, repo store.FileDirectoryRepository) FileDirectoryService {
	return &fileDirectoryService{store: store, repo: repo}
}

type fileDirectoryService struct {
	store store.Factory
	repo  store.FileDirectoryRepository
}

func (s *fileDirectoryService) AddDirectory(ctx context.Context, dto api.AddDirectoryDTO) (bool, error) {
	var success bool

	err := s.store.WithTransaction(func(tx store.Factory) error {
		// 1. 校验文件夹名
		if strings.TrimSpace(dto.DirectoryName) == "" {
			return errors.WithCode(code.ErrBusinessCode, "文件夹不能为空")
		}

		// 2. 检查同名文件夹
		parentId := converter.Int64Value(dto.ParentID)
		exist, err := tx.FileDirectoryRepository().ExistByParentIdAndName(ctx, parentId, dto.DirectoryName)
		if err != nil {
			return err
		}
		if exist {
			return errors.WithCode(code.ErrBusinessCode, "该目录存在相同的文件夹")
		}

		// 3. 创建实体
		entity := &tfiledirectory.TFileDirectory{
			ID:            int64(idutil.GetIntID()),
			DirectoryName: converter.StringPtr(dto.DirectoryName),
			ParentID:      converter.Int64Ptr(parentId),
			DelTag:        converter.IntPtr(0),
		}
		// 4. 保存
		result, err := tx.FileDirectoryRepository().Save(ctx, entity)
		if err != nil {
			return err
		}

		success = result
		return nil
	})

	return success, err
}

func (s *fileDirectoryService) DelDirectory(ctx context.Context, dto api.DelDirectoryDTO) (bool, error) {
	var success bool

	err := s.store.WithTransaction(func(tx store.Factory) error {
		// 1. 校验参数
		if dto.DirectoryID == 0 {
			return errors.WithCode(code.ErrBusinessCode, "参数directoryId必传")
		}

		// 2. 检查是否有图形
		hasGraph, err := tx.TopoGraphRepository().CountByDirectoryId(ctx, dto.DirectoryID)
		if err != nil {
			return err
		}
		if hasGraph > 0 {
			return errors.WithCode(code.ErrBusinessCode, "该目录下存在图形，不允许删除")
		}

		// 3. 检查是否有子文件夹
		hasDirectory, err := s.checkHasDirectory(ctx, dto.DirectoryID)
		if err != nil {
			return err
		}
		if hasDirectory {
			return errors.WithCode(code.ErrBusinessCode, "该目录下存在子文件夹，不允许删除")
		}

		// 4. 删除（软删除）
		result, err := tx.FileDirectoryRepository().RemoveById(ctx, dto.DirectoryID)
		if err != nil {
			return err
		}

		success = result
		return nil
	})

	return success, err
}

func (s *fileDirectoryService) UpdateDirectory(ctx context.Context, dto api.UpdateDirectoryDTO) (bool, error) {
	var success bool

	err := s.store.WithTransaction(func(tx store.Factory) error {
		// 1. 查询实体
		entity, err := tx.FileDirectoryRepository().GetById(ctx, dto.DirectoryID)
		if err != nil {
			return err
		}

		// 2. 校验参数
		if err := s.checkParams(ctx, tx.FileDirectoryRepository(), entity, dto); err != nil {
			return err
		}

		// 3. 设置新值
		entity.DirectoryName = converter.StringPtr(dto.DirectoryName)

		// 4. 更新
		result, err := tx.FileDirectoryRepository().UpdateById(ctx, entity)
		if err != nil {
			return err
		}

		success = result
		return nil
	})

	return success, err
}

func (s *fileDirectoryService) Tree(ctx context.Context) ([]*api.FileDirectoryTreeVO, error) {
	list, err := s.repo.ListTreeVOs(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildTree(list), nil
}

func (s *fileDirectoryService) buildTree(records []*tfiledirectory.TFileDirectory) []*api.FileDirectoryTreeVO {
	nodeMap := make(map[int64]*api.FileDirectoryTreeVO)
	var roots []*api.FileDirectoryTreeVO

	for _, record := range records {
		id := record.ID
		node := &api.FileDirectoryTreeVO{
			ID:            converter.Int64ToString(id),
			DirectoryName: converter.StringValue(record.DirectoryName),
			ParentID:      converter.StringPtr(strconv.FormatInt(converter.Int64Value(record.ParentID), 10)),
		}
		nodeMap[id] = node
	}

	for _, record := range records {
		id := record.ID
		node := nodeMap[id]
		if record.ParentID == nil {
			roots = append(roots, node)
			continue
		}
		if parent, ok := nodeMap[converter.Int64Value(record.ParentID)]; ok {
			if parent.Children == nil {
				parent.Children = make([]*api.FileDirectoryTreeVO, 0)
			}
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}

	s.sortTree(roots)
	return roots
}

func (s *fileDirectoryService) sortTree(nodes []*api.FileDirectoryTreeVO) {
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})
	for i := range nodes {
		if len(nodes[i].Children) > 0 {
			s.sortTree(nodes[i].Children)
		}
	}
}

func (s *fileDirectoryService) checkParams(ctx context.Context, repo store.FileDirectoryRepository, entity *tfiledirectory.TFileDirectory, dto api.UpdateDirectoryDTO) error {
	if entity == nil {
		return errors.WithCode(code.ErrBusinessCode, "不存在该文件夹")
	}
	if strings.TrimSpace(dto.DirectoryName) == "" {
		return errors.WithCode(code.ErrBusinessCode, "文件夹不能为空")
	}
	if converter.StringValue(entity.DirectoryName) == dto.DirectoryName {
		return errors.WithCode(code.ErrBusinessCode, "前后文件夹同名，不需要修改")
	}
	exist, err := repo.ExistByParentIdAndName(ctx, converter.Int64Value(entity.ParentID), dto.DirectoryName)
	if err != nil {
		return err
	}
	if exist {
		return errors.WithCode(code.ErrBusinessCode, "该目录存在相同的文件夹")
	}
	return nil
}
func (s *fileDirectoryService) checkHasDirectory(ctx context.Context, directoryId int64) (bool, error) {
	// directoryId 作为其他文件的父id，以下情况是不会出现的
	if directoryId == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "directoryId不能为空")
	}

	return s.repo.ExistsByParentId(ctx, directoryId)
}
