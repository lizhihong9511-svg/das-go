package api

import "time"

/**
 * @author wangshuo1
 * @time 2026/6/10 16:26
 * @desc
 * @version 1.0
 */

// LoadStatisticsStatus 负荷统计状态表
// 对应表：load_statistics_status
type LoadStatisticsStatus struct {
	// 主键ID
	ID string `gorm:"column:id;primaryKey"` // 对应 @TableId(type = IdType.INPUT)

	// 数据时间点
	DataTime time.Time `gorm:"column:data_time"`

	// 状态：0-写入中，1-写入完成
	Status int `gorm:"column:status"`

	// 应写入的图数量
	GraphCount int `gorm:"column:graph_count"`

	// 已完成写入的图数量
	CompletedGraphCount int `gorm:"column:completed_graph_count"`

	// 开始写入时间
	StartTime time.Time `gorm:"column:start_time"`

	// 完成写入时间
	EndTime time.Time `gorm:"column:end_time"`
}

// TableName 指定表名
func (LoadStatisticsStatus) TableName() string {
	return "load_statistics_status"
}
