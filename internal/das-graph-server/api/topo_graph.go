package api

import (
	"mime/multipart"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/pkg/converter"
)

type TopoGraphVOTree struct {
	ParentId    string  `json:"-"`
	Name        string  `json:"name"`
	Mrid        string  `json:"mrid"`
	NodeType    string  `json:"nodeType"`
	DirectoryId *string `json:"directoryId"`
	// GraphId 拓扑图唯一标识
	GraphId string `json:"graphId" example:"10001"`
	// GraphName 图形名称
	GraphName string `json:"graphName" example:"110kV变电站主接线图"`
	// DrawType 图类型
	DrawType string `json:"drawType,omitempty" example:"SUBSTATION"`
	// CurrentVersion 当前版本号
	CurrentVersion int `json:"currentVersion" example:"3"`
	// UpdateBy 最后更新人
	UpdateBy string `json:"updateBy,omitempty" example:"张三"`
	// UpdateTime 最后更新时间
	UpdateTime *time.Time         `json:"updateTime" example:"2024-02-20T14:22:00+08:00"`
	Children   []*TopoGraphVOTree `json:"children"`
	HasCimFile bool               `json:"hasCimFile"`
	ExtendProp map[string]string  `json:"extend_prop" `
}

// TopoGraphVO 拓扑图视图对象
// @Description 拓扑图查询响应对象，包含图形基本信息、状态、版本等
// TopoGraphVO 拓扑图形VO（前端展示用）
type TopoGraphVO struct {
	// ID 拓扑图唯一标识
	ID string `json:"id" example:"10001"`

	// GraphName 图形名称
	GraphName string `json:"graphName" example:"110kV变电站主接线图"`

	// CurrentVersion 当前版本号
	CurrentVersion int `json:"currentVersion" example:"3"`

	// DirectoryID 所属目录ID
	DirectoryID string `json:"directoryId" example:"12345"`

	// GraphStatus 图状态
	GraphStatus string `json:"graphStatus" example:"GENERATED_SUCCEED"`

	// GraphStatusDesc 图状态中文描述
	GraphStatusDesc string `json:"graphStatusDesc,omitempty" example:"生成模型成功"`

	// UpdateBy 最后更新人
	UpdateBy string `json:"updateBy,omitempty" example:"张三"`

	// AutoFlag 自动成图标志：1表示自动成图生成，0表示传统方式
	AutoFlag int `json:"autoFlag" example:"1"`

	// DrawType 图类型
	DrawType string `json:"drawType,omitempty" example:"SUBSTATION"`

	// DrawTypeDesc 图类型中文描述
	DrawTypeDesc string `json:"drawTypeDesc,omitempty" example:"变电站"`

	// ModelFailureReason 生成模型失败原因
	ModelFailureReason string `json:"modelFailureReason,omitempty" example:"数据不完整"`

	// CreateTime 创建时间
	CreateTime *time.Time `json:"createTime" example:"2024-01-15T09:30:00+08:00"`

	// UpdateTime 最后更新时间
	UpdateTime        *time.Time `json:"updateTime" example:"2024-02-20T14:22:00+08:00"`
	FullDirectoryPath string     `json:"fullDirectoryPath"`
}

func (v *TopoGraphVO) FromModel(model *ttopograph.TTopoGraph) *TopoGraphVO {
	v.ID = strconv.FormatInt(model.ID, 10)
	v.GraphName = model.GraphName
	v.CurrentVersion = converter.IntValue(model.CurrentVersion)
	v.DirectoryID = strconv.FormatInt(converter.Int64Value(model.DirectoryID), 10)
	v.UpdateBy = converter.StringValue(model.UpdateBy)
	v.ModelFailureReason = converter.StringValue(model.ModelFailureReason)
	v.AutoFlag = converter.IntValue(model.AutoFlag)

	// 状态枚举转换
	if model.GraphStatus != nil {
		status := enums.GraphStatus(*model.GraphStatus)
		v.GraphStatus = string(status)
		v.GraphStatusDesc = status.Desc()
	}

	// 图类型枚举转换
	if model.DrawType != nil {
		drawType := enums.DrawTypeEnum(*model.DrawType)
		v.DrawType = string(drawType)
		v.DrawTypeDesc = drawType.Desc()
	}

	// 时间处理
	v.CreateTime = model.CreateTime
	v.UpdateTime = model.UpdateTime

	return v

}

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

	PageIndex int `json:"pageIndex" `
	PageSize  int `json:"pageSize"`
}

// BatchImportReq 批量导入请求参数
type BatchImportReq struct {
	Files          []*multipart.FileHeader `form:"files" binding:"required"`
	DirectoryID    int64                   `form:"directoryId" binding:"required"`
	DrawType       string                  `form:"drawType" binding:"required"`
	ToPreHandleSvg bool                    `form:"toPreHandleSvg"`
	UpdateBy       string                  `form:"updateBy"`
	IsGetCim       *bool                   `form:"isGetCim"`
	IsGetSvg       *bool                   `form:"isGetSvg"`
}

type BindUsfFileToLedgerReq struct {
	File     *multipart.FileHeader `form:"file" binding:"required"`
	Mrid     string                `form:"mrid" binding:"required"`
	Type     string                `json:"type" form:"type"` //站线台用户类型
	DrawType string                `form:"drawType" binding:"required"`
	UpdateBy string                `form:"updateBy"`
	IsGetCim bool                  `form:"isGetCim"`
	IsGetSvg bool                  `form:"isGetSvg"`
}

// GetIsGetCim 获取IsGetCim，默认true
func (r *BatchImportReq) GetIsGetCim() bool {
	if r.IsGetCim == nil {
		return true
	}
	return *r.IsGetCim
}

