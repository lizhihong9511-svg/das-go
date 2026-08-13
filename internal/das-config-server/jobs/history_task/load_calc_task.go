package history_task

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_record"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/bwmarrin/snowflake"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
)

// LoadCalcTask 负荷计算定时任务（台区/微网）
type LoadCalcTask struct {
	redisClient   *redis.Client
	cronScheduler *cron.Cron
	equipmentRepo store.EquipmentRepository
	snowflakeNode *snowflake.Node
	historyStore  *StorageTask
	stopped       bool
	config        *LoadCalcTaskConfig
}

// LoadCalcAreaConfig 区域配置（台区/微网）
type LoadCalcAreaConfig struct {
	Prop      string // prop属性值：100表示台区，101表示微网
	AreaType  string // 区域类型：RADIO_AREA(台区) 或 POWER_AREA(微网)
	AreaField string // 数据库字段名：radio_area_mrid 或 power_area_mrid
}

// 预定义的区域配置
var (
	// RadioAreaConfig 台区配置
	RadioAreaConfig = LoadCalcAreaConfig{
		Prop:      "100",
		AreaType:  "RADIO_AREA",
		AreaField: "radio_area_mrid",
	}
	// PowerAreaConfig 微网配置
	PowerAreaConfig = LoadCalcAreaConfig{
		Prop:      "101",
		AreaType:  "POWER_AREA",
		AreaField: "power_area_mrid",
	}
	// AllAreaConfigs 所有区域配置（台区和微网共用）
	AllAreaConfigs = []LoadCalcAreaConfig{
		RadioAreaConfig,
		PowerAreaConfig,
	}
)

// LoadCalcRedisName 基础配置常量
const (
	LoadCalcRedisName = "DB0" // 使用的Redis实例
)

// LoadCalcTaskConfig 负荷计算任务配置（台区微网共用）
type LoadCalcTaskConfig struct {
	Enabled  bool   // 是否启用
	CronExpr string // cron表达式
}

// DefaultLoadCalcTaskConfig 返回默认配置
func DefaultLoadCalcTaskConfig() *LoadCalcTaskConfig {
	return &LoadCalcTaskConfig{
		Enabled:  true,
		CronExpr: "0 */15 * * * ?", // 每15分钟执行
	}
}

// NewLoadCalcTask 创建负荷计算任务
func NewLoadCalcTask(redisClient *redis.Client, config *LoadCalcTaskConfig, historyStore *StorageTask) *LoadCalcTask {
	if config == nil {
		config = DefaultLoadCalcTaskConfig()
	}

	node, err := snowflake.NewNode(1)
	if err != nil {
		log.Errorf("初始化雪花算法失败: %v", err)
		return nil
	}

	// 初始化设备Repository
	var equipmentRepo store.EquipmentRepository
	if factory, err := database.GetRDSFactory(); err == nil {
		equipmentRepo = factory.EquipmentRepository()
	} else {
		log.Errorf("初始化设备Repository失败: %v", err)
	}

	task := &LoadCalcTask{
		redisClient:   redisClient,
		equipmentRepo: equipmentRepo,
		snowflakeNode: node,
		historyStore:  historyStore,
		config:        config,
		cronScheduler: cron.New(
			cron.WithSeconds(),
			cron.WithChain(
				cron.SkipIfStillRunning(cron.DefaultLogger),
			),
		),
	}

	return task
}

// Start 启动定时任务
func (t *LoadCalcTask) Start(ctx context.Context) error {
	if !t.config.Enabled {
		log.Info("负荷计算定时任务已禁用")
		return nil
	}

	if t.equipmentRepo == nil {
		return fmt.Errorf("设备Repository未初始化")
	}

	cronExpr := t.config.CronExpr
	if cronExpr == "" {
		cronExpr = "0 */15 * * * ?"
	}

	_, err := t.cronScheduler.AddFunc(cronExpr, func() {
		t.executeLoadCalcTask(ctx)
	})

	if err != nil {
		return fmt.Errorf("添加负荷计算定时任务失败: %v", err)
	}

	t.cronScheduler.Start()
	log.Infof("负荷计算定时任务已启动, cron=%s (台区+微网共用)", cronExpr)

	return nil
}

