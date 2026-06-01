// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server"
	_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-dispatch-server/controller -o ../../api-doc/swagger/das-dispatch-server   --parseDependency --parseInternal

func main() {
	das_dispatch_server.NewApp("das-dispatch-server").Run()
}
