package service

import "git.utapp.cn/das-go/internal/das-config-server/store"

type radioAreaService struct {
	repo store.RadioAreaRepository
}

func newRadioAreaService(repo store.RadioAreaRepository) *radioAreaService {
	return &radioAreaService{
		repo: repo,
	}
}

type RadioAreaService interface {
}
