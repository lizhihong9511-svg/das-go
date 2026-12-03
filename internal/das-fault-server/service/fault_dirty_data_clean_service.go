package service

/**
 * @author wangshuo1
 * @desc 故障脏数据清理服务：以 t_fault_recovery_record 为基准，
 *       清理 t_operation 中无对应故障记录的操作票，以及 Redis DB1 中带故障ID后缀的残留key。
 * @version 1.0
 */

import (
	"context"
	"strings"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// FaultDirtyDataCleanService 故障脏数据清理服务
type FaultDirtyDataCleanService interface {
	// Clean 清理脏数据（操作票 + Redis DB1），默认预览模式
	Clean(ctx context.Context, req *api.FaultDirtyDataCleanReqDTO) (*api.FaultDirtyDataCleanRespDTO, error)
}

type faultDirtyDataCleanService struct {
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository
	operationRepo           store.OperationRepository
	redisClientDB1          *redis.Client
}

// newFaultDirtyDataCleanService 创建脏数据清理服务
func newFaultDirtyDataCleanService(
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
) (*faultDirtyDataCleanService, error) {
	redisClientDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "初始化Redis DB1失败: %v", err)
	}
	return &faultDirtyDataCleanService{
		faultRecoveryRecordRepo: faultRecoveryRecordRepo,
		operationRepo:           operationRepo,
		redisClientDB1:          redisClientDB1,
	}, nil
}

// faultIdKeyPrefixes 需要清理的 Redis DB1 key 前缀白名单（均以冒号结尾，后接完整 faultId）。
// 只清理明确以 faultId 为后缀的业务key，避免误删设备维度key（如 iot:device:active:、t_fa_yx_data:）。
var faultIdKeyPrefixes = []string{
	constant.FA_RECORD,                     // t_fa_recd:
	constant.FA_AREA_AREAINFO,              // t_fa_Area_AreaInfo:
	constant.FA_CONTROL_FAILDEV,            // t_fa_control_faildev:
	constant.FA_CONTROL_FAILSUDEV,          // t_fa_control_failsudev:
	constant.FA_EXECUTE_TYPE,               // t_fa_execute_type:
	constant.FA_KEEP_BEFORE,                // t_fa_keep_before:
	constant.FA_DEV_ALLSWITCHDTO,           // t_fa_dev_allSwitchDTO:
	constant.FA_DEV_PARENTMAP,              // t_fa_dev_parentMap:
	constant.FA_DEV_NODES,                  // t_fa_dev_nodes:
	constant.FA_JUDGE_SIGNAL,               // t_fa_judge:
	constant.FA_Isolation_LoadShiftINFO,    // t_fa_Isolation_LoadShiftInfo:
	FA_Isolation_LoadShiftINFO_NOW,         // t_fa_Isolation_LoadShiftInfo_Now:
	constant.FA_AREA_ALLLSONLINE + ":",     // t_fa_area_alllsonline:（constant中无尾冒号，此处补齐）
	constant.FA_PRO_OCCURE + ":",           // FA_PRO_OCCURE:
	constant.FA_PRO_JUDGE + ":",            // FA_PRO_JUDGE:
	constant.FA_PRO_INSULATE + ":",         // FA_PRO_INSULATE:
	constant.FA_PRO_UPRECOVER + ":",        // FA_PRO_UPRECOVER:
	constant.FA_PRO_DORECOVER + ":",        // FA_PRO_DORECOVER:
	constant.FA_PRO_ZIYU + ":",             // FA_PRO_ZIYU:
	constant.FA_LOAD_TRANSFER_SCHEME + ":", // FA_LOAD_TRANSFER_SCHEME:
}

// Clean 清理脏数据。
// 安全约束：
//  1. 故障记录表为空时直接报错返回，避免基准集合异常导致全量误删；
//  2. 默认预览模式（dryRun），需显式传 dryRun=false 才真正删除；
//  3. Redis 仅清理白名单前缀，且 key 去掉前缀后必须是一个完整 faultId（含"时间戳:设备ID"两段）。
func (s *faultDirtyDataCleanService) Clean(ctx context.Context, req *api.FaultDirtyDataCleanReqDTO) (*api.FaultDirtyDataCleanRespDTO, error) {
	// 1. 取故障记录表全部有效 faultId 作为基准
	validIds, err := s.faultRecoveryRecordRepo.ListAllFaultIds(ctx)
	if err != nil {
		log.Error("脏数据清理：查询故障记录表失败", zap.Error(err))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障记录表失败: %v", err)
	}
	validSet := make(map[string]struct{}, len(validIds))
	for _, id := range validIds {
		if id != "" {
			validSet[id] = struct{}{}
		}
	}
	// 基准集合为空时拒绝清理，防止把全部数据判为脏数据
	if len(validSet) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "故障记录表为空，为避免误删已终止清理")
	}

	dryRun := req.IsDryRun()
	resp := &api.FaultDirtyDataCleanRespDTO{
		DryRun:                 dryRun,
		ValidFaultCount:        len(validSet),
		OperationDirtyFaultIds: make([]string, 0),
		RedisDirtyKeys:         make([]string, 0),
		Warnings:               make([]string, 0),
	}
	log.Infof("脏数据清理开始，dryRun=%v，有效故障数=%d", dryRun, len(validSet))

	// 2. 清理操作票表脏数据
	if req.NeedCleanOperation() {
		if err := s.cleanOperations(ctx, validSet, dryRun, resp); err != nil {
			return nil, err
		}
	}

	// 3. 清理 Redis DB1 脏数据
	if req.NeedCleanRedis() {
		s.cleanRedisKeys(ctx, validSet, dryRun, resp)
	}

	log.Infof("脏数据清理完成，dryRun=%v，操作票脏故障数=%d/删除%d行，Redis脏key数=%d/删除%d个",
		dryRun, resp.OperationDirtyFaultCount, resp.OperationDeletedCount,
		resp.RedisDirtyKeyCount, resp.RedisDeletedCount)
	return resp, nil
}

