package datasource

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 季度DB管理器相关错误
var (
	ErrQuarterlyDBManagerNotInitialized = errors.New("季度DB管理器未初始化")
)

// QuarterlyDBManager 按季度分库管理器
// 职责：
// 1. 管理多个季度DB实例（每个季度一个独立DB文件）
// 2. 服务启动时加载过去N年已存在的DB
// 3. 预创建未来N年的DB（确保写入时有DB可用）
// 4. 定时任务自动创建未来DB
// 5. 提供按日期获取DB实例的接口
type QuarterlyDBManager struct {
	// 配置参数
	dbDir                 string        // DB文件存储目录（如 D:/data）
	dbPrefix              string        // DB文件名前缀（如 data_server）
	dbPastYears           int           // 加载过去N年已存在的DB
	dbFutureYears         int           // 预创建未来N年的DB
	maxIdleConns          int           // 每个DB实例的最大空闲连接数
	maxOpenConns          int           // 每个DB实例的最大打开连接数
	maxConnectionLifeTime time.Duration // 连接最大存活时间
	logLevel              int           // GORM日志级别
	autoMigrate           bool          // 自动迁移表结构

	// 运行时状态
	dbMap map[string]*gorm.DB // key: "2026Q1" → value: DB实例
	mu    sync.RWMutex        // 保护 dbMap 的并发访问
}

// NewQuarterlyDBManager 创建季度DB管理器
func NewQuarterlyDBManager(dbDir, dbPrefix string, dbPastYears, dbFutureYears int, maxIdleConns, maxOpenConns int, maxConnectionLifeTime time.Duration, logLevel int, autoMigrate bool) *QuarterlyDBManager {
	if dbPastYears <= 0 {
		dbPastYears = 1
	}
	if dbFutureYears <= 0 {
		dbFutureYears = 1
	}
	if maxIdleConns <= 0 {
		maxIdleConns = 2
	}
	if maxOpenConns <= 0 {
		maxOpenConns = 5
	}
	if maxConnectionLifeTime <= 0 {
		maxConnectionLifeTime = 30 * time.Minute
	}
	if logLevel <= 0 {
		logLevel = 2 // error级别
	}

	return &QuarterlyDBManager{
		dbDir:                 dbDir,
		dbPrefix:              dbPrefix,
		dbPastYears:           dbPastYears,
		dbFutureYears:         dbFutureYears,
		maxIdleConns:          maxIdleConns,
		maxOpenConns:          maxOpenConns,
		maxConnectionLifeTime: maxConnectionLifeTime,
		logLevel:              logLevel,
		autoMigrate:           autoMigrate,
		dbMap:                 make(map[string]*gorm.DB),
	}
}

// Init 初始化：加载已有DB + 预创建未来DB
func (m *QuarterlyDBManager) Init() error {
	// 1. 确保目录存在
	if err := os.MkdirAll(m.dbDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 2. 加载已存在的DB（过去1年）
	if err := m.loadExistingDBs(); err != nil {
		log.Warnf("加载已有DB失败: %v", err)
	}

	// 3. 预创建未来DB（未来1年）
	if err := m.preCreateFutureDBs(); err != nil {
		log.Errorf("预创建未来DB失败: %v", err) // 改为 Error 级别
	}

	log.Infof("季度DB管理器初始化完成，已加载 %d 个DB实例", len(m.dbMap))
	return nil
}

// loadExistingDBs 加载过去N年已存在的DB文件（只加载，不创建）
func (m *QuarterlyDBManager) loadExistingDBs() error {
	// 扫描目录中的所有 .db 文件
	pattern := fmt.Sprintf("%s/%s*.db", m.dbDir, m.dbPrefix)
	files, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("扫描DB文件失败: %v", err)
	}

	// 解析文件名，提取年份和季度
	re := regexp.MustCompile(fmt.Sprintf(`%s(\d{4})Q([1-4])\.db$`, m.dbPrefix))

	// 计算时间范围（过去N年 ~ 未来N年）
	now := time.Now()
	currentYear := now.Year()
	startYear := currentYear - m.dbPastYears
	endYear := currentYear + m.dbFutureYears // ✅ 使用配置控制加载上限

	loadedCount := 0
	for _, file := range files {
		filename := filepath.Base(file)
		matches := re.FindStringSubmatch(filename)
		if len(matches) != 3 {
			continue
		}

		var year, quarter int
		fmt.Sscanf(matches[1], "%d", &year)
		fmt.Sscanf(matches[2], "%d", &quarter)

		// ✅ 只加载配置范围内的DB（过去N年 ~ 未来N年）
		if year < startYear || year > endYear {
			log.Debugf("跳过DB: %s (不在 %d~%d 范围内)", filename, startYear, endYear)
			continue
		}

		key := fmt.Sprintf("%dQ%d", year, quarter)

		// 打开并加载DB
		db, err := m.openDBFile(file)
		if err != nil {
			log.Errorf("加载DB文件失败 %s: %v", file, err)
			continue
		}

		m.mu.Lock()
		m.dbMap[key] = db
		m.mu.Unlock()

		loadedCount++
		log.Debugf("加载已有DB: %s", key)
	}

	log.Infof("加载过去%d年已有DB完成，共加载 %d 个", m.dbPastYears, loadedCount)
	return nil
}

