package service

import "git.utapp.cn/das-go/internal/das-config-server/store"

type feederService struct {
	repo store.FeederRepository
}

func newFeederService(repo store.FeederRepository) *feederService {
	return &feederService{
		repo: repo,
	}
}

type FeederService interface {
}
