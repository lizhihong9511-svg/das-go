package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

type subregionService struct {
	repo    store.SubregionRepository
	srv     srv_interface.Service
	xmlUtil common.XmlModelUtil
}

func newSubregionService(srv srv_interface.Service) srv_interface.SubregionService {
	return &subregionService{
		repo:    srv.Store().SubregionRepository(),
		srv:     srv,
		xmlUtil: common.XmlModelUtil{},
	}
}

func (s *subregionService) AddSubregionAreaChild(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error) {
	sub, _ := s.repo.GetById(c, t.ParentMrid)
	if sub != nil {
		if sub.RegionMrid != t.RegionMrid {
			return false, errors.WithCode(code.ErrBusinessCode, "供区所属区域与父区域不一致")
		}
	}
	return s.repo.Add(c, t)
}

func (s *subregionService) GetSubregionCase(c *gin.Context, mrid string) (common.XmlTypeDto, error) {
	xmlTypeDto := common.XmlTypeDto{}
	res, _ := s.repo.GetById(c, mrid)
	if res != nil && res.ObjectCase != "" {
		err := s.xmlUtil.ParseXMLToModel(res.ObjectCase, &xmlTypeDto)
		if err != nil {
			return common.XmlTypeDto{}, err
		}
	}
	return xmlTypeDto, nil
}

func (s *subregionService) GetSubregionTreeForRZ(c *gin.Context, temp int, mrid string) (subregion.BaseDataTreeNode, error) {
	var baseDataTreeNode subregion.BaseDataTreeNode

	// 查询子区域
	subregionObj, err := s.repo.GetById(c, mrid)
	if err != nil || subregionObj == nil {
		return baseDataTreeNode, err
	}

	baseDataTreeNode.Mrid = subregionObj.Mrid
	baseDataTreeNode.Name = subregionObj.Name
	baseDataTreeNode.Type = "subregion"

	// 查询厂站列表
	var stationList []*tbasestation.TBaseStation
	s.srv.Store().GetGORMDB().Model(&tbasestation.TBaseStation{}).Where("subregion_mrid = ?", mrid).Find(&stationList)
	if len(stationList) == 0 {
		return baseDataTreeNode, nil
	}
	var stationNodes []*subregion.BaseDataTreeNode
	for _, station := range stationList {
		var stationNode *subregion.BaseDataTreeNode
		var feederNodes []*subregion.BaseDataTreeNode
		stationNode.Mrid = station.Mrid
		stationNode.Name = station.Name
		stationNode.ParentMrid = mrid
		stationNode.SubregionMrid = mrid
		stationNode.StationMrid = station.Mrid
		stationNode.Type = "station"
		// 查询馈线列表
		var feederList []*tbasefeeder.TBaseFeeder
		s.srv.Store().GetGORMDB().Model(&tbasefeeder.TBaseFeeder{}).Where("station_mrid = ?", station.Mrid).Find(&feederList)
		for _, baseFeeder := range feederList {
			var feederNode *subregion.BaseDataTreeNode
			var radioNodes []*subregion.BaseDataTreeNode
			feederNode.Mrid = baseFeeder.Mrid
			feederNode.Name = baseFeeder.Name
			feederNode.ParentMrid = station.Mrid
			feederNode.FeederMrid = baseFeeder.Mrid
			feederNode.SubregionMrid = mrid
			feederNode.StationMrid = station.Mrid
			feederNode.Type = "feeder"
			// 查询台区列表，根据馈线ID和类型条件
			var radioAreaList []*tbaseradioarea.TBaseRadioArea
			s.srv.Store().GetGORMDB().Model(&tbaseradioarea.TBaseRadioArea{}).Where("feeder_mrid = ?", baseFeeder.Mrid).Find(&radioAreaList)
			for _, baseRadioArea := range radioAreaList {
				var radioNode *subregion.BaseDataTreeNode
				radioNode.Mrid = baseRadioArea.Mrid
				radioNode.Name = baseRadioArea.Name
				radioNode.ParentMrid = baseFeeder.Mrid
				radioNode.StationMrid = station.Mrid
				radioNode.FeederMrid = baseFeeder.Mrid
				radioNode.SubregionMrid = mrid
				radioNode.RadioAreaMrid = baseRadioArea.Mrid
				graphMain := baseRadioArea.GraphMain
				radioNode.GraphId = graphMain
				radioNode.Type = "radio"
				radioNodes = append(radioNodes, radioNode)
			}
			feederNode.Children = radioNodes
			feederNodes = append(feederNodes, feederNode)
		}
		stationNode.Children = feederNodes
		stationNodes = append(stationNodes, stationNode)
	}
	baseDataTreeNode.Children = stationNodes
	return baseDataTreeNode, nil
}

