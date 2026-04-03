package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/das-graph-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"os"
	"strconv"
	"strings"
)

func (s *topoGraphService) GetGraphList(ctx context.Context, drawType string) ([]*api.TopoGraphVO, error) {
	var result = make([]*api.TopoGraphVO, 0)
	filter := map[string]interface{}{}
	if drawType != "" {
		filter["draw_type"] = drawType
	}
	list, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	for _, item := range list {
		vo := (&api.TopoGraphVO{}).FromModel(item)
		result = append(result, vo)
	}
	return result, nil
}
func (s *topoGraphService) GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error) {
	// 收集所有子目录ID（包含自身）
	var allChildIds []string
	// 如果指定了目录ID，需要查询该目录及其所有子目录下的图形
	var directoryMap map[int64]*tfiledirectory.TFileDirectory // 用于快速查找目录
	directoryEntities, err := s.store.FileDirectoryRepository().ListTreeVOs(ctx)
	if err != nil {
		return nil, 0, err
	}
	// 构建目录ID到目录实体的映射，用于快速查找
	directoryMap = make(map[int64]*tfiledirectory.TFileDirectory)
	for _, dir := range directoryEntities {
		directoryMap[dir.ID] = dir
	}
	if req.DirectoryID != nil && *req.DirectoryID != "" {
		// 构建父目录ID到子目录列表的映射，用于快速查找
		parentChildrenMap := make(map[string][]*tfiledirectory.TFileDirectory)
		for _, dir := range directoryEntities {
			if dir.ParentID != nil && *dir.ParentID > 0 {
				parentChildrenMap[strconv.Itoa(int(*dir.ParentID))] = append(parentChildrenMap[strconv.Itoa(int(*dir.ParentID))], dir)
			}

		}
		// 使用闭包递归查找所有子目录
		var result []*tfiledirectory.TFileDirectory
		var findSubdirectories func(currentId string)
		findSubdirectories = func(currentId string) {
			children, ok := parentChildrenMap[currentId]
			if !ok || len(children) == 0 {
				return
			}
			result = append(result, children...)
			for _, child := range children {
				findSubdirectories(strconv.FormatInt(child.ID, 10))
			}
		}
		findSubdirectories(*req.DirectoryID)
		allChildIds = append(allChildIds, *req.DirectoryID)
		for _, dir := range result {
			allChildIds = append(allChildIds, strconv.FormatInt(dir.ID, 10))
		}

	}

	list, total, err := s.repo.Page(ctx, req, allChildIds)
	if err != nil {
		return nil, 0, err
	}
	var result = make([]*api.TopoGraphVO, 0)
	for _, item := range list {
		vo := (&api.TopoGraphVO{}).FromModel(item)

		// 获取CIM文件信息，用文件更新时间作为图的创建时间
		if item.CurrentVersion != nil {
			cimFile, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, item.ID, converter.IntValue(item.CurrentVersion), enums.TopoFileTypeXMLCIM)
			if cimFile != nil && cimFile.UpdateTime != nil {
				vo.CreateTime = *cimFile.UpdateTime
			}
		}
		vo.FullDirectoryPath = s.buildDirectoryPath(*item.DirectoryID, directoryMap)
		result = append(result, vo)
	}
	return result, total, nil
}
func (s *topoGraphService) GetByIds(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error) {
	if len(ids) == 0 {
		return []*api.TopoGraphVO{}, nil
	}

	// 将字符串ID转换为int64
	var idList []int64
	for _, idStr := range ids {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return nil, errors.WithCode(code.ErrBusinessCode, "图ID格式错误: "+idStr, nil)
		}
		idList = append(idList, id)
	}

	// 查询数据库
	entities, err := s.repo.GetByIds(ctx, idList)
	if err != nil {
		return nil, err
	}

	// 转换为VO
	var result []*api.TopoGraphVO
	for _, entity := range entities {
		result = append(result, (&api.TopoGraphVO{}).FromModel(entity))
	}

	return result, nil
}
func (s *topoGraphService) DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error) {
	if dto.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID不能为空")
	}

	id, err := strconv.ParseInt(dto.ID, 10, 64)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID格式错误")
	}

	// 开启事务
	var success bool
	err = s.store.WithTransaction(func(tx store.Factory) error {
		// 1. 删除图
		result, err := tx.TopoGraphRepository().DelGraph(ctx, id)
		if err != nil {
			return err
		}
		files, err := tx.TopoFileRepository().GetByGraphId(ctx, id)
		if err != nil {
			return err
		}
		success = result
		// 2. 删除关联文件
		if err := tx.TopoFileRepository().RemoveByGraphId(ctx, id); err != nil {
			return err
		}
		for _, f := range files {
			storageSpace := getLocalDirectory()
			strings.HasPrefix(converter.StringValue(f.FilePath), storageSpace)
			os.Remove(converter.StringValue(f.FilePath))
		}
		return nil
	})

	if err != nil {
		return false, err
	}

	// 3. 异步清理图模型（事务外）
	go func(graphId int64) {
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("异步清理图模型panic: %v", r)
			}
		}()

		// 先删除原来的图模型
		if err := s.graphModelSrv.cleanModel(ctx, strconv.FormatInt(graphId, 10)); err != nil {
			log.Errorf("删除旧的模型数据失败：%v", err)
		}
	}(id)

	return success, nil
}
func (s *topoGraphService) CleanGraphModel(ctx context.Context, graphId string) (bool, error) {
	id, _ := strconv.ParseInt(graphId, 10, 64)
	entity, err := s.repo.GetById(ctx, id)
	if err != nil {
		return false, err
	}
	if entity == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "图形不存在")
	}
	oldStatus := entity.GraphStatus
	entity.GraphStatus = converter.StringPtr(string(enums.CLEANING))
	_, _ = s.repo.UpdateById(ctx, entity)
	go func() {
		err := s.graphModelSrv.cleanModel(ctx, graphId)
		if err != nil {
			entity.GraphStatus = oldStatus
		} else {
			entity.GraphStatus = converter.StringPtr(string(enums.UN_GEN))
		}
		_, _ = s.repo.UpdateById(ctx, entity)
		mqttclient.SendMessage("/UIOT/HB/T31/GENMODEL", entity)
	}()

	return true, nil
}
func (s *topoGraphService) DelGraphs(ctx context.Context, graphIds []string) (bool, error) {
	if len(graphIds) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID列表不能为空")
	}
	for _, graphId := range graphIds {
		if _, err := s.DelGraph(ctx, api.TopoGraphVO{ID: graphId}); err != nil {
			return false, err
		}
	}
	return true, nil
}
