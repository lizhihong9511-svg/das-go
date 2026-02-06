package main

// 生成文档
//go:generate swagger generate spec -o ../../api-doc/swagger/das-topo-server/v1/swagger.yaml --scan-models

// 启动文档服务
//go:generate swagger serve -F=redoc --no-open --port 36666 ../../api-doc/swagger/das-topo-server/v1/swagger.yaml

import (
	_ "git.utapp.cn/das-go/api-doc/swagger/das-topo-server/v1/docs"
)

func main() {
}
