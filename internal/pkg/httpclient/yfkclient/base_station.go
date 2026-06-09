package yfkclient

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

/**
 * @author wangshuo1
 * @time 2026/6/4 16:30
 * @desc
 * @version 1.0
 */

type baseStation struct {
	*baseClient
	addr string
}

func newBaseStation(c *baseClient) httpclient.BaseStationService {
	return &baseStation{
		baseClient: c,
		addr:       c.addr + "/config/base/station",
	}
}

func (b baseStation) GetById(mrid string) (*tbasestation.TBaseStation, bool) {
	//TODO implement me
	panic("implement me")
}