// cleanOperations 清理 t_operation 中 fault_id 不在故障记录表的操作票
func (s *faultDirtyDataCleanService) cleanOperations(ctx context.Context, validSet map[string]struct{},
	dryRun bool, resp *api.FaultDirtyDataCleanRespDTO) error {

	opFaultIds, err := s.operationRepo.ListDistinctFaultIds(ctx)
	if err != nil {
		log.Error("脏数据清理：查询操作票故障ID失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "查询操作票故障ID失败: %v", err)
	}

	dirtyIds := make([]string, 0)
	for _, id := range opFaultIds {
		// 空 fault_id 视为脏数据一并清理
		if id == "" {
			dirtyIds = append(dirtyIds, id)
			continue
		}
		if _, ok := validSet[id]; !ok {
			dirtyIds = append(dirtyIds, id)
		}
	}
	resp.OperationDirtyFaultIds = dirtyIds
	resp.OperationDirtyFaultCount = len(dirtyIds)

	if len(dirtyIds) == 0 {
		log.Info("脏数据清理：操作票表无脏数据")
		return nil
	}

	if dryRun {
		// 预览模式统计待删除行数，不执行删除
		ops, cntErr := s.countOperationsByFaultIds(ctx, dirtyIds)
		if cntErr != nil {
			resp.Warnings = append(resp.Warnings, "统计待删除操作票行数失败: "+cntErr.Error())
		} else {
			resp.OperationDeletedCount = ops
		}
		log.Infof("脏数据清理[预览]：操作票待清理故障数=%d，待删除行数=%d", len(dirtyIds), resp.OperationDeletedCount)
		return nil
	}

	deleted, err := s.operationRepo.DeleteByFaultIds(ctx, dirtyIds)
	if err != nil {
		log.Error("脏数据清理：删除操作票失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "删除脏操作票失败: %v", err)
	}
	resp.OperationDeletedCount = deleted
	log.Infof("脏数据清理：已删除操作票%d行，涉及故障数=%d", deleted, len(dirtyIds))
	return nil
}

// countOperationsByFaultIds 统计指定故障ID下的操作票行数（预览用，逐个查询避免构造额外仓储方法）
func (s *faultDirtyDataCleanService) countOperationsByFaultIds(ctx context.Context, faultIds []string) (int64, error) {
	var total int64
	for _, id := range faultIds {
		list, err := s.operationRepo.GetOperationListByFaultId(ctx, id)
		if err != nil {
			return total, err
		}
		total += int64(len(list))
	}
	return total, nil
}

// cleanRedisKeys 清理 Redis DB1 中后缀 faultId 已不存在于故障记录表的key。
// 单个前缀扫描/删除失败只记告警，不中断其余前缀清理。
func (s *faultDirtyDataCleanService) cleanRedisKeys(ctx context.Context, validSet map[string]struct{},
	dryRun bool, resp *api.FaultDirtyDataCleanRespDTO) {

	if s.redisClientDB1 == nil {
		resp.Warnings = append(resp.Warnings, "Redis DB1 客户端未初始化，跳过Redis清理")
		return
	}

	dirtyKeys := make([]string, 0)
	for _, prefix := range faultIdKeyPrefixes {
		keys, err := scanKeysWithPrefix(ctx, s.redisClientDB1, prefix)
		if err != nil {
			log.Warnf("脏数据清理：扫描Redis前缀失败, prefix=%s, err=%v", prefix, err)
			resp.Warnings = append(resp.Warnings, "扫描前缀失败 "+prefix+": "+err.Error())
			continue
		}
		for _, key := range keys {
			faultId, ok := extractFaultIdFromKey(key, prefix)
			if !ok {
				// 不是 faultId 形态的key（如列表key、设备维度key），跳过不动
				continue
			}
			resp.RedisScannedKeyCount++
			if _, valid := validSet[faultId]; !valid {
				dirtyKeys = append(dirtyKeys, key)
			}
		}
	}

	// 引用清理：转供方案主 key（FA_LOAD_TRANSFER_SCHEME:{faultId}，Set 类型）的成员是明细 key
	// （FA_LOAD_TRANSFER_SCHEME:{uuid}，uuid 形态非 faultId，形态校验会跳过），主 key 判脏时一并删除
	dirtyKeys = s.appendLoadTransferSchemeRefs(ctx, dirtyKeys, resp)

	resp.RedisDirtyKeys = dirtyKeys
	resp.RedisDirtyKeyCount = len(dirtyKeys)
	if len(dirtyKeys) == 0 {
		log.Info("脏数据清理：Redis DB1 无脏数据")
		return
	}

	if dryRun {
		resp.RedisDeletedCount = int64(len(dirtyKeys))
		log.Infof("脏数据清理[预览]：Redis待删除key数=%d", len(dirtyKeys))
		return
	}

	// 分批删除，避免单次命令参数过多
	const batchSize = 500
	var deleted int64
	for start := 0; start < len(dirtyKeys); start += batchSize {
		end := start + batchSize
		if end > len(dirtyKeys) {
			end = len(dirtyKeys)
		}
		n, err := s.redisClientDB1.Del(ctx, dirtyKeys[start:end]...).Result()
		if err != nil {
			log.Warnf("脏数据清理：删除Redis key失败, err=%v", err)
			resp.Warnings = append(resp.Warnings, "删除Redis key失败: "+err.Error())
			continue
		}
		deleted += n
	}
	resp.RedisDeletedCount = deleted
	log.Infof("脏数据清理：已删除Redis key %d个", deleted)
}

// appendLoadTransferSchemeRefs 引用清理：转供方案主 key（FA_LOAD_TRANSFER_SCHEME:{faultId}）
// 是 Set（成员为明细 key 名，形如 FA_LOAD_TRANSFER_SCHEME:<uuid>）。明细 key 自身因 uuid 形态
// 无法通过 faultId 形态校验，主流程扫描会跳过，主 key 被删除后将残留为孤儿。
// 此处在主 key 判脏时 SMembers 读取其成员（与业务侧删除逻辑 fault_process_record_service 一致），
// 将成员指向的明细 key 一并加入待删列表（去重），避免孤儿累积。
// 仅对 FA_LOAD_TRANSFER_SCHEME: 前缀的脏 key 处理；成员非该前缀形态则不动。
func (s *faultDirtyDataCleanService) appendLoadTransferSchemeRefs(
	ctx context.Context, dirtyKeys []string, resp *api.FaultDirtyDataCleanRespDTO) []string {

	const schemePrefix = constant.FA_LOAD_TRANSFER_SCHEME + ":"

	seen := make(map[string]struct{}, len(dirtyKeys))
	for _, k := range dirtyKeys {
		seen[k] = struct{}{}
	}

	refCount := 0
	for _, key := range dirtyKeys {
		if !strings.HasPrefix(key, schemePrefix) {
			continue
		}
		// 主 key 是 Set，用 SMembers 取明细 key 名；类型不符（如 string）记告警跳过
		members, err := s.redisClientDB1.SMembers(ctx, key).Result()
		if err != nil {
			log.Warnf("脏数据清理：读取转供方案key集合失败, key=%s, err=%v", key, err)
			resp.Warnings = append(resp.Warnings, "读取方案集合失败 "+key+": "+err.Error())
			continue
		}
		for _, member := range members {
			// 成员必须形如 FA_LOAD_TRANSFER_SCHEME:<非空后缀> 才视为明细 key 名
			if !strings.HasPrefix(member, schemePrefix) || len(member) <= len(schemePrefix) {
				continue
			}
			if _, ok := seen[member]; ok {
				continue
			}
			seen[member] = struct{}{}
			dirtyKeys = append(dirtyKeys, member)
			refCount++
		}
	}
	if refCount > 0 {
		log.Infof("脏数据清理：转供方案引用清理，新增明细key %d个", refCount)
	}
	return dirtyKeys
}

// extractFaultIdFromKey 从 key 中截取 faultId。
// faultId 形如 "20261113110631:PD_30500000_6116736"，自身含一个冒号，
// 因此不能按冒号切分取末段，必须去掉已知前缀后取剩余整串，并校验其为"时间戳:设备ID"两段形态。
func extractFaultIdFromKey(key, prefix string) (string, bool) {
	if !strings.HasPrefix(key, prefix) {
		return "", false
	}
	suffix := strings.TrimPrefix(key, prefix)
	if suffix == "" {
		return "", false
	}
	parts := strings.Split(suffix, ":")
	// faultId 恰好两段：时间戳 + 设备ID；多段说明是其它结构（如 t_fa_yx_data:设备:信号），跳过
	if len(parts) != 2 {
		return "", false
	}
	if parts[0] == "" || parts[1] == "" {
		return "", false
	}
	// 时间戳段应为纯数字，进一步排除非 faultId 形态的key
	if !isAllDigits(parts[0]) {
		return "", false
	}
	return suffix, true
}

// isAllDigits 判断字符串是否全为数字
func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}
