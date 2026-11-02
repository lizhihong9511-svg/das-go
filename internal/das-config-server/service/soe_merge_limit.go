package service

// SOE（Sequence Of Events，事件顺序记录）三源归并的每源数据量上限。
//
// 为什么需要上限？
//
//	queryUnifiedHistory 要把"告警 / 操作 / 故障"三源聚合成单一时间序列后，
//	才能在内存里做全局排序 + 真实分页。当过滤条件为空（例如只传 subregion、
//	不传时间范围）时，单源可能返回几十万行，全量装进内存会打爆 das-config-server。
//
// 因此每一源都硬性截断到 MaxPerSource 条；total 也会随之偏小，
// 所以命中截断时必须打 warn 日志，便于线上发现"数据被截断"。
//
// 与 Java 版 UNIFIED_HISTORY_MAX_PER_SOURCE 语义保持 1:1 对齐。
const (
	// SOEMergeLimitAlarm 告警源单次预取上限（t_history_alarm）
	SOEMergeLimitAlarm = 10000

	// SOEMergeLimitOperate 操作源单次预取上限（t_history_operate）
	SOEMergeLimitOperate = 10000

	// SOEMergeLimitFault 故障源循环翻页累计上限（t_fault_recovery_record）
	SOEMergeLimitFault = 10000
)

// faultLoopPageSize 故障源单页拉取条数（HTTP 物理分页的 pageSize）。
//
// 取 1000 与 Java 版一致：既能压住单次响应体大小，又能减少往返次数。
const faultLoopPageSize = 10000
