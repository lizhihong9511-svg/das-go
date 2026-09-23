// @File run.go
// @Description 定义服务启动方法
// @Author  wuhanqin

package das_forecast_server

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/config"
)

// Run 运行指定的服务, 这里需是阻塞的
func Run(cfg *config.Config) error {
	server, err := createAPIServer(cfg)
	if err != nil {
		return err
	}

	return server.PrepareRun().Run()
}
