// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-fault-server"
	_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-fault-server/controller -o ../../api-doc/swagger/das-fault-server   --parseDependency --parseInternal

//go:generate cmd /V:ON /C "set GOOS=linux&& set GOARCH=arm64&& go build -o das-fault-server main.go"
func main() {
	das_fault_server.NewApp("das-fault-server").Run()
}