// preCreateFutureDBs 预创建未来N年的DB文件
func (m *QuarterlyDBManager) preCreateFutureDBs() error {
	now := time.Now()
	currentYear := now.Year()
	currentQuarter := (now.Month()-1)/3 + 1

	log.Infof("开始预创建未来DB: 当前时间=%d年%d季度, 未来年数=%d",
		currentYear, currentQuarter, m.dbFutureYears)

	createdCount := 0

	// 从当前季度开始，创建当前年+未来N年的所有季度
	// 例如：dbFutureYears=1，当前是2026年Q3，则创建 2026Q3~Q4 + 2027Q1~Q4
	for yearOffset := 0; yearOffset <= m.dbFutureYears; yearOffset++ {
		year := currentYear + yearOffset
		for quarter := 1; quarter <= 4; quarter++ {
			// 如果是当前年，从当前季度开始
			if yearOffset == 0 {
				currentQuarter := (now.Month()-1)/3 + 1
				if quarter < int(currentQuarter) {
					continue
				}
			}

			key := fmt.Sprintf("%dQ%d", year, quarter)

			// 检查是否已存在
			m.mu.RLock()
			_, exists := m.dbMap[key]
			m.mu.RUnlock()

			if exists {
				continue
			}

			// 创建DB文件
			dbPath := m.getDBFilePath(year, quarter)
			db, err := m.openDBFile(dbPath)
			if err != nil {
				return fmt.Errorf("创建DB文件失败 %s: %v", dbPath, err)
			}

			m.mu.Lock()
			m.dbMap[key] = db
			m.mu.Unlock()

			createdCount++
			log.Infof("✓ 预创建DB: %s, 文件路径=%s", key, dbPath)
		}
	}

	log.Infof("预创建未来DB完成，共创建 %d 个", createdCount)
	return nil
}

// GetDB 根据年份和季度获取DB实例（如果不存在则自动创建）
func (m *QuarterlyDBManager) GetDB(year, quarter int) (*gorm.DB, error) {
	key := fmt.Sprintf("%dQ%d", year, quarter)

	// 先尝试获取
	m.mu.RLock()
	db, exists := m.dbMap[key]
	m.mu.RUnlock()

	if exists {
		return db, nil
	}

	// 不存在则创建
	m.mu.Lock()
	defer m.mu.Unlock()

	// 双重检查
	if db, exists = m.dbMap[key]; exists {
		return db, nil
	}

	// 创建DB文件
	dbPath := m.getDBFilePath(year, quarter)
	db, err := m.openDBFile(dbPath)
	if err != nil {
		return nil, fmt.Errorf("创建DB文件失败 %s: %v", dbPath, err)
	}

	m.dbMap[key] = db
	log.Infof("动态创建DB: %s", key)

	return db, nil
}

