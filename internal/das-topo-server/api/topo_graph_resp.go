package api

import (
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopograph"
	"strconv"
	"time"
)

// TopoGraphResp 拓扑图视图对象
// @Description 拓扑图查询响应对象，包含图形基本信息、状态、版本等
type TopoGraphResp struct {
	// ID 拓扑图唯一标识
	// @Example "10001"
	ID string `json:"id" example:"10001"`

	// GraphName 图形名称
	// @Example "110kV变电站主接线图"
	GraphName string `json:"graphName" example:"110kV变电站主接线图"`

	// CurrentVersion 当前版本号
	// @Example 3
	CurrentVersion int `json:"currentVersion" example:"3"`

	// DirectoryID 所属目录ID
	// @Example "12345"
	DirectoryID string `json:"directoryId" example:"12345"`

	// GraphStatus 图状态
	// 可选值：UN_GEN(模型未生成)、CLEANING(模型清理中)、IN_CHANGING_VERSION(切换版本中)、
	// GENERATING(正在生成模型)、GENERATED_SUCCEED(生成模型成功)、GENERATED_FAIL(生成模型失败)
	// @Example "GENERATED_SUCCEED"
	GraphStatus enums.GraphStatus `json:"graphStatus" example:"GENERATED_SUCCEED"`

	// GraphStatusDesc 图状态中文描述
	// @Example "生成模型成功"
	GraphStatusDesc string `json:"graphStatusDesc,omitempty" example:"生成模型成功"`

	// UpdateBy 最后更新人
	// @Example "张三"
	UpdateBy string `json:"updateBy,omitempty" example:"张三"`

	// DrawType 绘图类型
	// 可选值：FEEDER(馈线)、LOWVOLTAGEAREAS(台区)、SUBSTATION(变电站)、SYSTEM(系统图)、
	// USERLOWVOLTAGEAREAS(用户图)、FEEDLOWVOLTAGEAREASUSER(专变台区图)、GEO(地理图)、TIE(联络图)
	// @Example "SUBSTATION"
	DrawType enums.DrawType `json:"drawType,omitempty" example:"SUBSTATION"`

	// ModelFailureReason 模型生成失败原因，仅在生成失败时有值
	// @Example "数据不完整，缺少必要的设备关联"
	ModelFailureReason string `json:"modelFailureReason,omitempty" example:"数据不完整，缺少必要的设备关联"`

	// FullDirectoryPath 完整目录路径
	// @Example "/变电站/110kV/主接线图/"
	FullDirectoryPath string `json:"fullDirectoryPath,omitempty" example:"/变电站/110kV/主接线图/"`

	// CreateTime 创建时间，ISO8601格式
	// @Example "2024-01-15T09:30:00+08:00"
	CreateTime time.Time `json:"createTime" example:"2024-01-15T09:30:00+08:00"`

	// UpdateTime 最后更新时间，ISO8601格式
	// @Example "2024-02-20T14:22:00+08:00"
	UpdateTime time.Time `json:"updateTime" example:"2024-02-20T14:22:00+08:00"`
}

func (t *TopoGraphResp) From(data *ttopograph.TTopoGraph) *TopoGraphResp {
	t.ID = strconv.FormatInt(data.ID, 10)
	t.GraphName = data.GraphName
	t.CurrentVersion = int(data.CurrentVersion.Int64)
	t.DirectoryID = strconv.FormatInt(data.DirectoryID.Int64, 10)
	t.UpdateBy = data.UpdateBy.String
	t.ModelFailureReason = data.ModelFailureReason.String

	// 转换枚举类型
	t.GraphStatus = enums.GraphStatus(data.GraphStatus.String)
	t.GraphStatusDesc = t.GraphStatus.Desc()

	t.DrawType = enums.DrawType(data.DrawType.String)

	// 处理时间
	t.CreateTime = data.CreateTime.Time
	t.UpdateTime = data.UpdateTime.Time
	return t
}
