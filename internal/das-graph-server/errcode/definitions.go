// Selected numbers from the reviewed catalog; only actually migrated codes are installed.
package errcode

import "git.utapp.cn/das-go/internal/pkg/messages"

// das-graph-server 服务码段：210000~219999（与 config-server 的 20 段隔离）。
const (
	// GraphErrDeviceNotFound 模型中不存在指定设备（按 ID 查图节点未命中）。
	GraphErrDeviceNotFound = 210101
	// GraphErrDeviceNotEnergized 设备不带电（供电路径追溯不到电源点）。
	GraphErrDeviceNotEnergized = 210102
	// GraphErrNoSubstation 图形无变电站（故障着色需以变电站母线段为上游起点）。
	GraphErrNoSubstation = 210103
	// GraphErrSubstationNoBusbar 变电站下无母线段（无法定位故障着色上游起点）。
	GraphErrSubstationNoBusbar = 210104
)

var definitions = []messages.Definition{
	{Code: GraphErrDeviceNotFound, Owner: "das-graph-server", HTTPStatus: 200, Params: map[string]messages.ParamType{"DeviceID": messages.StringParam}},
	{Code: GraphErrDeviceNotEnergized, Owner: "das-graph-server", HTTPStatus: 200, Params: map[string]messages.ParamType{"DeviceName": messages.StringParam}},
	{Code: GraphErrNoSubstation, Owner: "das-graph-server", HTTPStatus: 200},
	{Code: GraphErrSubstationNoBusbar, Owner: "das-graph-server", HTTPStatus: 200, Params: map[string]messages.ParamType{"SubstationID": messages.StringParam}},
}
