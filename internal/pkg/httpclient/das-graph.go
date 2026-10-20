package httpclient

import (
	"context"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
)

type DasGraphClient interface {
	TopoAnalysisService() TopoAnalysisService
	SnapService() SnapService
}

// SnapService 拓扑快照服务（对应Java snapDubbo/snapService/colorDubbo）
type SnapService interface {
	// ExportSnapGraphToFile 导出当前拓扑快照到文件，返回快照文件名
	ExportSnapGraphToFile(ctx context.Context, graphId string) (string, error)
	// GetSwitchIdsFromSnap 获取快照中开关设备id列表（对应Java snapDubbo.getSwitchIdsFromSnap，下游待补齐）
	GetSwitchIdsFromSnap(ctx context.Context, snapName string) ([]string, error)
	// GetSnapGraphFromFile 读取快照图形（对应Java snapService.getSnapGraphFromFile，下游待补齐）
	GetSnapGraphFromFile(ctx context.Context, snapName string) (*api.SnapGraphDTO, error)
	// SnapIslandColor 快照岛着色（对应Java colorDubbo.snapIslandColor，下游待补齐）
	SnapIslandColor(ctx context.Context, snapName string, yxData map[string]*api.DeviceYxData) ([]*api.IslandDTO, error)
}

type TopoAnalysisService interface {
	GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error)
	QueryOutputSwitchByFeederId(ctx context.Context, feederId string) (*api.NodeDTO, error)
	QueryAllOutputSwitchBusbarSectionPairMap(ctx context.Context) (*api.OutputSwitchBusbarSectionPair, error)
	QueryAllOutputSwitchList(ctx context.Context) ([]*api.SwitchDTO, error)
	QueryRelationShipByGraphId(ctx context.Context, graphId, outputBreakerId string) (*api.TreeNodeDTO, error)
	QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)
	QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) ([]*api.SwitchRelationship, error)
	SearchFaultUpstreamBreakerById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error)
	QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, switchId, graphId string) ([]*api.SwitchDTO, error)
	SearchFaultUpstreamOpenSwitchById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error)
	QuerySwitchByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)
	QueryRelatedOpenSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.SwitchDTO, error)
	QueryBusbarSectionPathBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.NodeDTO, error)
	SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string,
		switchDTOList []api.SwitchDTO) (map[*api.SwitchDTO][]*api.SwitchDTO, error)
	QuerySingleNode(ctx context.Context, id string) (*api.NodeDTO, error)
	SearchFaultAreaSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error)
	SearchFaultDownstreamLinkSwitchById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error)
	QueryOneFeedRelatedBySwitchId(ctx context.Context, feederId, switchId string) (*api.GraphFaData, error)
	QueryAllFeedRelatedBySwitchId(ctx context.Context, feederId, switchId string) (*api.GraphFaData, error)
	QueryFeederByOutputSwitchId(ctx context.Context, outputSwitchId string) (*api.FeederDTO, error)
	QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) ([]*api.NodeDTO, error)
	OrderNearestTransformerList(ctx context.Context, deviceId string, transformerIds []string) ([]*api.BalanceRespDTO, error)
	QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error)
	QueryNodeMapByIds(ctx context.Context, ids []string) (map[string]*api.NodeDTO, error)
	GetDeviceElectricSides(ctx context.Context, graphId, switchId string) ([]*api.DeviceElectricSide, error)
	QueryAssetKindMapByGraphId(ctx context.Context, graphId string) (map[string]string, error)
	QueryRelationShipMapByGraphId(ctx context.Context, graphId string) (map[string][]map[string]string, error)
}
