package api

import (
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
)

type TopoGraphReq struct {
	GraphName   *string            `json:"graphName"`    // 图形名字
	DirectoryID *string            `json:"directoryId"`  // 文件夹id
	GraphStatus *enums.GraphStatus `json:"graphStatus" ` // 图状态
	matev1.PageNoAndPageSizeQuery
}
