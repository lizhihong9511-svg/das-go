// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-topo-server"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-topo-server/controller -o ../../api-doc/swagger/das-topo-server   --parseDependency --parseInternal

func main() {
	das_topo_server.NewApp("das-topo-server").Run()
}