func (s *subregionService) GetRouteByEquipmentMrid(c *gin.Context, mrids []*string) ([]*subregion.EquipmentRouteVO, error) {
	if mrids == nil || len(mrids) == 0 {
		return []*subregion.EquipmentRouteVO{}, nil
	}
	return s.repo.GetRouteByEquipmentMrid(c, mrids)
}

func (s *subregionService) GetRouteByMrid(c *gin.Context, mrid string, tmp string) (subregion.RouteVo, error) {
	var routeVo subregion.RouteVo
	switch tmp {
	case "SubregionArea":
		routeVo, _ = s.repo.GetRouteByMrid(c, mrid)
		break
	case "Feeder":
		routeVo, _ = s.srv.Store().FeederRepository().GetRouteByMrid(c, mrid)
		break
	case "RadioArea":
		routeVo, _ = s.srv.Store().RadioAreaRepository().GetRouteByMrid(c, mrid)
		break
	case "ElectricityUser":
		routeVo, _ = s.srv.Store().ElectricityUserRepository().GetRouteByMrid(c, mrid)
		break
	default:
		log.Info("参数错误,未知类型")
		break
	}
	return routeVo, nil
}

func (s *subregionService) Add(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error) {
	res, err := s.repo.Add(context, t)
	if err != nil {
		return false, err
	}
	//todo 统计点生成逻辑
	return res, err
}

func (s *subregionService) Update(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error) {
	res, err := s.repo.Update(context, t)
	if err != nil {
		return false, err
	}
	//todo 统计点生成逻辑
	return res, err
}
func (s *subregionService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	return res, err
}

func (s *subregionService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	subregionMrids := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, subregionMrids)
	if err != nil {
		return false, err
	}
	return res, err
}

