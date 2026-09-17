package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"os"
	"strconv"
	"strings"
	"time"
)

func (s *topoGraphService) QueryGraphInfoByFeeder(ctx context.Context, feederId string, name string) (*api.TopoGraphVOTree, error) {
	feeder, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(ctx, feederId)
	if err != nil {
		return nil, err
	}
	if feeder == nil {
		return &api.TopoGraphVOTree{Mrid: "xxx"}, err
	}
	areaList, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().ListByFeederHasTransfer(ctx, feederId)
	if err != nil {
		return nil, err
	}

	userList, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().ListBaseElectricityUser(ctx, &electricity_user.BaseElectricityUserQueryDTO{FeederMrid: feederId})
	if err != nil {
		return nil, err
	}
	// 图形id映射
	mRIDGraphIdMap := make(map[string]string)
	mRIDGraphIdMap[feeder.Mrid] = feeder.MonitorGraph
	for _, area := range areaList {
		mRIDGraphIdMap[area.Mrid] = area.GraphMain
	}
	for _, user := range userList {
		mRIDGraphIdMap[user.Mrid] = user.GraphMain

	}
	// 根据图形id获取图形信息
	graphIds := make([]string, 0)
	for _, graphId := range mRIDGraphIdMap {
		if graphId != "" {
			graphIds = append(graphIds, graphId)
		}
	}
	type topoGraphFileInfo struct {
		ID             int64      `gorm:"column:id"`
		GraphName      string     `gorm:"column:graph_name"`
		CurrentVersion int64      `gorm:"column:current_version"`
		DrawType       string     `gorm:"column:draw_Type"`
		UpdateTime     *time.Time `gorm:"column:update_time"`
		UpdateBy       string     `gorm:"column:update_by"`
		CimFileId      *int64     `gorm:"column:cim_file_id"`
		SvgFileId      *int64     `gorm:"column:svg_file_id"`
		DirectoryId    *string    `gorm:"column:directory_id"`
	}
	var graphFileInfos []*topoGraphFileInfo
	if err := s.store.GetGORMDB().Table("t_topo_graph as t1").
		Joins(`left join t_topo_file as t2 on t1."id" = t2."graph_id" AND t1."current_version" = t2."version" AND t2."file_type"='XML_CIM'`).
		Joins(`left join t_topo_file as t3 on t1."id" = t3."graph_id" AND t1."current_version" = t3."version" AND t3."file_type"='SVG'`).
		Where("t1.id in ?", graphIds).
		Select("t1.id, t1.graph_name, t1.current_version,t1.directory_id, t1.draw_Type, t1.update_time, t1.update_by, t2.id as cim_file_id, t3.id as svg_file_id").
		Scan(&graphFileInfos).Error; err != nil {
		return nil, err
	}
	graphInfoMap := make(map[string]*topoGraphFileInfo)
	for _, info := range graphFileInfos {
		graphInfoMap[strconv.Itoa(int(info.ID))] = info
	}
	// 构造馈线->台区、用户台账层级树
	var treeNodes = make([]*api.TopoGraphVOTree, 0)
	treeNodes = append(treeNodes, &api.TopoGraphVOTree{
		ParentId: "",
		Mrid:     feeder.Mrid,
		Name:     feeder.Name,
		NodeType: "feeder",
		GraphId:  mRIDGraphIdMap[feeder.Mrid],
		Children: make([]*api.TopoGraphVOTree, 0),
	})
	for _, area := range areaList {
		treeNodes = append(treeNodes, &api.TopoGraphVOTree{
			ParentId: feederId,
			Mrid:     area.Mrid,
			Name:     area.Name,
			ExtendProp: map[string]string{
				"transformerName": area.TransformerName,
				"transformerMrid": area.TransformerMrid,
			},
			NodeType: "radio",
			GraphId:  mRIDGraphIdMap[area.Mrid],
			Children: make([]*api.TopoGraphVOTree, 0),
		})
	}
	for _, user := range userList {
		treeNodes = append(treeNodes, &api.TopoGraphVOTree{
			ParentId: user.RadioAreaMrid,
			Mrid:     user.Mrid,
			Name:     user.Name,
			NodeType: "electricityUser",
			GraphId:  mRIDGraphIdMap[user.Mrid],
			Children: make([]*api.TopoGraphVOTree, 0),
		})
	}
	// 填充图形信息
	for _, node := range treeNodes {
		graphInfo := graphInfoMap[node.GraphId]
		var graphName string
		if graphInfo != nil {
			// 只有SVG文件存在时才使用图名
			if graphInfo.SvgFileId != nil {
				graphName = graphInfo.GraphName
			}
			node.HasCimFile = graphInfo.CimFileId != nil
			node.GraphName = graphName
			node.GraphId = strconv.Itoa(int(graphInfo.ID))
			node.DrawType = graphInfo.DrawType
			node.CurrentVersion = int(graphInfo.CurrentVersion)
			node.UpdateTime = graphInfo.UpdateTime
			node.UpdateBy = graphInfo.UpdateBy
			node.DirectoryId = graphInfo.DirectoryId
		} else {
			// 台账上的图形id是无效id直接清空
			node.GraphId = ""
		}
	}
	treeNode := buildTreeStructure(treeNodes)
	return filterTreeByName(treeNode, name), nil
}

