package history_task

import "sync"

// StorageData 存储数据结构
type StorageData struct {
	Mrid        string `json:"mrid"`
	ReportTime  int64  `json:"report_time"` // 最后一次存储时间戳
	StationMrid string `json:"station_mrid"`
}

// StorageDataMap 存储数据分组映射
type StorageDataMap struct {
	YcList      map[string]*StorageData // 遥测列表
	CalcList    map[string]*StorageData // 计算列表
	StaticsList map[string]*StorageData // 统计列表
}

// NewStorageDataMap 创建 StorageDataMap 实例
func NewStorageDataMap() *StorageDataMap {
	return &StorageDataMap{
		YcList:      make(map[string]*StorageData),
		CalcList:    make(map[string]*StorageData),
		StaticsList: make(map[string]*StorageData),
	}
}

// StorageManager 存储管理器
type StorageManager struct {
	mu            sync.RWMutex
	savePeriodMap map[int64]*StorageDataMap // key: 保存周期(分钟), value: 数据分组
}

// NewStorageManager 创建 StorageManager 实例
func NewStorageManager() *StorageManager {
	return &StorageManager{
		savePeriodMap: make(map[int64]*StorageDataMap),
	}
}

// GetSavePeriodMap 获取保存周期映射（读锁保护）
func (m *StorageManager) GetSavePeriodMap() map[int64]*StorageDataMap {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 返回深拷贝避免并发问题
	result := make(map[int64]*StorageDataMap, len(m.savePeriodMap))
	for k, v := range m.savePeriodMap {
		result[k] = v
	}
	return result
}

// ReplaceFrom 原子替换全部存储配置。
func (m *StorageManager) ReplaceFrom(source *StorageManager) {
	if source == nil {
		return
	}

	snapshot := source.GetSavePeriodMap()
	m.mu.Lock()
	m.savePeriodMap = snapshot
	m.mu.Unlock()
}

// Clear 清空所有配置（写锁保护）
func (m *StorageManager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.savePeriodMap = make(map[int64]*StorageDataMap)
}

// Replace atomically swaps all storage configuration with a candidate snapshot.
func (m *StorageManager) Replace(candidate *StorageManager) {
	if candidate == nil {
		return
	}
	candidate.mu.RLock()
	replacement := make(map[int64]*StorageDataMap, len(candidate.savePeriodMap))
	for period, data := range candidate.savePeriodMap {
		replacement[period] = data
	}
	candidate.mu.RUnlock()

	m.mu.Lock()
	m.savePeriodMap = replacement
	m.mu.Unlock()
}
