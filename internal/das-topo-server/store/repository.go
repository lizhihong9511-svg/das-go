package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopograph"
)

// TopoGraphRepository 图拓扑数据访问接口
type TopoGraphRepository interface {
	Page(ctx context.Context, filter *api.TopoGraphReq) ([]*ttopograph.TTopoGraph, int64, error)
}