// Stop 停止定时任务
func (t *LoadCalcTask) Stop() {
	if t.stopped {
		return
	}
	t.stopped = true

	ctx := t.cronScheduler.Stop()
	<-ctx.Done()
	log.Info("负荷计算定时任务已停止")
}

// executeLoadCalcTask 执行负荷计算任务（同时处理台区和微网）
func (t *LoadCalcTask) executeLoadCalcTask(ctx context.Context) {
	log.Info("[负荷计算] 任务开始执行(台区+微网)...")
	startTime := time.Now()

	totalRadioAreas := 0
	totalPowerAreas := 0
	recordList := make([]t_record.TRecord, 0)

	// 遍历所有区域配置（台区和微网）
	for _, areaConfig := range AllAreaConfigs {
		log.Infof("[负荷计算-%s] 开始处理...", areaConfig.AreaType)

		// 1. 查询该类型的设备
		equipmentList, err := t.getEquipmentListByArea(ctx, areaConfig)
		if err != nil {
			log.Errorf("[负荷计算-%s] 查询设备列表失败: %v", areaConfig.AreaType, err)
			continue
		}

		if len(equipmentList) == 0 {
			log.Infof("[负荷计算-%s] 未查询到设备数据", areaConfig.AreaType)
			continue
		}

		log.Infof("[负荷计算-%s] 查询到 %d 个设备", areaConfig.AreaType, len(equipmentList))

		// 2. 按区域分组
		areaEquipmentMap := t.groupEquipmentByArea(equipmentList, areaConfig)
		log.Infof("[负荷计算-%s] 共 %d 个%s", areaConfig.AreaType, len(areaEquipmentMap))

		if areaConfig.AreaType == RadioAreaConfig.AreaType {
			totalRadioAreas = len(areaEquipmentMap)
		} else {
			totalPowerAreas = len(areaEquipmentMap)
		}

		// 3. 计算每个区域的负荷
		timeStamp := time.Now().UnixMilli()
		for areaId, areaEquipments := range areaEquipmentMap {
			record, err := t.calcAreaLoad(ctx, areaId, areaEquipments, timeStamp, areaConfig)
			if err != nil {
				log.Errorf("[负荷计算-%s] 计算区域[%s]负荷失败: %v", areaConfig.AreaType, areaId, err)
				continue
			}

			if record != nil {
				recordList = append(recordList, *record)
			}
		}
	}

	if len(recordList) == 0 {
		log.Info("[负荷计算] 无有效负荷数据，跳过入库")
		return
	}

	log.Infof("[负荷计算] 计算出 %d 个有效负荷记录（台区=%d, 微网=%d），准备入库...",
		len(recordList), totalRadioAreas, totalPowerAreas)

	// 4. 批量入库（参照 storage_task 的 batchInsert）
	err := t.batchInsert(ctx, recordList, 500)
	if err != nil {
		log.Errorf("[负荷计算] 批量入库失败: %v", err)
		return
	}

	duration := time.Since(startTime)
	log.Infof("[负荷计算] 任务执行完成, 台区=%d个, 微网=%d个, 入库=%d条记录, 耗时=%v",
		totalRadioAreas, totalPowerAreas, len(recordList), duration)
}

