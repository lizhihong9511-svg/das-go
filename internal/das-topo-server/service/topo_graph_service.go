package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/store"
)

type TopoGraphService interface {
	GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphResp, int64, error)
}
type topoGraphService struct {
	repo store.TopoGraphRepository
}

func newTopoGraphService(repo store.TopoGraphRepository) TopoGraphService {
	return &topoGraphService{
		repo: repo,
	}
}

func (s *topoGraphService) GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphResp, int64, error) {
	list, total, err := s.repo.Page(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	var result []*api.TopoGraphResp
	for _, item := range list {
		result = append(result, (&api.TopoGraphResp{}).From(item))
	}
	return result, total, nil
}
