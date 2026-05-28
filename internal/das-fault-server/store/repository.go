package store

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
)

//定义Repository 接口, OperationRepository 等接口，规定表操作的方法

// OperationRepository  操作票表
type OperationRepository interface {

	// GetOperationListByFaultId 根据故障ID查询操作票列表
	GetOperationListByFaultId(ctx context.Context, faultId string) ([]*api.Operation, error)
	UpdateBlockSchemeSelected(ctx context.Context, operations []*api.Operation) error
}

type FaultRecoveryRecordRepository interface {

	// GetFaultRecoveryRecordByFaultId 根据故障ID查询故障自愈记录列表
	GetFaultRecoveryRecordByFaultId(ctx context.Context, faultId string) (*api.FaultRecoveryRecord, error)
}

type FaultSimulationRecordRepository interface {
	ListByGraphId(ctx context.Context, graphId string) ([]*api.FaultSimulationRecord, error)
	SaveBatch(ctx context.Context, records []*api.FaultSimulationRecord) error
}