// getEquipmentListByArea 查询指定区域类型的设备列表
func (t *LoadCalcTask) getEquipmentListByArea(ctx context.Context, areaConfig LoadCalcAreaConfig) ([]*tbaseequipment.TBaseEquipment, error) {
	// 需要查询的设备类型：配变(10001)、光伏(10012)、储能(10014)、充电桩(10017)、沼气(10013)
	targetTypeLabels := map[int64]bool{
		int64(equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()):  true,
		int64(equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()): true,
		int64(equipment_type_enum.STORAGE.GetEquipmentTypeLabel()):      true,
		int64(equipment_type_enum.CHARGING.GetEquipmentTypeLabel()):     true,
		int64(equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()):       true,
	}

	// 将map转换为数组，在数据库层面过滤
	types := make([]string, 0, len(targetTypeLabels))
	for typeLabel := range targetTypeLabels {
		types = append(types, fmt.Sprintf("%d", typeLabel))
	}

	// 只查询必要的4个字段（mrid, equipmentType, radioAreaMrid, powerAreaMrid）
	selectFields := []string{"mrid", "equipment_type", "radio_area_mrid", "power_area_mrid"}

	// 查询指定类型的设备（在数据库层面过滤，避免查询全部设备）
	// 注意：定时任务中使用 context.Background() 代替 gin.Context
	equipments, err := t.equipmentRepo.GetListByTypesWithContext(
		ctx, // 使用任务的context
		equipment.GetListByTypesDTO{
			Types:        types,        // 传入具体类型，数据库层IN查询
			SelectFields: selectFields, // 只查询必要字段
		},
	)

	if err != nil {
		return nil, fmt.Errorf("查询设备列表失败: %v", err)
	}

	// 过滤：只保留目标类型且有所属区域的设备
	filteredEquipments := make([]*tbaseequipment.TBaseEquipment, 0, len(equipments))
	for _, eq := range equipments {
		// 检查设备类型
		if eq.EquipmentType == nil {
			continue
		}

		if !targetTypeLabels[*eq.EquipmentType] {
			continue
		}

		// 检查有所属区域（使用配置常量）
		if areaConfig.AreaField == PowerAreaConfig.AreaField {
			if eq.PowerAreaMrid != nil && *eq.PowerAreaMrid != "" {
				filteredEquipments = append(filteredEquipments, eq)
			}
		} else if areaConfig.AreaField == RadioAreaConfig.AreaField {
			if eq.RadioAreaMrid != nil && *eq.RadioAreaMrid != "" {
				filteredEquipments = append(filteredEquipments, eq)
			}
		}
	}

	return filteredEquipments, nil
}

// groupEquipmentByArea 按区域分组设备
func (t *LoadCalcTask) groupEquipmentByArea(equipments []*tbaseequipment.TBaseEquipment, areaConfig LoadCalcAreaConfig) map[string][]*tbaseequipment.TBaseEquipment {
	areaMap := make(map[string][]*tbaseequipment.TBaseEquipment)

	for _, eq := range equipments {
		var areaId string
		if areaConfig.AreaField == PowerAreaConfig.AreaField && eq.PowerAreaMrid != nil {
			areaId = *eq.PowerAreaMrid
		} else if areaConfig.AreaField == RadioAreaConfig.AreaField && eq.RadioAreaMrid != nil {
			areaId = *eq.RadioAreaMrid
		}

		if areaId == "" {
			continue
		}

		areaMap[areaId] = append(areaMap[areaId], eq)
	}

	return areaMap
}

