// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-config-server"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-config-server/controller -o ../../api-doc/swagger/das-config-server   --parseDependency --parseInternal

//go:generate cmd /V:ON /C "set GOOS=linux&& set GOARCH=arm64&& go build -o das-config-server main.go"
func main() {
	das_config_server.NewApp("das-config-server").Run()
}
