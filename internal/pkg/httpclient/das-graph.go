package httpclient

import (
	"git.utapp.cn/das-go/internal/das-graph-server/api"
)

type DasGraphClient interface {
	TopoAnalysisService() TopoAnalysisService
}

type TopoAnalysisService interface {
	GetRunMode(graphId string) (*api.RunModeDTO, error)
	QueryOutputSwitchByFeederId(feederId string) (*api.NodeDTO, error)
	QueryAllOutputSwitchBusbarSectionPairMap() (*api.OutputSwitchBusbarSectionPair, error)
	QueryAllOutputSwitchList() ([]*api.SwitchDTO, error)
	QueryBreakerByGraphId(graphId string) (map[string]map[string]string, error)
	QueryRelationshipOfSwitchByGraphId(graphId string) ([]*api.SwitchRelationship, error)
	SearchFaultUpstreamBreakerById(graphId, switchId string) ([]*api.SwitchDTO, error)
	QueryLowVoltageSwitchByFaultAreaSwitchId(switchId, graphId string) ([]*api.SwitchDTO, error)
	// 以下接口供故障模拟使用（待对接 das-graph-server HTTP 接口）
	QuerySingleNode(graphId string, propertyMap map[string]string) (*api.NodeDTO, error)
	SearchFaultAreaSwitchBySwitchId(graphId, switchId string) ([]*api.SwitchDTO, error)
	SearchFaultDownstreamLinkSwitchById(graphId, switchId string) ([]*api.SwitchDTO, error)
	SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(graphId string, switchDTOs []*api.SwitchDTO) (map[string][]*api.SwitchDTO, error)
}
