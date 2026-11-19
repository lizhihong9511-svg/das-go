package api

/**
 * @author wangshuo1
 * @desc 故障脏数据清理请求/响应DTO
 * @version 1.0
 */

// FaultDirtyDataCleanReqDTO 脏数据清理请求
type FaultDirtyDataCleanReqDTO struct {
	// DryRun 为 true 时只统计不删除（预览模式），默认 true，需显式传 false 才真正删除
	DryRun *bool `json:"dryRun,omitempty"`
	// CleanOperation 是否清理操作票表脏数据，默认 true
	CleanOperation *bool `json:"cleanOperation,omitempty"`
	// CleanRedis 是否清理 Redis DB1 脏数据，默认 true
	CleanRedis *bool `json:"cleanRedis,omitempty"`
}

// IsDryRun 是否预览模式（未传时默认 true，避免误删）
func (r *FaultDirtyDataCleanReqDTO) IsDryRun() bool {
	if r == nil || r.DryRun == nil {
		return true
	}
	return *r.DryRun
}

// NeedCleanOperation 是否清理操作票（未传时默认 true）
func (r *FaultDirtyDataCleanReqDTO) NeedCleanOperation() bool {
	if r == nil || r.CleanOperation == nil {
		return true
	}
	return *r.CleanOperation
}

// NeedCleanRedis 是否清理 Redis（未传时默认 true）
func (r *FaultDirtyDataCleanReqDTO) NeedCleanRedis() bool {
	if r == nil || r.CleanRedis == nil {
		return true
	}
	return *r.CleanRedis
}

// FaultDirtyDataCleanRespDTO 脏数据清理结果
type FaultDirtyDataCleanRespDTO struct {
	// DryRun 本次是否为预览模式（true 表示未实际删除）
	DryRun bool `json:"dryRun"`
	// ValidFaultCount 故障记录表中的有效故障数
	ValidFaultCount int `json:"validFaultCount"`

	// OperationDirtyFaultIds 操作票表中不存在于故障记录表的故障ID列表
	OperationDirtyFaultIds []string `json:"operationDirtyFaultIds"`
	// OperationDirtyFaultCount 操作票脏数据涉及的故障数
	OperationDirtyFaultCount int `json:"operationDirtyFaultCount"`
	// OperationDeletedCount 实际删除的操作票行数（预览模式为待删除行数）
	OperationDeletedCount int64 `json:"operationDeletedCount"`

	// RedisScannedKeyCount Redis DB1 扫描到的带故障ID的key总数
	RedisScannedKeyCount int `json:"redisScannedKeyCount"`
	// RedisDirtyKeys 判定为脏数据的 Redis key 列表
	RedisDirtyKeys []string `json:"redisDirtyKeys"`
	// RedisDirtyKeyCount 脏 key 数量
	RedisDirtyKeyCount int `json:"redisDirtyKeyCount"`
	// RedisDeletedCount 实际删除的 key 数量（预览模式为待删除数量）
	RedisDeletedCount int64 `json:"redisDeletedCount"`

	// Warnings 清理过程中的告警信息（如某前缀扫描失败）
	Warnings []string `json:"warnings,omitempty"`
}