func (s *subregionService) List(context *gin.Context, mrid string, name string, aliasName string) ([]*subregion.SubregionVO, error) {
	res, err := s.repo.List(context, mrid, name, aliasName)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (s *subregionService) GetSubregion(context *gin.Context, mrid string) (*subregion.SubregionVO, error) {
	res, err := s.repo.GetSubregion(context, mrid)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (s *subregionService) Page(context *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, int, error) {
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return nil, 0, err
	}
	return res, total, err
}

func (s *subregionService) ListSubregion(context *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, error) {
	res, err := s.repo.ListSubregion(context, dto)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (s *subregionService) GetSubregionTree(context *gin.Context, mrid string) ([]*subregion.BaseDataTreeNode, error) {
	var stationNodes []*subregion.BaseDataTreeNode
	// 2. 查询厂站列表
	stations, _, err := s.srv.Store().StationRepository().List(context, mrid, 0, "")
	if err != nil {
		return nil, err
	}

	// 3. 查询所有馈线列表
	feeders, err := s.srv.Store().FeederRepository().ListAll(context)
	if err != nil {
		return nil, err
	}

	// 4. 查询所有台区列表
	radioAreas, err := s.srv.Store().RadioAreaRepository().ListAll(context)
	for _, station := range stations {
		// 厂站节点
		stationNode := &subregion.BaseDataTreeNode{
			Mrid:          station.Mrid,
			Name:          station.Name,
			SubregionMrid: mrid,
			GraphId:       station.MainPicture,
			ParentMrid:    mrid,
			Type:          "station",
			Children:      []*subregion.BaseDataTreeNode{},
		}
		stationNodes = append(stationNodes, stationNode)

		// 获取该厂站下的馈线列表
		var feederNodes []*subregion.BaseDataTreeNode
		for _, feeder := range feeders {
			// 检查 feeder.StationMrid 是否有效且等于当前厂站
			if feeder.StationMrid != "" && feeder.StationMrid == station.Mrid {
				// 馈线节点
				feederNode := &subregion.BaseDataTreeNode{
					Mrid:          feeder.Mrid,
					Name:          feeder.Name,
					SubregionMrid: mrid,
					StationMrid:   station.Mrid,
					ParentMrid:    station.Mrid,
					Type:          "feeder",
					GraphId:       feeder.MonitorGraph,
					Children:      []*subregion.BaseDataTreeNode{},
				}
				feederNodes = append(feederNodes, feederNode)

				// 获取该馈线下的台区列表
				var radioNodes []*subregion.BaseDataTreeNode
				for _, radioArea := range radioAreas {
					// 检查 radioArea.FeederMrid 是否有效且等于当前馈线
					if radioArea.FeederMrid != "" && radioArea.FeederMrid == feeder.Mrid {
						// 台区节点
						radioNode := &subregion.BaseDataTreeNode{
							Mrid:          radioArea.Mrid,
							Name:          radioArea.Name,
							SubregionMrid: mrid,
							StationMrid:   station.Mrid,
							FeederMrid:    feeder.Mrid,
							RadioAreaMrid: radioArea.Mrid,
							GraphId:       radioArea.GraphMain,
							Type:          "radio",
							ParentMrid:    feeder.Mrid,
						}
						radioNodes = append(radioNodes, radioNode)
					}
				}
				feederNode.Children = radioNodes
			}
		}
		stationNode.Children = feederNodes
	}
	return stationNodes, err
}

func (s *subregionService) GetSubregionTreeForZD(context *gin.Context, mrid string) (*subregion.BaseDataTreeNode, error) {
	// 1. 查询子区域
	subregionData, err := s.repo.GetSubregion(context, mrid)
	if err != nil {
		return nil, err
	}

	// 2. 查询厂站列表
	stations, _, err := s.srv.Store().StationRepository().List(context, mrid, 0, "")
	if err != nil {
		return nil, err
	}

	// 3. 查询所有馈线列表
	feeders, err := s.srv.Store().FeederRepository().ListAll(context)
	if err != nil {
		return nil, err
	}

	// 4. 查询所有台区列表
	radioAreas, err := s.srv.Store().RadioAreaRepository().ListAll(context)
	if err != nil {
		return nil, err
	}

	// 5. 构建变电站节点列表
	var stationNodes []*subregion.BaseDataTreeNode
	for _, station := range stations {
		// 厂站节点
		stationNode := &subregion.BaseDataTreeNode{
			Mrid:          station.Mrid,
			Name:          station.Name,
			SubregionMrid: mrid,
			GraphId:       station.MainPicture,
			ParentMrid:    mrid,
			Type:          "station",
			Children:      []*subregion.BaseDataTreeNode{},
		}
		stationNodes = append(stationNodes, stationNode)

		// 获取该厂站下的馈线列表
		var feederNodes []*subregion.BaseDataTreeNode
		for _, feeder := range feeders {
			// 检查 feeder.StationMrid 是否有效且等于当前厂站
			if feeder.StationMrid != "" && feeder.StationMrid == station.Mrid {
				// 馈线节点
				feederNode := &subregion.BaseDataTreeNode{
					Mrid:          feeder.Mrid,
					Name:          feeder.Name,
					SubregionMrid: mrid,
					StationMrid:   station.Mrid,
					ParentMrid:    station.Mrid,
					Type:          "feeder",
					GraphId:       feeder.MonitorGraph,
					Children:      []*subregion.BaseDataTreeNode{},
				}
				feederNodes = append(feederNodes, feederNode)

				// 获取该馈线下的台区列表
				var radioNodes []*subregion.BaseDataTreeNode
				for _, radioArea := range radioAreas {
					// 检查 radioArea.FeederMrid 是否有效且等于当前馈线
					if radioArea.FeederMrid != "" && radioArea.FeederMrid == feeder.Mrid {
						// 台区节点
						radioNode := &subregion.BaseDataTreeNode{
							Mrid:          radioArea.Mrid,
							Name:          radioArea.Name,
							SubregionMrid: mrid,
							StationMrid:   station.Mrid,
							FeederMrid:    feeder.Mrid,
							RadioAreaMrid: radioArea.Mrid,
							GraphId:       radioArea.GraphMain,
							Type:          "radio",
							ParentMrid:    feeder.Mrid,
						}
						radioNodes = append(radioNodes, radioNode)
					}
				}
				feederNode.Children = radioNodes
			}
		}
		stationNode.Children = feederNodes
	}

	// 6. 构建子区域节点
	subregionNode := &subregion.BaseDataTreeNode{
		Mrid:     mrid,
		Name:     subregionData.Name,
		Type:     "subregion",
		Children: stationNodes,
	}

	return subregionNode, nil
}

func (s *subregionService) ListSubregionAreaChild(context *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionChildVo, error) {
	// 1. 查询子区域列表
	list, err := s.repo.ListSubregion(context, dto)
	if err != nil {
		return nil, err
	}

	// 2. 初始化返回列表
	var listVo []*subregion.SubregionChildVo
	if len(list) == 0 {
		return listVo, nil
	}

	// 3. 过滤出没有父区域的子区域（顶级子区域）
	var topLevelSubregions []*subregion.SubregionVO
	for _, subregionItem := range list {
		if subregionItem.ParentMrid == "" {
			topLevelSubregions = append(topLevelSubregions, subregionItem)
		}
	}

	// 4. 构建子区域树形结构
	for _, subregionItem := range topLevelSubregions {
		subregionChildVo := &subregion.SubregionChildVo{
			Mrid:           subregionItem.Mrid,
			Name:           subregionItem.Name,
			AliasName:      subregionItem.AliasName,
			Description:    subregionItem.Description,
			PathName:       subregionItem.PathName,
			PathAliasName:  subregionItem.PathAliasName,
			RegionMrid:     subregionItem.RegionMrid,
			GraphMain:      subregionItem.GraphMain,
			Longitude:      subregionItem.Longitude,
			ParentMrid:     subregionItem.ParentMrid,
			Latitude:       subregionItem.Latitude,
			Type:           int(subregionItem.Type),
			ObjectCase:     subregionItem.ObjectCase,
			ObjectCaseFlag: int(subregionItem.ObjectCaseFlag),
			Children:       []*subregion.SubregionChildVo{},
		}

		// 5. 查询当前子区域的子区域列表
		subregionChild, err := s.repo.GetSubregionByParentMrid(context, subregionItem.Mrid)
		if err != nil {
			return nil, err
		}

		if len(subregionChild) == 0 {
			// 没有子区域，不设置 Children
		} else {
			// 转换为 SubregionChildVo 列表
			for _, child := range subregionChild {
				childVo := &subregion.SubregionChildVo{
					Mrid:           child.Mrid,
					Name:           child.Name,
					AliasName:      child.AliasName,
					Description:    child.Description,
					PathName:       child.PathName,
					PathAliasName:  child.PathAliasName,
					RegionMrid:     child.RegionMrid,
					ParentMrid:     child.ParentMrid,
					GraphMain:      child.GraphMain,
					Longitude:      child.Longitude,
					Latitude:       child.Latitude,
					Type:           int(child.Type),
					ObjectCase:     child.ObjectCase,
					ObjectCaseFlag: int(child.ObjectCaseFlag),
				}
				subregionChildVo.Children = append(subregionChildVo.Children, childVo)
			}
		}

		listVo = append(listVo, subregionChildVo)
	}

	return listVo, nil
}

func (s *subregionService) ListSubregionAreaChildPage(context *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionChildVo, int, error) {
	// 1. 查询子区域列表
	list, total, err := s.repo.Page(context, dto)
	if err != nil {
		return nil, 0, err
	}

	// 2. 初始化返回列表
	listVo := make([]*subregion.SubregionChildVo, 0)
	if len(list) == 0 {
		return listVo, 0, nil
	}

	// 3. 过滤出没有父区域的子区域（顶级子区域）
	var topLevelSubregions []*subregion.SubregionVO
	for _, subregionItem := range list {
		if subregionItem.ParentMrid == "" {
			topLevelSubregions = append(topLevelSubregions, subregionItem)
		}
	}
	// 4. 构建子区域树形结构
	for _, subregionItem := range topLevelSubregions {
		subregionChildVo := &subregion.SubregionChildVo{
			Mrid:           subregionItem.Mrid,
			Name:           subregionItem.Name,
			AliasName:      subregionItem.AliasName,
			Description:    subregionItem.Description,
			PathName:       subregionItem.PathName,
			PathAliasName:  subregionItem.PathAliasName,
			RegionMrid:     subregionItem.RegionMrid,
			GraphMain:      subregionItem.GraphMain,
			Longitude:      subregionItem.Longitude,
			Latitude:       subregionItem.Latitude,
			Type:           int(subregionItem.Type),
			ObjectCase:     subregionItem.ObjectCase,
			ObjectCaseFlag: int(subregionItem.ObjectCaseFlag),
			Children:       []*subregion.SubregionChildVo{},
		}
		// 5. 查询当前子区域的子区域列表
		subregionChild, err := s.repo.GetSubregionByParentMrid(context, subregionItem.Mrid)
		if err != nil {
			continue // Skip to the next iteration of the loop
		}
		if len(subregionChild) == 0 {
			// 没有子区域，不设置 Children
		} else {
			// 转换为 SubregionChildVo 列表
			for _, child := range subregionChild {
				childVo := &subregion.SubregionChildVo{
					Mrid:           child.Mrid,
					Name:           child.Name,
					AliasName:      child.AliasName,
					Description:    child.Description,
					PathName:       child.PathName,
					PathAliasName:  child.PathAliasName,
					RegionMrid:     child.RegionMrid,
					GraphMain:      child.GraphMain,
					Longitude:      child.Longitude,
					Latitude:       child.Latitude,
					Type:           int(child.Type),
					ObjectCase:     child.ObjectCase,
					ObjectCaseFlag: int(child.ObjectCaseFlag),
				}
				subregionChildVo.Children = append(subregionChildVo.Children, childVo)
			}
		}
		listVo = append(listVo, subregionChildVo)
	}
	return listVo, total, nil
}

func (s *subregionService) GetSubregionAreaChildList(context *gin.Context, mrid string) ([]*subregion.SubregionVO, error) {
	return s.repo.GetSubregionByParentMrid(context, mrid)
}

func (s *subregionService) GetSubregionAreaChildByStation(context *gin.Context, mrid string) (subregion.SubregionVO, error) {
	return s.repo.GetSubregionByStation(context, mrid)
}

func (s *subregionService) GetSubregionAreaTreeRPC(context *gin.Context, mrid string, flag bool) (*subregion.BaseMonitorTreeNode, error) {
	// 1. 查询子区域
	subregionData, err := s.repo.GetSubregion(context, mrid)
	if err != nil {
		return nil, err
	}
	if subregionData == nil {
		return nil, nil
	}
	// 2. 构建子区域节点
	baseMonitorTreeNode := &subregion.BaseMonitorTreeNode{
		Mrid:     subregionData.Mrid,
		Name:     subregionData.Name,
		Type:     "subregion",
		GraphId:  subregionData.GraphMain,
		Children: []*subregion.BaseMonitorTreeNode{},
	}
	// 3. 查询子区域下的供区列表
	subregionList, err := s.repo.GetSubregionByParentMrid(context, mrid)
	if err != nil {
		return nil, err
	}
	var subregionChild []*subregion.BaseMonitorTreeNode
	for _, subregionChildItem := range subregionList {
		baseMonitorTreeNodeChild := &subregion.BaseMonitorTreeNode{
			Mrid:         subregionChildItem.Mrid,
			Name:         subregionChildItem.Name,
			Type:         "powerArea",
			GraphId:      subregionChildItem.GraphMain,
			GraphContact: subregionChildItem.GraphContact,
			ParentMrid:   mrid,
			Children:     []*subregion.BaseMonitorTreeNode{},
		}
		// 4. 如果需要查询子节点（厂站和馈线）
		if flag {
			// 查询供区下的厂站列表
			stations, err := s.srv.Store().StationRepository().ListBySubregionChildMrid(context, subregionChildItem.Mrid)
			if err != nil {
				return nil, err
			}
			var stationNodes []*subregion.BaseMonitorTreeNode
			for _, stationItem := range stations {
				stationNode := &subregion.BaseMonitorTreeNode{
					Mrid:       stationItem.Mrid,
					Name:       stationItem.Name,
					Type:       "station",
					ParentMrid: subregionChildItem.Mrid,
					Children:   []*subregion.BaseMonitorTreeNode{},
				}
				// 查询厂站下的馈线列表
				feeders, err := s.srv.Store().FeederRepository().ListByStationMrid(context, stationItem.Mrid)
				if err != nil {
					return nil, err
				}
				var feederNodes []*subregion.BaseMonitorTreeNode
				for _, feederItem := range feeders {
					feederNode := &subregion.BaseMonitorTreeNode{
						Mrid:               feederItem.Mrid,
						Name:               feederItem.Name,
						Type:               "feeder",
						ParentMrid:         stationItem.Mrid,
						GraphId:            feederItem.MonitorGraph,
						ActiveBalanceGraph: feederItem.ActiveBalanceGraph,
					}
					feederNodes = append(feederNodes, feederNode)
				}
				stationNode.Children = feederNodes
				stationNodes = append(stationNodes, stationNode)
			}
			baseMonitorTreeNodeChild.Children = stationNodes
		}
		subregionChild = append(subregionChild, baseMonitorTreeNodeChild)
	}
	baseMonitorTreeNode.Children = subregionChild
	return baseMonitorTreeNode, nil
}
func (s *subregionService) GetById(c *gin.Context, mrid string) (*tbasesubregion.TBaseSubregion, error) {
	return s.repo.GetById(c, mrid)
}