// GetIsGetSvg 获取IsGetSvg，默认true
func (r *BatchImportReq) GetIsGetSvg() bool {
	if r.IsGetSvg == nil {
		return true
	}
	return *r.IsGetSvg
}

// SimpleGraphFileInfoVO 简单图形文件信息VO
type SimpleGraphFileInfoVO struct {
	// FileName 带后缀的文件名
	FileName string `json:"fileName"`

	// TopoFileType 对应的拓扑文件类型
	TopoFileType enums.TopoFileTypeEnum `json:"topoFileType"`

	// Suffix 文件后缀
	Suffix string `json:"suffix"`

	// File 对应文件
	File *multipart.FileHeader `json:"-"`
}

// BatchUploadCIMFileReq 批量上传CIM文件请求参数
type BatchUploadCIMFileReq struct {
	Files                []*multipart.FileHeader `form:"files"`
	SubregionId          string                  `form:"subregionId" binding:"required"`
	DirectoryId          int64                   `form:"directoryId"`
	GraphId              int64                   `form:"graphId,string" `
	DrawType             enums.DrawTypeEnum      `form:"drawType" binding:"required"`
	UpdateBy             string                  `form:"updateBy"`
	GenUserGraphFlag     bool                    `form:"genUserGraphFlag"`
	AlgorithmType        string                  `form:"algorithmType"`
	UserGraphDirectoryId int64                   `form:"userGraphDirectoryId"`
}

// BatchUploadResultVO 批量上传结果
type BatchUploadResultVO struct {
	// FailureFiles 失败文件列表
	FailureFiles []string `json:"failureFiles"`

	// SuccessFiles 成功文件列表
	SuccessFiles []string `json:"successFiles"`

	// Description 描述
	Description string `json:"description"`
}

type LowVoltageAreasInfo struct {
	// 所属变压器id
	BelongToPowerTransformer string `json:"belongToPowerTransformer"`

	// 所属变压器名称
	BelongToPowerTransformerName string `json:"belongToPowerTransformerName"`

	// 所属变压器类型
	BelongToPowerTransformerType string `json:"belongToPowerTransformerType"`

	// 台区id
	LowVoltageAreaId string `json:"lowVoltageAreaId"`

	// 存量变压器id
	CompatId string `json:"compatId"`

	// 变压器上面的断路器信息
	BreakerInfoMap map[string]string `json:"breakerInfoMap"`
}

// GraphVersionVO 图形版本信息
// @Description 图形版本信息视图对象
type GraphVersionVO struct {
	// 图形名字
	// @Description 图形名字
	GraphName string `json:"graphName" example:"10kV桃71桃隧线单线图"`
	// 版本
	// @Description 版本号
	Version int `json:"version" example:"7"`
	// 上传时间
	// @Description 上传时间
	CreateTime time.Time `json:"createTime" example:"2026-03-20T15:23:28+08:00"`
	// 图形id
	// @Description 图形ID（字符串格式）
	GraphID string `json:"graphId" example:"1889974239409283073"`
}

type GraphVersionPageQuery struct {
	GraphID   int64 `json:"graphId,string" example:"1889974239409283073"`
	PageIndex int   `json:"pageIndex" example:"1"`
	PageSize  int   `json:"pageSize" example:"1"`
}

// TreeNodeDTO 多叉树结构
type TreeNodeDTO struct {
	ID         string            `json:"id"`         // 自己的ID
	ParentID   string            `json:"parentId"`   // 父节点ID
	Attributes map[string]string `json:"attributes"` // 属性
	Children   []*TreeNodeDTO    `json:"children"`   // 子节点对象集合
}

// GraphFaData : ut.das.module.topo.api.toolbox.dto.GraphFaData
type GraphFaData struct {
	// 邻接表：SwitchDTO -> 下游设备集合
	AdjacencyMap map[*SwitchDTO]map[*SwitchDTO]struct{} `json:"adjacencyMap"`

	// 父节点映射：子节点 -> 父节点
	ParentMap map[*SwitchDTO]*SwitchDTO `json:"parentMap"`
}

// GenerateDedicatedAreaDiagramReq 生成专变台区图请求参数
type GenerateDedicatedAreaDiagramReq struct {
	RadioName       string `json:"radioName"`
	RadioMrid       string `json:"radioMrid"`
	TransformerName string `json:"transformerName"`
	TransformerMrid string `json:"transformerMrid"`
	// 操作人
	UpdateBy string `json:"updateBy"`
	// 是否更新用户图
	IsUpdateUserGraph bool `json:"isUpdateUserGraph"`
}
type GenerateFeederBalanceDiagramReq struct {
	// 馈线id
	FeederMrid string `json:"feederMrid" binding:"required"`
	FeederName string `json:"feederName"`
	// 无功控制图存储目录
	ReactiveControlDiagramDirectory string `json:"reactiveControlDiagramDirectory"`
	// 平衡图存储目录
	BalanceDiagramDirectory string `json:"balanceDiagramDirectory"`
	UpdateBy                string `json:"updateBy"`
}

// DeviceElectricSide 设备电气侧信息 (对应Java: ut.das.module.topo.api.dto.DeviceElectricSide)
type DeviceElectricSide struct {
	Id            string   `json:"id"`
	Type          SideType `json:"type"`
	PowerDeviceId string   `json:"powerDeviceId"`
}

// SideType 侧类型枚举 (POWER_SIDE-电源侧, LOAD_SIDE-负荷侧)
type SideType string

const (
	SideTypePowerSide SideType = "POWER_SIDE" // 电源侧
	SideTypeLoadSide  SideType = "LOAD_SIDE"  // 负荷侧
)
