// @File run.go
// @Description 定义服务启动方法
// @Author  wuhanqin

package das_forecast_server

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/config"
	"git.utapp.cn/das-go/internal/pkg/i18n"
)

// Run 运行指定的服务, 这里需是阻塞的
func Run(cfg *config.Config) error {
	translations, err := i18n.PrepareRemoteFromConfig("das-forecast-server")
	if err != nil {
		return err
	}
	defer translations.Close()
	server, err := createAPIServer(cfg)
	if err != nil {
		return err
	}

	server.translations = translations
	return server.PrepareRun().Run()
}
