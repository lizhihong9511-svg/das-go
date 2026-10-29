// @File run.go
// @Description 定义服务启动方法
// @Author  liuweihao
// @Create  2026/09/23

package das_basic_server

import (
	"git.utapp.cn/das-go/internal/das-basic-server/config"
	"git.utapp.cn/das-go/internal/pkg/i18n"
)

// Run 运行指定的服务, 这里需是阻塞的
func Run(cfg *config.Config) error {
	translations, err := i18n.PrepareRemoteFromConfig("das-basic-server")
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
