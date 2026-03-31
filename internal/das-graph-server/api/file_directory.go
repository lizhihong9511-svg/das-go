package api

import (
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"time"
)

// AddDirectoryDTO 新增文件夹请求
type AddDirectoryDTO struct {
	DirectoryName string `json:"directoryName" description:"目录名称"`
	ParentID      *int64 `json:"parentId,string" description:"父id"`
}

// DelDirectoryDTO 删除文件夹请求
type DelDirectoryDTO struct {
	DirectoryID int64 `json:"directoryId,string" description:"目录id"`
}

// DelGraphFileDTO 删除图形文件请求
type DelGraphFileDTO struct {
	GraphID int64 `json:"graphId" description:"图id"`
	Version int   `json:"version" description:"版本"`
}

// TopoFileDTO 拓扑文件请求
type TopoFileDTO struct {
	FileType enums.TopoFileTypeEnum `json:"fileType" description:"文件类型"`
	File     OssFile                `json:"file" description:"文件信息"`
}

// TopoFileUploadDTO 拓扑文件上传请求
type TopoFileUploadDTO struct {
	ID              int64         `json:"id" description:"拓扑图唯一标识"`
	DirectoryID     int64         `json:"directoryId,string" description:"所在的目录id"`
	GraphName       string        `json:"graphName" description:"图形名字（唯一）"`
	UpdateBy        string        `json:"updateBy" description:"更新人"`
	TopoFileDTOList []TopoFileDTO `json:"topoFileDTOList" description:"拓扑文件列表，相同类型的只会保存最后一个文件"`
}

// UpdateDirectoryDTO 更新文件夹请求
type UpdateDirectoryDTO struct {
	AddDirectoryDTO
	DirectoryID int64 `json:"directoryId,string" description:"目录id"`
}

// OssFile OSS文件信息
type OssFile struct {
	FilePath      string    `json:"filePath" description:"文件地址"`
	Domain        string    `json:"domain" description:"域名地址"`
	Name          string    `json:"name" description:"保存的文件名"`
	OriginalName  string    `json:"originalName" description:"原始文件名"`
	Hash          string    `json:"hash" description:"文件hash值"`
	Size          int64     `json:"size" description:"文件大小"`
	PutTime       time.Time `json:"putTime" description:"文件上传时间"`
	ContentType   string    `json:"contentType" description:"文件contentType"`
	FileDirectory string    `json:"fileDirectory" description:"文件目录"`
}

// FileDirectoryTreeVO 文件夹树响应
type FileDirectoryTreeVO struct {
	ID            string                 `json:"id" description:"目录id"`
	DirectoryName string                 `json:"directoryName" description:"目录名称"`
	ParentID      *string                `json:"parentId,omitempty" description:"父id"`
	Children      []*FileDirectoryTreeVO `json:"children,omitempty" description:"子节点"`
}

// GraphDirectoryTreeVO 图形-文件夹树响应
type GraphDirectoryTreeVO struct {
	ID            string                 `json:"id,string" description:"如果是目录，那么是目录id；如果是图形，则是图形id"`
	Name          string                 `json:"name" description:"名称：图形或者目录名称"`
	DirectoryFlag bool                   `json:"directoryFlag" description:"目录标志，true代表是目录"`
	HasChild      *bool                  `json:"hasChild,omitempty" description:"是否有孩子节点，图形没有孩子节点"`
	ParentID      string                 `json:"parentId,string" description:"父id，目录id"`
	Children      []GraphDirectoryTreeVO `json:"children" description:"子节点"`
}
