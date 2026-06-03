package yfkclient

import (
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

/**
 * @author wangshuo1
 * @time 2026/5/29 16:15
 * @desc
 * @version 1.0
 */

type feederClient struct {
	*baseClient
	addr string
}

func newFeeder(c *baseClient) httpclient.FeederService {
	return &feederClient{
		baseClient: c,
		addr:       c.addr + "/config/base/feeder",
	}
}

func (c *feederClient) GetFeeder(mrid string) (*api.TBaseFeeder, error) {
	return nil, errors.New("TODO: GetFeeder 需要实现对应的 HTTP 调用")

}
