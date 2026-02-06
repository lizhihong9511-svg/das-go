// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

func main() {
	das_dispatch_server.NewApp("das-config-server").Run()
}