// calcAreaLoad 计算单个区域的负荷
// 负荷 = 光伏 + 配变 + 沼气 + 储能 - 充电桩
func (t *LoadCalcTask) calcAreaLoad(ctx context.Context, areaId string, equipments []*tbaseequipment.TBaseEquipment, timeStamp int64, areaConfig LoadCalcAreaConfig) (*t_record.TRecord, error) {
	// 1. 按设备类型分组（使用数据库int64值作为key）
	typeEquipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	for _, eq := range equipments {
		if eq.EquipmentType == nil {
			continue
		}
		typeEquipmentMap[*eq.EquipmentType] = append(typeEquipmentMap[*eq.EquipmentType], eq)
	}

	// 2. 构建Redis Key集合
	ycKeys := make([]string, 0)
	for _, eq := range equipments {
		mrid := eq.Mrid
		// 配变、光伏、沼气的功率：TotW
		ycKeys = append(ycKeys, constant.T_DT_YC+mrid+":TotW")
		// 充电桩功率：ChaW
		ycKeys = append(ycKeys, constant.T_DT_YC+mrid+":ChaW")
		// 储能功率：TotW_SE
		ycKeys = append(ycKeys, constant.T_DT_YC+mrid+":TotW_SE")
	}

	// 3. 批量从Redis读取数据
	ycMap, err := t.hPipGetData2Map(ctx, ycKeys)
	if err != nil {
		return nil, fmt.Errorf("批量读取Redis数据失败: %v", err)
	}

	// 4. 计算各类型功率
	transformerPac := t.getPowerByType(typeEquipmentMap, ycMap, int64(equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()), ":TotW")
	photovoltaicPac := t.getPowerByType(typeEquipmentMap, ycMap, int64(equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()), ":TotW")
	storagePac := t.getPowerByType(typeEquipmentMap, ycMap, int64(equipment_type_enum.STORAGE.GetEquipmentTypeLabel()), ":TotW_SE")
	chargingPac := t.getPowerByType(typeEquipmentMap, ycMap, int64(equipment_type_enum.CHARGING.GetEquipmentTypeLabel()), ":ChaW")
	biogasPac := t.getPowerByType(typeEquipmentMap, ycMap, int64(equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()), ":TotW")

	// 5. 判断是否有有效数据
	if photovoltaicPac+storagePac+chargingPac+transformerPac <= 0 {
		return nil, nil // 无有效数据
	}

	// 6. 计算负荷：光伏 + 储能 - 充电桩 + 配变 + 沼气
	loadPac := photovoltaicPac + storagePac - chargingPac + transformerPac + biogasPac

	// 7. 负荷不能为负
	if loadPac < 0 {
		loadPac = 0
	}

	// 8. 保留2位小数
	loadPac = math.Floor(loadPac*100) / 100

	// 9. 构建记录
	record := &t_record.TRecord{
		RecordID:   t.snowflakeNode.Generate().Int64(),
		No:         areaId + ":loadPac",
		Station:    areaId,
		Prop:       areaConfig.Prop,
		ReportTime: timeStamp,
		Value:      &loadPac,
	}

	log.Debugf("[%s] 区域[%s]负荷计算: 光伏=%.2f, 储能=%.2f, 充电桩=%.2f, 配变=%.2f, 沼气=%.2f, 负荷=%.2f",
		areaConfig.AreaType, areaId, photovoltaicPac, storagePac, chargingPac, transformerPac, biogasPac, loadPac)

	return record, nil
}

// getPowerByType 获取指定类型设备的总功率
func (t *LoadCalcTask) getPowerByType(
	typeEquipmentMap map[int64][]*tbaseequipment.TBaseEquipment,
	ycMap map[string]map[string]string,
	eqTypeLabel int64,
	suffix string,
) float64 {
	equipments, exists := typeEquipmentMap[eqTypeLabel]
	if !exists || len(equipments) == 0 {
		return 0
	}

	totalPower := 0.0
	for _, eq := range equipments {
		key := constant.T_DT_YC + eq.Mrid + suffix
		data, ok := ycMap[key]
		if !ok || len(data) == 0 {
			continue
		}

		// 检查质量码（0表示无效）
		if quality, ok := data["quality"]; ok && quality == "0" {
			continue
		}

		// 解析值
		if valueStr, ok := data["value"]; ok && valueStr != "" {
			if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
				totalPower += value
			}
		}
	}

	return totalPower
}

// hPipGetData2Map 批量从Redis读取Hash数据（Pipeline模式）
func (t *LoadCalcTask) hPipGetData2Map(ctx context.Context, keys []string) (map[string]map[string]string, error) {
	result := make(map[string]map[string]string)

	// 使用Pipeline批量读取
	pipe := t.redisClient.Pipeline()
	cmds := make(map[string]*redis.MapStringStringCmd, len(keys))

	for _, key := range keys {
		cmds[key] = pipe.HGetAll(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	for key, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil || len(data) == 0 {
			continue
		}
		result[key] = data
	}

	return result, nil
}

// batchInsert 批量插入记录（参照 storage_task.batchInsert）
func (t *LoadCalcTask) batchInsert(ctx context.Context, records []t_record.TRecord, batchSize int) error {
	if t.historyStore == nil {
		return fmt.Errorf("historyStore未初始化")
	}

	if len(records) == 0 {
		return nil
	}

	// 调用StorageTask的batchInsert方法
	return t.historyStore.batchInsert(ctx, records, batchSize)
}
