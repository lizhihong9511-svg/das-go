package api

import (
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopograph"
	"strconv"
	"time"
)

// TopoGraphResp 拓扑图视图对象
type TopoGraphResp struct {
	ID                 string            `json:"id"`
	GraphName          string            `json:"graphName"`
	CurrentVersion     int               `json:"currentVersion"`
	DirectoryID        string            `json:"directoryId"`
	GraphStatus        enums.GraphStatus `json:"graphStatus"`
	GraphStatusDesc    string            `json:"graphStatusDesc,omitempty"` // omitempty 表示为空时不序列化
	UpdateBy           string            `json:"updateBy,omitempty"`
	DrawType           enums.DrawType    `json:"drawType,omitempty"`
	ModelFailureReason string            `json:"modelFailureReason,omitempty"`
	FullDirectoryPath  string            `json:"fullDirectoryPath,omitempty"`
	CreateTime         time.Time         `json:"createTime"`
	UpdateTime         time.Time         `json:"updateTime"`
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
