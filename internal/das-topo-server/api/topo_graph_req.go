package api

import (
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
)

// TopoGraphReq 拓扑图分页查询请求
// @Description 拓扑图分页查询请求参数，所有字段均为可选
type TopoGraphReq struct {
	// GraphName 图形名称，支持模糊查询
	GraphName *string `json:"graphName" example:"变电站主接线图"`

	// DirectoryID 目录ID，用于筛选指定目录下的拓扑图
	DirectoryID *string `json:"directoryId" example:"12345"`

	// GraphStatus 图状态
	// 可选值：UN_GEN(模型未生成)、CLEANING(模型清理中)、IN_CHANGING_VERSION(切换版本中)、
	// GENERATING(正在生成模型)、GENERATED_SUCCEED(生成模型成功)、GENERATED_FAIL(生成模型失败)
	GraphStatus *enums.GraphStatus `json:"graphStatus" example:"GENERATED_SUCCEED"`

	// 分页参数
	matev1.PageNoAndPageSizeQuery
}
