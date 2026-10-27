// @File run.go
// @Description 定义服务启动方法
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_config_server

import (
	"git.utapp.cn/das-go/internal/das-config-server/config"
	"git.utapp.cn/das-go/internal/pkg/i18n"
)

// Run 运行指定的服务, 这里需是阻塞的
func Run(cfg *config.Config, translations ...*i18n.Foundation) error {
	server, err := createAPIServer(cfg)
	if err != nil {
		return err
	}
	if len(translations) > 0 {
		server.translations = translations[0]
	}

	return server.PrepareRun().Run()
}
