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
	QueryRelationShipByGraphId(graphId, outputBreakerId string) (*api.TreeNodeDTO, error)
	QueryBreakerByGraphId(graphId string) (map[string]map[string]string, error)
	QueryRelationshipOfSwitchByGraphId(graphId string) ([]*api.SwitchRelationship, error)
	SearchFaultUpstreamBreakerById(graphId, switchId string) ([]*api.SwitchDTO, error)
	QueryLowVoltageSwitchByFaultAreaSwitchId(switchId, graphId string) ([]*api.SwitchDTO, error)
	SearchFaultUpstreamOpenSwitchById(graphId, switchId string) ([]*api.SwitchDTO, error)
	QuerySwitchByGraphId(graphId string) (map[string]map[string]string, error)
	QueryRelatedOpenSwitchBySwitchId(graphId, switchId string) ([][]*api.SwitchDTO, error)
	QueryBusbarSectionPathBySwitchId(graphId, switchId string) ([][]*api.NodeDTO, error)
	SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(graphId string,
		switchDTOList []api.SwitchDTO) (map[*api.SwitchDTO][]*api.SwitchDTO, error)
	QuerySingleNode(id string) (*api.NodeDTO, error)
	SearchFaultAreaSwitchBySwitchId(graphId, switchId string) ([]*api.SwitchDTO, error)
	SearchFaultDownstreamLinkSwitchById(graphId, switchId string) ([]*api.SwitchDTO, error)
	QueryOneFeedRelatedBySwitchId(feederId, switchId string) (*api.GraphFaData, error)
	QueryAllFeedRelatedBySwitchId(feederId, switchId string) (*api.GraphFaData, error)
	QueryFeederByOutputSwitchId(outputSwitchId string) (*api.FeederDTO, error)
	QueryRelatedSwitchByTransformerId(transformerId string) ([]*api.NodeDTO, error)
	OrderNearestTransformerList(deviceId string, transformerIds []string) ([]*api.BalanceRespDTO, error)
	QueryAdjacentFaGraphAndFeederTopology(feederId string) (map[string]string, error)
	QueryNodeMapByIds(ids []string) (map[string]*api.NodeDTO, error)
	GetDeviceElectricSides(graphId, switchId string) ([]*api.DeviceElectricSide, error)
	QueryAssetKindMapByGraphId(graphId string) (map[string]string, error)
	QueryRelationShipMapByGraphId(graphId string) (map[string][]map[string]string, error)
}
