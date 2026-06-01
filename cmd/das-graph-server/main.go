// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-graph-server"
	_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-graph-server/controller -o ../../api-doc/swagger/das-graph-server  --parseDependency --parseInternal

func main() {

	das_graph_server.NewApp("das-graph-server").Run()
}
