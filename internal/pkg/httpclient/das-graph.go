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
}