// GetDBByDate 根据日期获取DB实例
func (m *QuarterlyDBManager) GetDBByDate(date time.Time) (*gorm.DB, error) {
	year, quarter := getYearQuarter(date)
	return m.GetDB(year, quarter)
}

// GetDBByKey 根据key获取DB实例（如 "2026Q1"）
func (m *QuarterlyDBManager) GetDBByKey(key string) (*gorm.DB, error) {
	m.mu.RLock()
	db, exists := m.dbMap[key]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("DB实例不存在: %s", key)
	}

	return db, nil
}

// GetQuartersInRange 获取时间范围内的所有季度
func (m *QuarterlyDBManager) GetQuartersInRange(startTime, endTime time.Time) []string {
	startYear, startQuarter := getYearQuarter(startTime)
	endYear, endQuarter := getYearQuarter(endTime)

	var quarters []string

	for year := startYear; year <= endYear; year++ {
		qStart := 1
		qEnd := 4

		if year == startYear {
			qStart = startQuarter
		}
		if year == endYear {
			qEnd = endQuarter
		}

		for q := qStart; q <= qEnd; q++ {
			key := fmt.Sprintf("%dQ%d", year, q)
			quarters = append(quarters, key)
		}
	}

	return quarters
}

// GetAllDBs 获取所有DB实例（按key排序）
func (m *QuarterlyDBManager) GetAllDBs() map[string]*gorm.DB {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*gorm.DB, len(m.dbMap))
	for k, v := range m.dbMap {
		result[k] = v
	}

	return result
}

// StartAutoCreateCron 启动定时任务：每天凌晨2点预创建未来DB
func (m *QuarterlyDBManager) StartAutoCreateCron() {
	go func() {
		for {
			// 计算到明天凌晨2点的时间
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
			if now.After(next) {
				next = next.Add(24 * time.Hour)
			}

			duration := next.Sub(now)
			log.Infof("下次预创建DB任务时间: %s", next.Format("2006-01-02 15:04:05"))

			// 等待到凌晨2点
			time.Sleep(duration)

			// 执行预创建
			log.Info("开始执行定时预创建DB任务")
			if err := m.preCreateFutureDBs(); err != nil {
				log.Errorf("定时预创建DB失败: %v", err)
			} else {
				log.Info("定时预创建DB完成")
			}
		}
	}()
}

// CloseAll 关闭所有DB实例
func (m *QuarterlyDBManager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for key, db := range m.dbMap {
		sqlDB, err := db.DB()
		if err != nil {
			log.Errorf("获取DB连接失败 %s: %v", key, err)
			lastErr = err
			continue
		}

		if err := sqlDB.Close(); err != nil {
			log.Errorf("关闭DB失败 %s: %v", key, err)
			lastErr = err
		} else {
			log.Debugf("关闭DB: %s", key)
		}

		delete(m.dbMap, key)
	}

	log.Infof("已关闭所有DB实例，共 %d 个", len(m.dbMap))
	return lastErr
}

