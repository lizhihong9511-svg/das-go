package main

import (
	"git.utapp.cn/das-go/internal/das-forecast-server"
	_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-forecast-server/controller -o ../../api-doc/swagger/das-config-server   --parseDependency --parseInternal
func main() {
	das_forecast_server.NewApp("das-forecast-server").Run()
}