// buildTreeStructure 构建树形结构
func buildTreeStructure(nodes []*api.TopoGraphVOTree) *api.TopoGraphVOTree {
	if len(nodes) == 0 {
		return nil
	}

	// 创建节点映射，便于查找
	nodeMap := make(map[string]*api.TopoGraphVOTree)
	for _, node := range nodes {
		nodeMap[node.Mrid] = node
	}

	// 查找根节点（ParentId为空的节点）
	var root *api.TopoGraphVOTree
	for _, node := range nodes {
		if node.ParentId == "" {
			root = node
			break
		}
	}

	// 如果没有找到根节点，则返回第一个节点
	if root == nil {
		root = nodes[0]
	}

	// 重新组织树结构
	for _, node := range nodes {
		if node.ParentId != "" {
			parentNode, exists := nodeMap[node.ParentId]
			if exists {
				// 检查是否已存在相同Mrid的子节点，避免重复添加
				existsInChildren := false
				for _, child := range parentNode.Children {
					if child.Mrid == node.Mrid {
						existsInChildren = true
						break
					}
				}
				if !existsInChildren {
					parentNode.Children = append(parentNode.Children, node)
				}
			}
		}
	}

	return root
}

// filterTreeByName 根据名称过滤树，返回包含匹配节点及其完整路径的树
func filterTreeByName(root *api.TopoGraphVOTree, name string) *api.TopoGraphVOTree {
	if root == nil {
		return nil
	}

	// 创建一个新的节点副本用于结果
	resultNode := &api.TopoGraphVOTree{
		ParentId:       root.ParentId,
		Name:           root.Name,
		Mrid:           root.Mrid,
		NodeType:       root.NodeType,
		DirectoryId:    root.DirectoryId,
		GraphId:        root.GraphId,
		GraphName:      root.GraphName,
		DrawType:       root.DrawType,
		CurrentVersion: root.CurrentVersion,
		UpdateBy:       root.UpdateBy,
		UpdateTime:     root.UpdateTime,
		Children:       make([]*api.TopoGraphVOTree, 0),
		HasCimFile:     root.HasCimFile,
		ExtendProp:     root.ExtendProp,
	}

	// 检查当前节点是否匹配名称
	isMatch := strings.Contains(strings.ToLower(root.Name), strings.ToLower(name))

	// 递归处理子节点，获取匹配的子树
	var matchedChildren []*api.TopoGraphVOTree
	for _, child := range root.Children {
		filteredChild := filterTreeByName(child, name)
		if filteredChild != nil {
			matchedChildren = append(matchedChildren, filteredChild)
		}
	}

	// 如果当前节点匹配或有任何匹配的子节点，则返回当前节点（可能修剪过的子树）
	if isMatch || len(matchedChildren) > 0 {
		resultNode.Children = matchedChildren
		return resultNode
	}

	// 如果当前节点不匹配且没有匹配的子节点，则返回nil
	return nil
}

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
				vo.CreateTime = cimFile.UpdateTime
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

func (s *topoGraphService) DelGraphByGraphName(ctx context.Context, graphName string) (bool, error) {
	if graphName == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "图名称不能为空")
	}
	entity, err := s.repo.GetByGraphName(ctx, graphName)
	if err != nil {
		return false, err
	}
	if entity == nil {
		return true, nil
	}
	return s.DelGraph(ctx, api.TopoGraphVO{ID: strconv.Itoa(int(entity.ID))})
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
	// P0 整改：使用 context.WithoutCancel 派生 ctx，避免 HTTP 响应后 ctx 取消导致后台任务失败
	asyncCtx := context.WithoutCancel(ctx)
	go func() {
		// P0 整改：async goroutine 必须有 recover，防止 panic 拉崩进程
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("cleanModel panic recovered: %v", r)
			}
		}()
		err := s.graphModelSrv.cleanModel(asyncCtx, graphId)
		if err != nil {
			entity.GraphStatus = oldStatus
		} else {
			entity.GraphStatus = converter.StringPtr(string(enums.UN_GEN))
		}
		_, _ = s.repo.UpdateById(ctx, entity)
		s.publisher.SendMessage("/UIOT/HB/T31/GENMODEL", entity)
	}()

	return true, nil
}
func (s *topoGraphService) DelGraphs(ctx context.Context, graphIds []string) (bool, error) {
	if len(graphIds) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID列表不能为空")
	}
	for _, graphId := range graphIds {
		if graphId == "" {
			continue
		}
		if _, err := s.DelGraph(ctx, api.TopoGraphVO{ID: graphId}); err != nil {
			return false, err
		}
	}
	return true, nil
}

// buildDirectoryPath 构建目录完整路径
// 使用已加载的目录映射，逐级向上查找父目录，避免重复查询数据库
func (s *topoGraphService) buildDirectoryPath(directoryId int64, directoryMap map[int64]*tfiledirectory.TFileDirectory) string {
	if directoryId <= 0 {
		return ""
	}

	var pathSegments []string
	visitedIds := make(map[int64]bool)
	currentId := directoryId

	// 使用循环代替递归，逐级向上查找父目录
	for currentId > 0 && !visitedIds[currentId] {
		visitedIds[currentId] = true

		current, ok := directoryMap[currentId]
		if !ok {
			break // 遇到无效ID时终止
		}

		// 将目录名插入到路径最前面
		if current.DirectoryName != nil {
			pathSegments = append([]string{*current.DirectoryName}, pathSegments...)
		}

		// 获取父目录ID
		if current.ParentID != nil {
			currentId = *current.ParentID
		} else {
			currentId = 0
		}

		// 防御循环引用
		if currentId > 0 && visitedIds[currentId] {
			log.Errorf("目录结构存在循环引用，循环节点ID：%d", currentId)
			break
		}
	}

	if len(pathSegments) == 0 {
		return ""
	}
	return strings.Join(pathSegments, "/")
}
