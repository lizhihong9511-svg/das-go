// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-graph-server"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	_ "go.uber.org/automaxprocs"
	"time"
)

//go:generate swag init  -d ./,../../internal/das-graph-server/controller -o ../../api-doc/swagger/das-graph-server  --parseDependency --parseInternal

//go:generate cmd /V:ON /C "set GOOS=linux&& set GOARCH=arm64&& go build -o das-graph-server main.go"

var (
	BuildEnv     = "dev"
	BuildTime    = time.Now().Format("2006-01-02 15:04:05")
	BuildVersion = "unknown"
)

func init() {
	log.Infof("**************************************************")
	log.Infof("发行版本:%s", BuildEnv)
	log.Infof("构建时间:%s", BuildTime)
	log.Infof("版本号:%s", BuildVersion)
	log.Infof("**************************************************")
}
func main() {

	das_graph_server.NewApp("das-graph-server").Run()
}
