// 包含RESTful服务
package main

import (
	"git.utapp.cn/das-go/internal/das-basic-server"
	_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init -d ./,../../internal/das-basic-server/controller -o ../../api-doc/swagger/das-basic-server --parseDependency --parseInternal

//go:generate cmd /V:ON /C "set GOOS=linux&& set GOARCH=arm64&& go build -o das-basic-server main.go"
func main() {
	das_basic_server.NewApp("das-basic-server").Run()
}
