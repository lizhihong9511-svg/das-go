// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-topo-server"
	_ "go.uber.org/automaxprocs"
)

func main() {
	das_topo_server.NewApp("das-topo-server").Run()
}
