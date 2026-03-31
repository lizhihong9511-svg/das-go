// 包含RESTful和grpc服务
package main

import (
	"git.utapp.cn/das-go/internal/das-graph-server"
	_ "go.uber.org/automaxprocs"
)

//go:generate swag init  -d ./,../../internal/das-graph-server/controller -o ../../api-doc/swagger/das-graph-server   --parseDependency --parseInternal

//go:generate cmd /V:ON /C "set GOOS=linux&& set GOARCH=arm64&& go build -o das-graph-server main.go"

func main() {
	das_graph_server.NewApp("das-graph-server").Run()
}
