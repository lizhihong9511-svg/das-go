package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"testing"
)

func TestTopoAnalysisService_IslandColor(t *testing.T) {

	_ = graphdatabase.InitGraphDatabase(&options.FalkordbOptions{
		Addr:     "192.168.52.184:6380",
		Username: "",
		Password: "GD5TKExU#Iu2wXm0",
	})
	_, _ = redis.GetClient(&redis.Option{Addrs: []string{"192.168.52.184:6379"}, Password: "RD5TKExE#Id2wXs1", Username: ""})
	srv := NewService()
	_, _ = srv.TopoAnalysisService().IslandColor(context.Background(), "1894646527285030914")
}

func TestPointerEquals(t *testing.T) {
	var data = map[string]*model.GraphNode{}
	data["1"] = &model.GraphNode{}
	p1 := data["1"]
	p2 := data["1"]
	t.Log(p1 == p2)
}