// openDBFile 打开或创建DB文件
func (m *QuarterlyDBManager) openDBFile(dbPath string) (*gorm.DB, error) {
	// 打开SQLite数据库
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		SkipDefaultTransaction: true,                        // 跳过默认事务，提升性能
		Logger:                 gormloggerx.New(m.logLevel), // 配置GORM日志级别
	})
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %v", err)
	}

	// 配置PRAGMA
	result1 := db.Exec("PRAGMA journal_mode=WAL;")
	log.Infof("【季度DB PRAGMA】journal_mode=%v, error=%v", result1.RowsAffected, result1.Error)

	result2 := db.Exec("PRAGMA busy_timeout=5000;")
	log.Infof("【季度DB PRAGMA】busy_timeout=%v, error=%v", result2.RowsAffected, result2.Error)

	result3 := db.Exec("PRAGMA journal_size_limit=67108864;")
	log.Infof("【季度DB PRAGMA】journal_size_limit=%v, error=%v", result3.RowsAffected, result3.Error)

	result4 := db.Exec("PRAGMA wal_autocheckpoint=1000;")
	log.Infof("【季度DB PRAGMA】wal_autocheckpoint=%v, error=%v", result4.RowsAffected, result4.Error)

	// ✅ 立即执行一次checkpoint，收缩WAL文件
	result5 := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	log.Infof("【季度DB PRAGMA】wal_checkpoint(TRUNCATE)=%v, error=%v", result5.RowsAffected, result5.Error)

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层连接失败: %v", err)
	}

	sqlDB.SetMaxIdleConns(m.maxIdleConns)
	sqlDB.SetMaxOpenConns(m.maxOpenConns)
	sqlDB.SetConnMaxLifetime(m.maxConnectionLifeTime)

	// 自动迁移表结构（根据配置）
	log.Infof("【季度DB】openDBFile: dbPath=%s, autoMigrate=%v", dbPath, m.autoMigrate)
	if m.autoMigrate {
		log.Infof("【季度DB】执行 AutoMigrate: %s", dbPath)
		if err := db.AutoMigrate(&TRecord{}); err != nil {
			return nil, fmt.Errorf("自动迁移表结构失败: %v", err)
		}
	} else {
		log.Infof("【季度DB】跳过 AutoMigrate: %s", dbPath)
	}

	return db, nil
}

// getDBFilePath 获取DB文件路径
func (m *QuarterlyDBManager) getDBFilePath(year, quarter int) string {
	return fmt.Sprintf("%s/%s%dQ%d.db", m.dbDir, m.dbPrefix, year, quarter)
}

// getYearQuarter 根据日期计算年份和季度
func getYearQuarter(date time.Time) (int, int) {
	year := date.Year()
	month := int(date.Month())
	quarter := (month-1)/3 + 1
	return year, quarter
}

// TRecord 历史数据表模型（与季度DB中的表结构一致）
type TRecord struct {
	RecordID   int64    `gorm:"column:record_id;not null;comment:记录ID" json:"recordId" valid:"recordId"`
	No         string   `gorm:"column:NO;primaryKey;not null;comment:测点MRID" json:"no" valid:"no"`
	Station    string   `gorm:"column:station;comment:厂站MRID" json:"station" valid:"station"`
	Prop       string   `gorm:"column:prop;comment:属性类型" json:"prop" valid:"prop"`
	Value      *float64 `gorm:"column:VALUE;comment:测点值" json:"value" valid:"value"`
	ReportTime int64    `gorm:"column:report_time;primaryKey;not null;comment:上报时间" json:"reportTime" valid:"reportTime"`
}

// TableName 表名
func (TRecord) TableName() string {
	return "record"
}

// ListAllKeys 获取所有DB的key列表（按时间排序）
func (m *QuarterlyDBManager) ListAllKeys() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	keys := make([]string, 0, len(m.dbMap))
	for k := range m.dbMap {
		keys = append(keys, k)
	}

	// 按时间排序
	sort.Strings(keys)

	return keys
}

// GetDBCount 获取当前管理的DB数量
func (m *QuarterlyDBManager) GetDBCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.dbMap)
}

// PreCreateFutureDBs 公开方法：预创建未来N年的DB文件（供定时任务调用）
func (m *QuarterlyDBManager) PreCreateFutureDBs() error {
	return m.preCreateFutureDBs()
}

// ================= 全局单例访问 =================

var (
	globalQuarterlyDBManager *QuarterlyDBManager
	globalQuarterlyDBOnce    sync.Once
)

// GetQuarterlyDBManager 获取全局季度DB管理器单例
// 其他地方通过这个获取季度DB对象
func GetQuarterlyDBManager() *QuarterlyDBManager {
	return globalQuarterlyDBManager
}

// SetQuarterlyDBManager 设置全局季度DB管理器（由 StorageTask 初始化时调用）
func SetQuarterlyDBManager(manager *QuarterlyDBManager) {
	globalQuarterlyDBOnce.Do(func() {
		globalQuarterlyDBManager = manager
	})
}
