package service

// SOE（Sequence Of Events，事件顺序记录）三源归并的每源数据量**安全上限**。
//
// 注意：这是天花板，不是每次请求的固定成本。unifiedHistoryService 会按
// need = pageIndex*pageSize 计算"翻到当前页所需的最小候选条数"，再与这里的
// 上限取 min 作为实际预取量（见 unified_history_service.go）。
//
// 为什么必须保留上限？
//
//	三源要在内存里做全局排序 + 真实分页，若某源命中几十万行，全量装进内存会
//	打爆 das-config-server；因此单源拉取量硬性截断到上限。命中截断时打 warn，
//	便于线上发现"深翻页导致结果集不完整"。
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

// faultPageSize 故障源单页拉取条数（HTTP 物理分页的 pageSize）。
//
// 取 1000 与 Java 版一致：既能压住单次响应体大小（1w 行的 JSON 序列化/反序列化
// 本身就是主要耗时），又能减少往返次数。实际请求时还会与"剩余额度"取较小值，
// 不会出现"为取 10 条要求对方返回 1000 条"。
const faultPageSize = 1000
