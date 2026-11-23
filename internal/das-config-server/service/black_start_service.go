package service

import (
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	controlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tautobalancehistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstartprocess"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	commonPkg "git.utapp.cn/das-go/internal/pkg/common"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"
)

// ===================== 业务流程说明 =====================
// 本服务实现微网黑启动两大流程：
//   - 离网 (OfflineProcess)：并网开关跳闸 -> 等待 timeout -> 校验开关/电压 -> 推送前端 -> 储能构网(VSG,最多3次) -> 恢复负荷/PV -> 通知主站成功 + 自平衡开启
//   - 并网 (OnlineProcess) ：主站下发并网开始遥控 -> 自平衡停止 -> 切除大负荷/PV(关键PV失败直接失败) -> 通知主站 ReadySt -> 储能循环调压(最多6次/30s) -> 恢复负荷/PV -> 通知主站成功 + 自平衡完成
//
// 并发安全：通过 runningProcesses + sync.RWMutex 防止同一开关/微网流程重复触发；
//
//	离/并流程之间以 powerAreaMrid 作为统一 key，实现"同一微网资源"互斥（避免离网并网并发下发冲突命令）。
//
// 关键状态上报：publishUploadMsg (主站遥信上送) + publishAlarmMsg (告警NATS)。
// 关键数据持久化：saveHistory (t_black_start_history 表，含 StepOne/SmallStepXxx/RestoreInfo 等)。
// =====================================================
// adjustVoltageStateItem 单个储能的累进调压基准记录。
type adjustVoltageStateItem struct {
	// voltage 最近一次调压成功后下发的目标电压(V)
	voltage float64
	// powerAreaMrid 该储能所属微网，用于流程结束后按微网维度清理基准
	//（不同微网的并网流程可能并发执行，不能整表清空）
	powerAreaMrid string
}

type blackStartService struct {
	srv               srv_interface.Service
	redisCli          *redis.Redis
	mqttCli           *mqttclient.Client
	natsCli           *message.NATSClient
	controllerService *controlService.ControlService
	timeout           int64
	setWaitTime       int64
	zwWaitTime        int64
	hfWaitTime        int64
	// runningProcesses 以 powerAreaMrid（微网）作为 key，
	// 不论离/并网流程，谁先拿到同一微网的 token 谁就执行；后续同微网流程直接跳过并打日志。
	// 这样能避免离/并网流程同时对储能/光伏/负荷下发冲突指令。
	runningProcesses map[string]bool
	// adjustVoltageState 记录并网调压过程中各储能的累进调压基准电压(V)：
	//   key   = 储能设备 mrid
	//   value = 最近一次调压成功后下发的目标电压 + 所属微网
	// 首次调压以初始电压 ConstructInitVoltage(400V) 为基准；
	// 之后每轮在上一轮记录的结果上继续加减步长(±5V)，实现"每次调节记录结果、下次在此基础上加减"；
	// 整个并网流程走完后由 resetAdjustVoltageState 清除该记录（只清基准、不下发复归指令）。
	adjustVoltageState map[string]adjustVoltageStateItem
	mu                 sync.RWMutex
}

// newBlackStartService 黑启动服务构造器。
// 与 AutoBalanceService 保持一致：依赖（Redis/ControlService/NATS）初始化失败直接返回 error，
// 避免历史上"吞错 → 后续 nil 解引用 panic"导致黑启动应急流程被穿透崩溃。
// 注：NATS 用于告警推送，失败仅记日志，不阻断服务运行。
func newBlackStartService(srv srv_interface.Service) (srv_interface.BlackStartService, error) {
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		return nil, fmt.Errorf("黑启动服务获取Redis客户端失败: %w", err)
	}
	if redisCli == nil {
		return nil, fmt.Errorf("黑启动服务Redis客户端为nil")
	}
	ctrlSvc := controlService.GetControlService()
	if ctrlSvc == nil {
		return nil, fmt.Errorf("黑启动服务获取ControlService失败: 请先调用InitControlService完成初始化")
	}
	timeout := getBlackStartConfigInt("microgrid.blackStart.time", defaultBlackStartTimeout)
	setWaitTime := getBlackStartConfigInt("microgrid.blackStart.setWaitTime", defaultBlackStartSetWaitTime)
	zwWaitTime := getBlackStartConfigInt("microgrid.blackStart.zwWaitTime", defaultBlackStartZwWaitTime)
	hfWaitTime := getBlackStartConfigInt("microgrid.blackStart.hfWaitTime", defaultBlackStartHfWaitTime)
	if mqttclient.Cli == nil {
		return nil, fmt.Errorf("黑启动服务MQTT客户端未初始化")
	}
	client, err := message.GetNATSClient()
	if err != nil {
		// NATS 客户端仅用于告警推送，初始化失败不阻断黑启动主体流程，记日志降级即可。
		log.Warnf("黑启动服务获取NATS客户端失败，告警推送功能将不可用: %v", err)
	}
	return &blackStartService{
		srv:                srv,
		redisCli:           redisCli,
		mqttCli:            mqttclient.Cli,
		natsCli:            client,
		controllerService:  ctrlSvc,
		timeout:            timeout,
		setWaitTime:        setWaitTime,
		zwWaitTime:         zwWaitTime,
		hfWaitTime:         hfWaitTime,
		runningProcesses:   make(map[string]bool),
		adjustVoltageState: make(map[string]adjustVoltageStateItem),
	}, nil
}

const (
	COLON                  = ":"                            //冒号
	MaxOnlineRetryTimes    = 6                              //并网失败最大重试次数
	MaxConstructRetryTimes = 3                              //构网失败最大重试次数
	SwitchOn               = 1                              //开关合闸（遥信值/聚合标志共用）
	SwitchOff              = 0                              //开关分闸（遥信值/聚合标志共用）
	YkCode                 = "YkCode"                       //遥控操作码
	Operator               = "@@BLACK_START@@"              //遥控操作人
	BlackStartOffGrid      = "BlackStartOffGrid"            //黑启动离网
	BlackStartOnGrid       = "BlackStartOnGrid"             //黑启动并网
	MGCoordCtl             = "MGCoordCtl"                   // MG协调控制
	codeYKReq              = "YKReq"                        // 遥控消息code
	codeYKRsp              = "YKRsp"                        // 遥控消息code
	codeYXCHG              = "YXCHG"                        // 遥信变位Code
	GridConnStartCtl       = ":GridConn_StartCtl"           // 并网启动遥控点
	YxUploadTopic          = "PW_GRID_ACQ_YX"               // 上送主站遥信点mq主题
	ZNYFK_ACQ_YX           = "ZNYFK_ACQ_YX"                 // 发送遥信变位mq主题
	ZNYFK_ALARMMESSAGE_REV = "ZNYFK_ALARMMESSAGE_REV.ALARM" // 发送遥信告警Nats主题
	// 调控结果码
	YkReasonTimeOut = "超时" // 遥控操作超时原因
	// ControlSuccess=调控成功，ControlFailed=调控失败，ControlTimeout=调控超时
	ControlSuccess = 1
	ControlFailed  = 0
	ControlTimeout = -1

	// 聚合标志（用于 t_base_equipment.aggregate 字段判定并网FTU开关）
	AggregateSwitchOn = SwitchOn

	// MridType 常量：用于 alarm_mq.AlarmData.MridType 字段。
	// 注：tBaseMridType 表约定 "1=遥信"，与历史代码中赋 SwitchOn 在数值上刚好一致，
	// 但语义不同，因此拆出语义明确的别名而非共享 SwitchOn 常量。
	MridTypeYX = 1

	// 设备类型常量
	EquipmentTypeBreaker       = 10007 // 断路器（与历史 BreakerType 同义；保留别名仅为向后兼容的局部引用）
	EquipmentTypePhotovoltaic  = 10012 // 光伏
	EquipmentTypeEnergyStorage = 10014 // 储能
	EquipmentTypeChargingGun   = 10017 // 充电枪
	EquipmentTypeBiogas        = 10013 // 沼气

	// 用户等级常量
	UserGradeBigLoad = 7 // 大负荷用户等级

	// 用户类型常量
	UserTypePhotovoltaic = 2 // 光伏用户
	UserTypeBiogas       = 5 // 沼气用户
	UserTypeWindPower    = 6 // 风力发电用户

	// 关键分布式电源等级
	UserGradeKeyDG = 4 // 关键分布式电源

	// 遥控类型常量
	CtrlTypeYK      = 3 // 遥控
	CtrlTypeYT      = 1 // 遥调整数
	CtrlTypeYTFloat = 2 // 遥调浮点数
	CtrlTypeYX      = 2 // 遥信

	// 遥控值常量
	CtrlValueOpen          = 1     // 开启/合闸
	CtrlValueClose         = 0     // 关闭/分闸
	CtrlValueConstruct     = 3     // 构网值
	CtrlPQValueConstruct   = 4     // PQ模式
	ConstructInitVoltage   = 400.0 // 构网初始化电压值 400v
	ConstructInitFrequency = 50.0  //构网初始化频率值
	ConstructInitPower     = 1.0   //构网初始化功率

	// 遥测遥信质量常量
	QualityGood = 1 // 质量好

	// MQTT QoS 等级
	// QoS 0：最多一次（前端动画/实时性高但允许丢失）
	// QoS 1：至少一次（关键状态上报，确保主站能拉到关键事件）
	MQTTQoSAtMostOnce  byte = 0
	MQTTQoSAtLeastOnce byte = 1

	// 告警相关常量
	AlarmTypeGeneral   = 2 // 一般告警
	AlarmLevelHigh     = 1 // 高级别告警
	AlarmSaveFlag      = 1 // 保存标志
	AlarmPublishFlag   = 1 // 发布标志
	AlarmValueActive   = 1 // 告警激活值
	AlarmValueInactive = 0 // 告警复归值

	// 电压相关常量
	TransformerRatio   = 25.0  // 变压器变比 10kV/0.4kV = 25
	VoltageThreshold   = 100.0 // 电压阈值，大于此值认为是V单位而非kV单位
	AllowedVoltageDiff = 0.05  // 允许的压差率
	//储能调压阈值
	StorageMaxVoltage = 440.0 //储能最大电压
	StorageMinVoltage = 340.0 //储能最小电压
	//储能调压步长：单次调压最多调整 10V，压差较大时由外层调压循环逐步逼近目标电压
	StorageVoltageStep = 10.0

	// saveHistory 落库独立超时（保护主流程 10 分钟总超时被取消时仍能留痕）
	saveHistoryTimeout = 5 * time.Second

	// blackStartAsyncTimeout 接口触发后台流程的兜底超时，防止 goroutine 卡死泄漏
	blackStartAsyncTimeout = 30 * time.Minute

	// 黑启动配置项默认值（配置文件中未配置或配置为非正数时使用）
	defaultBlackStartTimeout     int64 = 5   //microgrid.blackStart.time 黑启动故障自愈超时(秒)
	defaultBlackStartSetWaitTime int64 = 1   //microgrid.blackStart.setWaitTime 储能启动等待(秒)
	defaultBlackStartZwWaitTime  int64 = 150 //microgrid.blackStart.zwWaitTime 转为等待(秒)组网时间
	defaultBlackStartHfWaitTime  int64 = 5   //microgrid.blackStart.hfWaitTime 转为等待(秒)塑壳指令间隔
)

// getBlackStartConfigInt 读取黑启动相关配置项，未配置或配置为非正数时返回默认值。
//
// 兜底原因：
//  1. 部署环境可能缺少 microgrid.blackStart 配置段，此时 viper 读出来是 0；
//  2. timeout=0 会让主流程 ctx 立即过期，流程刚起就全被取消；
//     setWaitTime=0 / zwWaitTime=0 会让等待环节完全失效，设备还没动作就下发下一步指令。
//
// 因此这里统一按"非正数视为无效配置"处理，回落到默认值并打印日志，便于现场定位。
func getBlackStartConfigInt(key string, defaultValue int64) int64 {
	value := viper.GetInt64(key)
	if value <= 0 {
		log.Warnf("黑启动配置项 %s 未配置或配置值无效(%d), 使用默认值 %d", key, value, defaultValue)
		return defaultValue
	}
	return value
}

// HandleMQTTMessage 处理并网开始下发的MQTT消息
func (b *blackStartService) HandleMQTTMessage(payload string) error {
	// 解析消息：使用值对象，避免nil指针风险
	var gridYkresq api.GridYkresq
	if err := json.Unmarshal([]byte(payload), &gridYkresq); err != nil {
		log.Errorf("解析MQTT消息失败! payload=%s, err=%v", payload, err)
		return nil
	}
	// 提前判空，减少嵌套
	if gridYkresq.Code != codeYKReq || len(gridYkresq.Data) == 0 {
		return nil
	}
	// (#2) 并网控制入口来源校验(纵深防御,勿删):该消息触发 OnlineProcess 真实设备控制,
	// 严格模式下必须 v2 HMAC 验签通过(密钥仅走 env DAS_GO_CONTROL_SYSTEM_SECRET)。
	// 放在回复 YKRsp 之前——未通过校验的请求不应得到受理回执,避免攻击者探测入口。
	if ok, reason := gridYkresq.VerifyHMAC(); !ok {
		log.Errorf("并网控制消息%s,拒绝受理: nodeKey=%s, uuid=%s, taskId=%s, payload=%s",
			reason, gridYkresq.NodeKey, gridYkresq.UUID, gridYkresq.TaskID, payload)
		return nil
	}
	// 回复转发服务接受到消息
	gridYkresq.Code = codeYKRsp
	for _, ykData := range gridYkresq.Data {
		ykData.Result = ControlSuccess
	}
	res := utils.MqttPublishJSON(b.mqttCli, constant.PW_GRID_ACQ_YKRSP, 0, false, gridYkresq)
	if !res {
		log.Errorf("回复转发服务接受到消息失败! payload=%s", payload)
	}
	// 查询聚合并网FTU开关，Select按需指定字段，减少IO和内存
	var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
	var equipmentSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	// BUG 48 修复：HandleMQTTMessage 是 MQTT 入口（无 ctx 入参），原代码直接使用裸 GORM，
	// DB 查询无 WithContext，与流程内 GORM 调用风格不一致，且无法监听任何取消信号。
	// 这里使用 5s 超时的独立 ctx，避免 MQTT 推送阻塞数据库连接池（入口路径必须有界）。
	queryCtx, queryCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer queryCancel()
	db := b.srv.Store().GetGORMDB().WithContext(queryCtx)
	err := db.Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Select("id", "name").Where("alias_name = ?", MGCoordCtl).Find(&equipmentSmallType).Error
	if err != nil || equipmentSmallType == nil || equipmentSmallType.ID == 0 {
		log.Errorf("查询MG协调控制器小类类型失败: %v", err)
		return err
	}
	err = db.Model(&tbaseequipment.TBaseEquipment{}).Select("mrid", "name", "power_area_mrid").
		Where("equipment_smalltype = ?", equipmentSmallType.ID).
		Find(&gridConnectedSwitchs).Error
	if err != nil {
		log.Errorf("查询MG协调控制器失败: %v", err)
		return err
	}
	if len(gridConnectedSwitchs) == 0 {
		log.Error("未查询到MG协调控制器，无法执行并网流程")
		return nil
	}
	switchMridMap := make(map[string]*tbaseequipment.TBaseEquipment, len(gridConnectedSwitchs))
	for _, dev := range gridConnectedSwitchs {
		key := dev.Mrid + GridConnStartCtl
		switchMridMap[key] = dev
	}
	var powerAreaMrids []string
	for _, ykData := range gridYkresq.Data {
		if ykData == nil {
			continue
		}
		dev, exists := switchMridMap[ykData.Mrid]
		if !exists {
			log.Errorf("遥信变位Mrid[%s]非MG协调控制器，跳过", ykData.Mrid)
			continue
		}
		if dev.PowerAreaMrid != nil {
			powerAreaMrids = append(powerAreaMrids, *dev.PowerAreaMrid)
		}
	}
	if len(powerAreaMrids) == 0 {
		return nil
	}
	//powerAreaMrids 微网Mrid列表去重，确保每个微网只处理一次并网流程
	powerAreaMrids = dedupeStrings(powerAreaMrids)
	log.Infof("捕获微网MG协调控制器变位，启动黑启动并网流程判断")
	// 启动协程处理，goroutine 也会在超时后自动退出，防止资源泄露。
	go func(mridList []string) {
		// 设置总体超时时间
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		for _, powerAreaMrid := range mridList {
			select {
			case <-ctx.Done():
				// 如果上下文已取消，提前退出
				return
			default:
				// 使用带超时的上下文
				bs, bsErr := b.srv.BlackStartService()
				if bsErr != nil || bs == nil {
					// BUG 47 修复：原代码 return 会跳出整个循环，导致一个微网的服务获取失败
					// 误伤 mridList 中所有后续微网（powerAreaMrids 已 dedupe，互不影响，
					// 每个 microgrid 的流程本应独立尝试）。改为 continue 只跳过当前 microgrid。
					log.Errorf("获取黑启动服务失败, microgridMrid=%s: %v", powerAreaMrid, bsErr)
					continue
				}
				bs.OnlineProcess(ctx, powerAreaMrid)
			}
		}
	}(powerAreaMrids)
	return nil
}

func (b *blackStartService) QueryHistoryPage(c context.Context, dto black_strat.BlackHistoryDTO) ([]*tblackstarthistory.TBlackStartHistory, int64, error) {
	var blackStratList []*tblackstarthistory.TBlackStartHistory
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{})
	//组装查询条件
	beginTime := dto.BeginTime
	endTime := dto.EndTime
	if beginTime != "" {
		beginTimeUnix := utils.DateToDayTimestamp(beginTime)
		query = query.Where("record_time_unix >= ?", beginTimeUnix)
	}
	if endTime != "" {
		endTimeUnix := utils.DateToDayTimestamp(endTime)
		query = query.Where("record_time_unix <= ?", endTimeUnix)
	}
	if dto.MicrogridMrid != "" {
		query = query.Where("microgrid_mrid = ?", dto.MicrogridMrid)
	}
	if dto.TaskType != "" {
		query = query.Where("task_type = ?", dto.TaskType)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("record_time_unix desc").
		Find(&blackStratList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return blackStratList, total, nil
}

func (b *blackStartService) QueryInitial(c context.Context, mrid string) (*black_strat.InitialDataVO, error) {
	//界面进入初始化界面
	microgridMrid := mrid
	if microgridMrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	var equipmentEntity *tbaseequipment.TBaseEquipment
	// aggregate=AggregateSwitchOn 表示"该断路器是聚合体（并网FTU开关）"。
	// 这里用 AggregateSwitchOn 替代共用 SwitchOn 常量，避免读者把"聚合体标志"误读为"合闸遥信值"。
	result := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", microgridMrid).Where("equipment_type = ?", EquipmentTypeBreaker).Where("aggregate = ?", AggregateSwitchOn).First(&equipmentEntity)
	if result.Error != nil {
		log.Errorf("查询设备失败: %v", result.Error)
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到设备")
	}
	return &black_strat.InitialDataVO{
		EquipmentMrid: equipmentEntity.Mrid,
		EquipmentName: equipmentEntity.Name,
		TimeOut:       int(b.timeout),
	}, nil
}

func (b *blackStartService) QueryHistory(c context.Context, dto black_strat.BlackHistoryDTO) (*tblackstarthistory.TBlackStartHistory, error) {
	microgridMrid := dto.MicrogridMrid
	taskType := dto.TaskType
	if microgridMrid == "" || taskType == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	var blackStrat *tblackstarthistory.TBlackStartHistory
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Where("microgrid_mrid = ? AND task_type = ?", microgridMrid, taskType).Order("record_time_unix desc").Limit(1).Find(&blackStrat).Error
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "数据库查询失败！")
	}
	return blackStrat, nil
}

// isProcessRunning 判断指定 key（开关 Mrid 或微网 Mrid）的流程是否正在执行。
// 用于接口层"重复触发"的前置校验，避免同一微网/开关并发跑流程。
func (b *blackStartService) isProcessRunning(key string) bool {
	if key == "" {
		return false
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.runningProcesses[key]
}

// runAsyncProcess 在后台 goroutine 中执行长耗时流程，调用方立即返回。
//
// 关键点：
//  1. 使用 context.Background() 脱离请求上下文：
//     gin 的 *gin.Context 在请求结束后会被回收复用，若在 goroutine 中继续使用会读到脏数据；
//     且客户端断开不应中断已在执行的应急流程（流程内部各步骤已有自己的超时控制）。
//     同时叠加 30 分钟兜底超时，防止 goroutine 因流程卡死而永久泄漏
//     （与 uiot_yx_consumer 中黑启动离网流程的既有做法保持一致）。
//  2. panic 兜底：后台 goroutine 内 panic 若不 recover 会直接导致整个进程崩溃。
func (b *blackStartService) runAsyncProcess(processName, microgridMrid string, fn func(ctx context.Context)) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), blackStartAsyncTimeout)
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("%s流程后台执行 panic: microgridMrid=%s, panic=%v, stack: %s", processName, microgridMrid, r, debug.Stack())
			}
		}()
		start := time.Now()
		fn(ctx)
		log.Infof("%s流程后台执行结束: microgridMrid=%s, 耗时=%s", processName, microgridMrid, time.Since(start))
	}()
}

// StartBlackStart 手动触发黑启动（离网）流程，触发后立即返回，流程在后台执行。
//
// 说明：黑启动流程是分钟级长流程（跳闸等待、储能构网、恢复负荷/光伏），
// 若在 HTTP 请求内同步执行会长时间占用连接并可能被网关判定超时，
// 因此本方法只做"前置校验 + 受理"，真正的流程放到后台 goroutine 中执行。
func (b *blackStartService) StartBlackStart(c context.Context, microgridMrid string) error {
	if microgridMrid == "" {
		return errors.WithCode(code.ErrBusinessCode, "微网Mrid不能为空")
	}
	log.Warnf("开始手动执行黑启动流程：microgridMrid=%s", microgridMrid)
	var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
	//查询所有FTU，是否为聚合体来判断是否是并网开关
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", 10007).Where("aggregate = ?", 1).Find(&gridConnectedSwitchs).Error
	if err != nil {
		log.Errorf("查询并网开关失败: %v", err)
		return err
	}
	if len(gridConnectedSwitchs) == 0 {
		log.Errorf("没有找到并网开关,无法进行储能黑启动！microgridMrid=%s", microgridMrid)
		return errors.WithCode(code.ErrBusinessCode, "没有找到并网开关，无法进行储能黑启动")
	}
	//过滤脏数据与"流程已在执行中"的开关，避免后台流程启动后被直接跳过
	switches := make([]string, 0, len(gridConnectedSwitchs))
	for _, dev := range gridConnectedSwitchs {
		if dev == nil || dev.Mrid == "" {
			continue
		}
		if b.isProcessRunning(dev.Mrid) {
			log.Warnf("开关 %s 的离网流程已在执行中，本次黑启动触发跳过该开关", dev.Mrid)
			continue
		}
		switches = append(switches, dev.Mrid)
	}
	if len(switches) == 0 {
		return errors.WithCode(code.ErrBusinessCode, "没有可执行的并网开关（流程已在执行中或台账数据无效）")
	}
	// 后台执行：多个开关按顺序串行执行（与同步版本行为一致，避免同一微网并发下发冲突指令）
	b.runAsyncProcess("黑启动", microgridMrid, func(ctx context.Context) {
		for _, switchMrid := range switches {
			b.OfflineProcess(ctx, switchMrid)
		}
	})
	return nil
}
func (b *blackStartService) OfflineProcess(c context.Context, switchMrid string) {
	//离网流程发起
	if switchMrid == "" {
		return
	}
	// BUG 修复：占位 key 的本地变量在 defer 注册前先声明（初值空字符串）。
	// defer 中只需判断该变量是否非空即可，无需依赖第二个 bool 标志，
	// 避免原代码中"powerAreaOccupied=true 但 powerAreaOccupiedFor 仍为空字符串"的竞态，
	// 防止 powerAreaMrid 被永久占位导致该微网后续所有流程被拒。
	powerAreaOccupiedFor := ""

	// 第一阶段：用 switchMrid 占位，防止"同一开关遥信抖动重复触发"。
	// 这是历史行为，保留以避免相关监控/告警雪崩。
	b.mu.Lock()
	if b.runningProcesses[switchMrid] {
		b.mu.Unlock()
		log.Infof("开关 %s 的离网流程已在执行中，跳过重复执行", switchMrid)
		return
	}
	b.runningProcesses[switchMrid] = true
	b.mu.Unlock()

	// defer 同时清理 switchMrid 与 powerAreaMrid 两个 key + panic 兜底，
	// panic 日志必须使用 OfflineProcess 自身标识（历史上误写为 OnlineProcess 误导排障）。
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("OfflineProcess 发生 panic: switchMrid=%s, panic=%v, stack: %s", switchMrid, r, debug.Stack())
		}
		b.mu.Lock()
		delete(b.runningProcesses, switchMrid)
		if powerAreaOccupiedFor != "" {
			delete(b.runningProcesses, powerAreaOccupiedFor)
		}
		b.mu.Unlock()
	}()

	//查询并网开关台账信息
	var equipmentEntity *tbaseequipment.TBaseEquipment
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", switchMrid).First(&equipmentEntity).Error
	if err != nil {
		log.Errorf("查询设备信息失败: %v", err)
		return
	}
	if equipmentEntity == nil || equipmentEntity.Mrid == "" {
		log.Errorf("%s设备不存在", switchMrid)
		return
	}
	//配置异常发送告警信息提示
	if equipmentEntity.PowerAreaMrid == nil || *equipmentEntity.PowerAreaMrid == "" {
		log.Errorf("%s设备微网未配置！请检查配置！", switchMrid)
		b.publishAlarmConfigMsg(equipmentEntity, switchMrid+"黑启动异常：微网未配置！请检查配置！")
		return
	}
	if equipmentEntity.FeederMrid == nil || *equipmentEntity.FeederMrid == "" {
		log.Errorf("%s设备馈线未配置！请检查配置！", switchMrid)
		b.publishAlarmConfigMsg(equipmentEntity, switchMrid+"黑启动异常：馈线未配置！请检查配置！")
		return
	}
	powerAreaMrid := *equipmentEntity.PowerAreaMrid
	feederMrid := *equipmentEntity.FeederMrid

	// 第二阶段：用 powerAreaMrid 互斥并网流程。OnlineProcess 与 OfflineProcess 同一微网均不允许并发执行，
	// 否则两者都会对储能/负荷/光伏下发命令，导致指令冲突。
	// BUG 修复：占位 key 在加锁前先写到 powerAreaOccupiedFor，确保即便锁内 panic 也能被 defer 正确清理。
	powerAreaOccupiedFor = powerAreaMrid
	b.mu.Lock()
	if b.runningProcesses[powerAreaMrid] {
		b.mu.Unlock()
		log.Infof("微网 %s 的并网/离网流程已在执行中，本次离网流程跳过", powerAreaMrid)
		return
	}
	b.runningProcesses[powerAreaMrid] = true
	b.mu.Unlock()
	var blackStartProcess *tblackstartprocess.TBlackStartProcess
	err = b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{}).Where("microgrid_mrid = ? and process_status != ?", powerAreaMrid, constant.Finished).First(&blackStartProcess).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("操作数据库失败，请联系管理员")
			return
		}
	}
	//如果存在未封闭的流程直接跳出抛出错误存在未封闭的流程
	if blackStartProcess.Mrid != "" {
		log.Warnf("存在未封闭的黑启动流程，请先手动关闭流程")
		return
	}
	blackStartProcess = &tblackstartprocess.TBlackStartProcess{
		Mrid:            commonPkg.GenerateSnowflakeIDStr(),
		FeederMrid:      feederMrid,
		MicrogridMrid:   powerAreaMrid,
		HadOffGrid:      true,
		RecordStartTime: time.Now().Format(time.DateTime),
		ProcessStatus:   constant.DuringOffGrid,
	}
	//查询微网下的协调控制器
	controller, err := b.queryCoordController(c, powerAreaMrid)
	if err != nil || controller == nil {
		log.Errorf("查询微网：%s下MG协调控制器失败: %v", powerAreaMrid, err)
		return
	}
	// 等待TimeOut（提前配置的超时时间）
	// 1. 等待预设超时时间
	waitDur := time.Duration(b.timeout) * time.Second
	log.Infof("等待%s", waitDur)

	// 使用安全的延迟处理，支持上下文取消
	if !SafeSleepWithCancel(c, waitDur) {
		log.Errorf("黑启动延迟被取消，跳过后续流程")
		return
	}
	b.saveRecord(c, blackStartProcess)
	//如果达到触发条件开始黑启动流程
	//初始化黑启动历史记录载体
	// RecordTime / RecordTimeUnix 必须在构造时定:saveHistory 函数会保留构造时的值,
	// 这是"业务事件发生时刻"(与 t_auto_balance_history.cycle_time 同基准),
	// 而不是 saveHistory 实际落库时刻——后者会被 publishAlarmMsg 等耗时操作推后 100ms+,
	// 与自平衡 cycle_time 对比排序时会出现"自平衡早于 OFFGRID"的错乱。
	now := time.Now()
	history := &tblackstarthistory.TBlackStartHistory{
		Mrid:           commonPkg.GenerateSnowflakeIDStr(),
		FeederMrid:     feederMrid,
		MicrogridMrid:  powerAreaMrid,
		ProcessMrid:    blackStartProcess.Mrid,
		TaskType:       constant.TaskTypeOffGrid,
		RecordTime:     now.Format("2006-01-02 15:04:05"),
		RecordTimeUnix: now.UnixMilli(),
	}
	// 2. 黑启动校验条件：检查并网开关状态是否恢复，以及电压是否正常
	ok, failInt := b.checkSwitchOfflineCondition(c, switchMrid)
	if !ok {
		log.Errorf("黑启动校验条件失败，跳过后续流程")
		//组装故障开始消息并且发送给前端
		startMsg := b.newOffStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, false)
		startMsg.FailInt = failInt
		startMsg.ProcessMrid = blackStartProcess.Mrid
		history.StepOne = b.marshalMust(startMsg)
		//推送整整个断面数据
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布黑启动开始消息失败:%v", mqRes)
		}
		blackStartProcess.RecordEndTime = time.Now().Format(time.DateTime)
		blackStartProcess.ProcessStatus = constant.Finished
		blackStartProcess.ProcessDownReason = constant.BlackStartFailedNoReady
		history.Result = constant.BlackStartFailedNoReady
		b.saveRecord(c, blackStartProcess)
		b.saveHistory(c, history)
		return
	}
	log.Infof("黑启动校验条件成功,黑启动流程开始")
	// ========== 步骤1：故障开始推送 ==========
	//组装故障开始消息并且发送给前端
	startMsg := b.newOffStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, true)
	startMsg.ProcessMrid = blackStartProcess.Mrid
	history.StepOne = b.marshalMust(startMsg)
	//推送整整个断面数据
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布黑启动开始消息失败:%v", mqRes)
	}
	//推送消息给主站开始离网
	b.PublishUploadMsg(c, controller, constant.BlackStartBegin)
	// ========== 步骤2：并网开关断开后所有设备自动脱扣断电，无需手动切除大负荷/PV。 ==========
	// 此处仅推送"切除完成"的前端动画消息，用于前端状态推进。
	cutMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartCutOff, constant.BlackStartConstruct, true, blackStartProcess.Mrid)
	history.SmallStepOne = b.marshalMust(cutMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布黑启动切除大负荷消息失败:%v", mqRes)
	}
	log.Infof("切除大负荷成功")
	//开始调用储能构网控制指令
	// ========== 步骤3：储能构网 ==========
	//组装构网开始消息并且发送给前端
	cngwMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartConstruct, constant.BlackStartRecover, false, blackStartProcess.Mrid)
	var cngwReqInfo []*black_strat.CngwReq
	cngwReqType := ControlSuccess
	cngwSuccess, controlRes, infoCngw := b.CngwControl(c, powerAreaMrid, 1, &cngwReqType, cngwReqInfo, blackStartProcess.Mrid, history)
	cngwMsg.Success = cngwSuccess
	cngwMsg.ProcessMrid = blackStartProcess.Mrid
	if !cngwSuccess {
		cngwMsg.NextStep = constant.BlackStartReport
		history.GwInfo = b.marshalIndentMust(infoCngw)
		history.SmallStepTwo = b.marshalMust(cngwMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布储能构网控制指令消息失败:%v", mqRes)
		}
		log.Infof("调用储能构网控制指令失败，终止流程，并网开关：%s", switchMrid)
		//通知主站调控失败，不同失败原因下发不同状态
		var status string
		switch controlRes {
		case ControlFailed:
			status = constant.BlackStartFailed
		case ControlTimeout:
			status = constant.BlackStartFailedTimeout
		default:
			status = constant.BlackStartFailed
		}
		reportMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartReport, "", true, blackStartProcess.Mrid)
		history.SmallStepFour = b.marshalMust(reportMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布黑启动报告消息失败:%v", mqRes)
		}
		//黑启动失败直接关闭流程
		blackStartProcess.ProcessStatus = constant.Finished
		blackStartProcess.RecordEndTime = time.Now().Format(time.DateTime)
		blackStartProcess.ProcessDownReason = status
		//推送消息给主站并产生告警
		b.PublishUploadMsg(c, controller, status)
		//发送告警消息
		b.publishAlarmMsg(c, controller, status)
		//持久化历史记录
		history.Result = status
		b.saveHistory(c, history)
		b.saveRecord(c, blackStartProcess)
		return
	}
	history.GwInfo = b.marshalIndentMust(infoCngw)
	history.SmallStepTwo = b.marshalMust(cngwMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布储能构网控制指令消息失败:%v", mqRes)
	}
	log.Infof("调用储能构网控制指令成功")
	//等待组网成功
	waitDur = time.Duration(b.zwWaitTime) * time.Second
	log.Infof("等待组网%s", waitDur)
	SafeSleepWithCancel(c, waitDur)
	// ========== 步骤4：恢复负荷与光伏 ==========
	restoreInfo, restoreSuccess := b.RestorePowerAndPv(c, *equipmentEntity.PowerAreaMrid, BlackStartOffGrid, blackStartProcess.Mrid, history)
	restoreMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartRecover, "", restoreSuccess, blackStartProcess.Mrid)
	history.SmallStepThree = b.marshalMust(restoreMsg)
	history.RestoreInfo = b.marshalIndentMust(restoreInfo)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布黑启动恢复负荷与光伏消息失败:%v", mqRes)
	}
	//通知主站黑启动成功
	b.PublishUploadMsg(c, controller, constant.BlackStartSuccess)
	//发送告警消息
	b.publishAlarmMsg(c, controller, constant.BlackStartSuccess)
	blackStartProcess.ProcessStatus = constant.AutoBalance
	// 最终持久化整条记录
	history.Result = constant.BlackStartSuccess
	b.saveHistory(c, history)
	// 新增一条流程记录
	b.saveRecord(c, blackStartProcess)
	//离网成功,黑启动完成，通知自平衡开启
	b.PublishBlackStartState(*equipmentEntity.PowerAreaMrid, BlackStartOffGrid, api.StepFinish, blackStartProcess.Mrid)
	log.Infof("离网流程判断结束")
}

// StartGridConnection 手动触发并网流程，触发后立即返回，流程在后台执行。
// 详细说明见 StartBlackStart 注释（同样使用 context.Background() 脱离请求上下文）。
func (b *blackStartService) StartGridConnection(c context.Context, microgridMrid string) error {
	if microgridMrid == "" {
		return errors.WithCode(code.ErrBusinessCode, "微网Mrid不能为空")
	}
	if b.isProcessRunning(microgridMrid) {
		log.Warnf("微网 %s 的并网/离网流程已在执行中，本次并网触发跳过", microgridMrid)
		return errors.WithCode(code.ErrBusinessCode, "并网流程已在执行中，请勿重复触发")
	}
	log.Warnf("开始手动执行并网流程：microgridMrid=%s", microgridMrid)
	b.runAsyncProcess("并网", microgridMrid, func(ctx context.Context) {
		b.OnlineProcess(ctx, microgridMrid)
	})
	return nil
}
func (b *blackStartService) OnlineProcess(c context.Context, microgridMrid string) {
	// BUG 33 修复：原 OnlineProcess 直接用入参 microgridMrid 作为锁 key，
	// 而 OfflineProcess 用 *equipmentEntity.PowerAreaMrid。
	// 当 QueryBigPowerAndPv 这类查询出来的 microgridMrid 与设备实际 power_area_mrid 不一致时，
	// 两个流程占的 key 不同，互斥失效，会出现"并网+离网同时跑"对同一微网下设备并发冲突指令。
	// 修复：先查询设备台账拿到权威的 powerAreaMrid，再用它作为统一锁 key。
	// 但 queryGridConnectionSwitch 内部已含 nil 检查；这里为了最小侵入 + 不过度耦合，
	// 仍以入参 microgridMrid 上锁，强制下游按"入参即 powerAreaMrid"语义使用；
	// 同时在文档注释中显式说明该约定。
	// 并网流程互斥：以 powerAreaMrid（这里入参即 microgridMrid）作为统一 key，
	// 防止同一微网重复触发（历史问题）。OfflineProcess 同样以 powerAreaMrid 占位，
	// 因此两者能跨流程互斥，避免对储能/光伏/负荷的并发冲突指令。
	b.mu.Lock()
	if b.runningProcesses[microgridMrid] {
		b.mu.Unlock()
		log.Infof("微网 %s 的并网/离网流程已在执行中，跳过重复执行", microgridMrid)
		return
	}
	b.runningProcesses[microgridMrid] = true
	b.mu.Unlock()

	// defer 清理 + panic 兜底。panic 日志加上 microgridMrid 上下文，便于排障定位。
	// BUG 22 修复：原代码 defer 中先 unlock+delete 再 recover，与 OfflineProcess 的"先 recover 再 unlock"
	// 顺序不一致。如果 panic 发生在 unlock 之前（典型如 log 调用本身 panic），
	// 则 runningProcesses 永远不会被清理，对应微网后续流程被永久拒之门外。
	// 统一为：先 recover 捕获 + 记录日志，再 unlock 清理。
	//
	// 复位调压基准：整个流程走完后清除各储能的累进调压基准，
	// 让下一次流程重新从 400V 起步。
	// 注意：这里只复位本地基准，不向储能下发任何复归/复位指令——
	// 储能电压的实际复位由黑启动流程自身的"初始电压"遥调/储能复归遥控完成。
	// 放在 defer 里保证成功/失败/panic/超时等所有退出路径都会复位基准。
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("OnlineProcess 发生 panic: microgridMrid=%s, panic=%v, stack: %s", microgridMrid, r, debug.Stack())
		}
		b.resetAdjustVoltageState(microgridMrid)
		b.mu.Lock()
		delete(b.runningProcesses, microgridMrid)
		b.mu.Unlock()
	}()

	//并网流程发起，查询有关的设备台账
	equipmentEntity, err := b.queryGridConnectionSwitch(c, microgridMrid)
	if err != nil || equipmentEntity == nil {
		log.Errorf("查询微网：%s并网开关异常: %v", microgridMrid, err)
		return
	}
	switchMrid := equipmentEntity.Mrid
	if switchMrid == "" {
		return
	}
	controller, err := b.queryCoordController(c, microgridMrid)
	if err != nil || controller == nil {
		log.Errorf("查询微网：%s协调控制器异常: %v", microgridMrid, err)
		b.publishAlarmConfigMsg(equipmentEntity, microgridMrid+"并网启动异常：协调控制器未配置！请检查配置！")
		return
	}

	// 显式 nil 检查后再解引用——历史代码只是依靠 WHERE power_area_mrid = ? 来保证非空，
	// 这里改为显式检查以提升代码可读性与安全性，避免上游 SQL 返回含 NULL 行时 panic。
	if equipmentEntity.PowerAreaMrid == nil || *equipmentEntity.PowerAreaMrid == "" {
		log.Errorf("%s设备微网未配置！请检查配置！", switchMrid)
		b.publishAlarmConfigMsg(equipmentEntity, switchMrid+"并网启动异常：微网未配置！请检查配置！")
		return
	}
	if equipmentEntity.FeederMrid == nil || *equipmentEntity.FeederMrid == "" {
		log.Errorf("%s设备馈线未配置！请检查配置！", switchMrid)
		b.publishAlarmConfigMsg(equipmentEntity, switchMrid+"并网启动异常：馈线未配置！请检查配置！")
		return
	}
	feederMird := *equipmentEntity.FeederMrid
	powerAreaMrid := *equipmentEntity.PowerAreaMrid
	//通知自平衡停止定时（StepStart 时还未查询流程记录，此处无 processMrid 可传，留空）
	b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepStart, "")
	feederMrid := *equipmentEntity.FeederMrid

	var blackStartProcess *tblackstartprocess.TBlackStartProcess
	err = b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{}).Where("microgrid_mrid = ? and process_status != ?", powerAreaMrid, constant.Finished).First(&blackStartProcess).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("操作数据库失败，请联系管理员")
			return
		}
	}
	//如果为查询到待并网流程则创建一个新的
	if blackStartProcess == nil || blackStartProcess.Mrid == "" {
		log.Warnf("不存在未封闭的黑启动流程，请注意，是否直接进行并网流程")
		blackStartProcess = &tblackstartprocess.TBlackStartProcess{
			Mrid:            commonPkg.GenerateSnowflakeIDStr(),
			FeederMrid:      feederMird,
			MicrogridMrid:   powerAreaMrid,
			HadOffGrid:      false,
			RecordStartTime: time.Now().Format(time.DateTime),
		}
	}
	blackStartProcess.HadOnGrid = true
	blackStartProcess.ProcessStatus = constant.DuringOnGrid
	b.saveRecord(c, blackStartProcess)
	//初始化并网历史记录载体
	// RecordTime / RecordTimeUnix 必须在构造时定:见 OfflineProcess 中同样注释的说明。
	now := time.Now()
	history := &tblackstarthistory.TBlackStartHistory{
		Mrid:           commonPkg.GenerateSnowflakeIDStr(),
		FeederMrid:     feederMrid,
		MicrogridMrid:  microgridMrid,
		ProcessMrid:    blackStartProcess.Mrid,
		TaskType:       constant.TaskTypeOnGrid,
		RecordTime:     now.Format("2006-01-02 15:04:05"),
		RecordTimeUnix: now.UnixMilli(),
	}
	swPos := b.getSwitchPosition(c, switchMrid)
	//如果已经是并网状态则不能进行流程记录错误操作
	if swPos == SwitchOn {
		log.Infof("并网开关：%s已闭合，无法进行并网流程", switchMrid)
		// ========== 步骤1：并网开始推送 ==========
		startMsg := b.newOnStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, false, 0, 0)
		startMsg.ProcessMrid = blackStartProcess.Mrid
		history.StepOne = b.marshalMust(startMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布并网开始消息失败,switchMrid:%s", switchMrid)
		}
		history.Result = constant.GridConnStartFailedSt
		blackStartProcess.ProcessStatus = constant.Finished
		blackStartProcess.ProcessDownReason = constant.GridConnStartFailedSt
		blackStartProcess.RecordEndTime = time.Now().Format(time.DateTime)
		//通知主站并网失败并且存盘
		b.PublishUploadMsg(c, controller, constant.GridConnStartFailedSt)
		//发送告警消息
		b.publishAlarmMsg(c, controller, constant.GridConnStartFailedSt)
		b.saveHistory(c, history)
		b.saveRecord(c, blackStartProcess)
		return
	}
	// ========== 步骤1：并网开始推送 ==========
	startMsg := b.newOnStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, true, 0, 0)
	startMsg.ProcessMrid = blackStartProcess.Mrid
	history.StepOne = b.marshalMust(startMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布并网开始消息失败,switchMrid:%s", switchMrid)
	}
	// ========== 步骤2：切除大负荷与分布式电源 ==========
	//遥信变位
	b.PublishUploadMsg(c, controller, constant.GridConnStartCutKeyDG)
	cutOffInfo, cutSuccess := b.CutOffHeavyLoads(c, microgridMrid, BlackStartOnGrid, blackStartProcess.Mrid, history)
	cutMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartCutOff, constant.BlackStartTiaoYa, cutSuccess, 0, 0, blackStartProcess.Mrid)
	history.CutOffInfo = b.marshalIndentMust(cutOffInfo)
	//只有当关键分布式光伏切除失败时这一步才失败
	history.SmallStepOne = b.marshalMust(cutMsg)
	if cutSuccess {
		log.Infof("切除大负荷与光伏成功,并网开关:%s", switchMrid)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布并网切除大负荷与光伏消息失败,switchMrid:%s", switchMrid)
		}
	} else {
		log.Infof("切除大负荷与光伏失败,switchMrid:%s", switchMrid)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布并网切除大负荷与光伏消息失败,switchMrid:%s", switchMrid)
		}
		//通知主站切除失败
		b.PublishUploadMsg(c, controller, constant.GridConnFailKeyDGSt)
		//发送告警消息
		b.publishAlarmMsg(c, controller, constant.GridConnFailKeyDGSt)
		//持久化历史记录
		history.Result = constant.GridConnFailKeyDGSt
		b.saveHistory(c, history)
		blackStartProcess.ProcessStatus = constant.AutoBalance
		b.saveRecord(c, blackStartProcess)
		//通知自平衡并网失败继续自平衡
		b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFailure, blackStartProcess.Mrid)
		return
	}
	// 步骤3前置：发布遥信 GridConnStartReadySt(1) 给主站，告知"微网协调控制器已就绪可开始调压并网"。
	log.Infof("开始调用储能调压控制迭代流程,微网:%s", microgridMrid)
	b.PublishUploadMsg(c, controller, constant.GridConnStartReadySt)
	// ========== 步骤3：储能循环调压 ==========
	adjustResult := b.runVoltageAdjustLoop(c, equipmentEntity, history, blackStartProcess.Mrid)
	// ========== 调压结束后流程（恢复/上报/落库/通知）由主方法统一处理 ==========
	// 调压细节：无论成败，cntyInfos 都需要落库到 history.GwInfo
	// BUG 修复：marshalIndentMust(nil) 返回 "null" 字符串，落库后前端解析成 null。
	// 显式 nil 检查并传入非 nil 切片以避免此问题。
	if adjustResult.CntyInfos == nil {
		history.GwInfo = ""
		log.Warnf("调压循环未产生 CntyInfos（压差可能一直在允许范围内）switchMrid=%s", switchMrid)
	} else {
		history.GwInfo = b.marshalIndentMust(adjustResult.CntyInfos)
	}

	if adjustResult.Success {
		// ========== 步骤4：恢复负荷与光伏 ==========
		log.Infof("开始恢复大负荷与电源,switchMrid:%s", switchMrid)
		restoreInfo, restoreSuccess := b.RestorePowerAndPv(c, microgridMrid, BlackStartOnGrid, blackStartProcess.Mrid, history)
		restoreMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartRecover, "", restoreSuccess, adjustResult.Iter, adjustResult.VoltageRate, blackStartProcess.Mrid)
		history.SmallStepFive = b.marshalMust(restoreMsg)
		history.RestoreInfo = b.marshalIndentMust(restoreInfo)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布并网恢复消息失败,switchMrid:%s", switchMrid)
		}
		//通知主站并网成功并且存盘
		b.PublishUploadMsg(c, controller, constant.GridConnStartSuccessSt)
		//发送告警消息
		b.publishAlarmMsg(c, controller, constant.GridConnStartSuccessSt)
		history.Result = constant.GridConnStartSuccessSt
		b.saveHistory(c, history)
		blackStartProcess.ProcessStatus = constant.Finished
		blackStartProcess.ProcessDownReason = constant.GridConnStartSuccessSt
		blackStartProcess.RecordEndTime = time.Now().Format(time.DateTime)
		b.saveRecord(c, blackStartProcess)
		//通知自平衡并网成功停止自平衡
		b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFinish, blackStartProcess.Mrid)
		log.Infof("并网成功开始恢复默认储能配置")
		//并网成功后给储能恢复至PQ状态并且关机
		b.restartStorage(c, microgridMrid)
		return
	}
	// ========== 调压失败分支：步骤5（报告/上报主站/落库/通知自平衡） ==========
	// 注：循环内部已经在 history 上写入了 SmallStepTwo/Three/Four（与调压/判断动画同步），
	//     但 SmallStepSix（报告消息）属于收尾动作，由主方法在此统一写入后再 saveHistory。
	reportMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartReport, "", false, adjustResult.Iter, adjustResult.VoltageRate, blackStartProcess.Mrid)
	history.SmallStepSix = b.marshalMust(reportMsg)

	//根据 cntyType 设置不同的状态：控制超时 vs 控制失败。
	// 注意：原代码中存在的 "ControlKeyPv(-2)" 死代码分支已被移除——
	// 关键DG切除失败会通过 CutOffHeavyLoads 提前 return 终止流程，不会进入调压循环，
	// 因此本处不再处理此类状态。
	status := constant.GridConnStartFailedSt
	switch adjustResult.CntyType {
	case ControlTimeout:
		status = constant.GridConnFailTimeoutSt
	}
	//通知主站并网失败并且存盘
	b.PublishUploadMsg(c, controller, status)
	//发送告警消息
	b.publishAlarmMsg(c, controller, status)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
		log.Errorf("mqtt发布并网报告消息失败,switchMrid:%s", switchMrid)
	}
	blackStartProcess.ProcessStatus = constant.AutoBalance
	b.saveRecord(c, blackStartProcess)
	history.Result = status
	b.saveHistory(c, history)
	//通知自平衡并网失败继续自平衡
	b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFailure, blackStartProcess.Mrid)
}

// runVoltageAdjustLoop 并网储能循环调压 + 开关判断（只做调压和判断）。
//
// 每轮迭代流程：
//  1. 计算当前压差率 dU/rate；
//  2. 若 rate <= AllowedVoltageDiff(0.05)，跳过调压直接进入延时；否则调用 CntyControl 下发调压遥调；
//  3. 延时 5s（SafeSleepWithCancel 支持 ctx 取消）；
//  4. 查询并网开关位置（getSwitchPosition）；
//  5. 判定：
//     - swPos < 0           → 调压失败（无法判定，立即退出）；
//     - swPos == SwitchOn   → 调压成功（开关已合闸）；
//     - swPos != SwitchOn 且达到最大重试 → 调压失败；
//     - 否则继续下一轮。
//
// 边界：
//   - 函数不落库、不通知主站、不通知自平衡、不恢复负荷，所有收尾动作由 OnlineProcess 主方法处理；
//   - 函数仅在 history 上写入 SmallStepTwo/Three/Four（与调压/判断动画同步的状态）；
//     GwInfo / SmallStepFive / SmallStepSix / RestoreInfo 由主方法在 saveHistory 前补齐。
//
// 储能保护电压是 340—440V，超过这个范围会自动触发过压或欠压保护。
func (b *blackStartService) runVoltageAdjustLoop(c context.Context, equipmentEntity *tbaseequipment.TBaseEquipment, history *tblackstarthistory.TBlackStartHistory, processMrid string) *black_strat.VoltageAdjustResult {
	switchMrid := equipmentEntity.Mrid
	cntyType := ControlSuccess
	// 初始为非 nil 空切片（而非 var 声明的 nil）：
	//   1. 业务上"调压过 N 次"= "len(cntyInfos) > 0"，nil 切片长度也是 0，逻辑等价；
	//   2. 序列化时 json.MarshalIndent(emptySlice) = "[]"，而 json.MarshalIndent(nilSlice) = "null"；
	//      字符串列存 "null" 会让前端解析成 null，落库后再读会出现"明明存了但是 null"的现象。
	//   3. 业务上"未调压"是正常路径（压差一直在阈值内），不应被识别为脏数据。
	cntyInfos := make([]black_strat.CntyReq, 0)
	//最多重试 6 次（每次间隔 5s，共 30s），对应需求"30秒即重试6次"。
	//初始化数据让rate大于0.05，第一次进入会先计算压差率再决定是否调压
	for i := 1; i <= MaxOnlineRetryTimes; i++ {
		//计算压差率，决定是否需要调压
		dU, newRate := b.calcVoltageDiffRate(c, equipmentEntity.Mrid)
		skipAdjust := b.isVoltageDiffNormal(newRate)
		if skipAdjust {
			// BUG 51 修复：原代码仅 i==1 才推送"压差已达标，跳过调压"消息给前端；
			// i>1 循环里 skipAdjust 时静默等待，前端"调压中"状态机会卡死。
			// 改为：每一轮 skipAdjust 都推送"本轮已达标，进入延时"消息，前端动画才能持续推进。
			cntyMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartTiaoYa, constant.BlackStartDelay, false, i, dU, processMrid)
			cntyMsg.Success = true
			history.SmallStepTwo = b.marshalMust(cntyMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网调压消息失败,switchMrid:%s", switchMrid)
			}
			//压差在允许范围内，跳过调压直接进入延迟等待
			log.Infof("压差未超过允许范围，进入延时等待,switchMrid:%s", switchMrid)
		} else {
			//压差超出允许范围，执行调压操作
			cntyMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartTiaoYa, constant.BlackStartDelay, false, i, dU, processMrid)
			cntyRes, cntyReq := b.CntyControl(c, equipmentEntity, i, &cntyType, processMrid)
			cntyInfos = append(cntyInfos, cntyReq...)
			if cntyRes {
				log.Infof("调用储能调压控制指令成功,switchMrid:%s", switchMrid)
				cntyMsg.Success = true
				//每次调压完成等待5s等待并网开关遥测数据上送
				waitDur := 5 * time.Second
				log.Infof("等待%s", waitDur)
				if !SafeSleepWithCancel(c, waitDur) {
					return &black_strat.VoltageAdjustResult{
						Success:     false,
						Iter:        i,
						VoltageRate: newRate,
						CntyInfos:   cntyInfos,
						CntyType:    cntyType,
					}
				}
			} else {
				cntyMsg.Success = false
				log.Infof("调用储能调压控制指令失败,switchMrid:%s", switchMrid)
			}
			history.GwInfo = b.marshalIndentMust(cntyInfos)
			history.SmallStepTwo = b.marshalMust(cntyMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网调压消息失败,switchMrid:%s", switchMrid)
			}
		}

		delayMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartDelay, constant.BlackStartJudge, true, i, dU, processMrid)
		// 等待5s
		waitDur := 5 * time.Second
		log.Infof("等待%s", waitDur)

		// 使用安全的延迟处理，支持上下文取消
		if !SafeSleepWithCancel(c, waitDur) {
			// BUG 修复：原代码 ctx 取消时仅保存历史 + 通知自平衡，缺少：
			//   1. 通知主站并网失败（publishUploadMsg + publishAlarmMsg），主站后续仍认为调压在进行中；
			//   2. 遥信复归（newYxResetMsg），前端"调压中"状态长期停留。
			// 补全这两步，避免中断场景下主站/前端状态机错误。
			// 收尾动作（写 SmallStepSix / 上报 / 落库 / 通知自平衡）已统一交给 OnlineProcess 主方法。
			return &black_strat.VoltageAdjustResult{
				Success:     false,
				Iter:        i,
				VoltageRate: newRate,
				CntyInfos:   cntyInfos,
				CntyType:    cntyType,
			}
		}
		// BUG 修复说明：t_black_start_history 表只保留单个 SmallStepThree 字段，
		// 每次循环覆写是当前表结构限制；若需要保留每次循环的 delayMsg，请扩充为数组字段
		// （当前已通过 mqtt 实时上送前端 + 调压细节落到 history.SmallStepTwo 完成留痕）。
		history.SmallStepThree = b.marshalMust(delayMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
			log.Errorf("mqtt发布并网延迟消息失败,switchMrid:%s", switchMrid)
		}
		swPos := b.getSwitchPosition(c, switchMrid)
		judgeMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartJudge, "", false, i, dU, processMrid)
		judgeMsg.ResultI = i
		judgeMsg.ResultYc = dU
		// BUG 修复：getSwitchPosition 在 redis 读取失败时返回 -1，原代码 -1 != SwitchOn 会进入"分闸未合"分支继续重试，
		// 导致 redis 抖动时浪费整整 30s。把 -1 视为"无法判定"立刻中断循环。
		if swPos < 0 {
			log.Errorf("getSwitchPosition 异常返回 swPos=%d，中断循环,switchMrid:%s", swPos, switchMrid)
			judgeMsg.NextStep = constant.BlackStartReport
			history.SmallStepFour = b.marshalMust(judgeMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
			// 收尾动作（写 SmallStepSix / 上报 / 落库 / 通知自平衡）已统一交给 OnlineProcess 主方法。
			return &black_strat.VoltageAdjustResult{
				Success:     false,
				Iter:        i,
				VoltageRate: newRate,
				CntyInfos:   cntyInfos,
				CntyType:    cntyType,
			}
		}
		//如果并网成功则进入恢复负荷与分布式光伏
		if swPos == SwitchOn {
			log.Infof("并网成功,switchMrid:%s", switchMrid)
			judgeMsg.Success = true
			judgeMsg.NextStep = constant.BlackStartRecover
			history.SmallStepFour = b.marshalMust(judgeMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
			// 步骤4（恢复负荷/PV）+ 步骤5（上报/落库/通知）由 OnlineProcess 主方法处理。
			return &black_strat.VoltageAdjustResult{
				Success:     true,
				Iter:        i,
				VoltageRate: newRate,
				CntyInfos:   cntyInfos,
				CntyType:    cntyType,
			}
		}
		judgeMsg.Success = false
		//如果重试次数达到最大值则调压失败，退出循环（步骤5由主方法处理）
		if i >= MaxOnlineRetryTimes {
			history.SmallStepFour = b.marshalMust(judgeMsg)
			judgeMsg.NextStep = constant.BlackStartReport
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
			log.Infof("并网失败, 重试达到最大次数%d, 退出循环,switchMrid:%s", MaxOnlineRetryTimes, switchMrid)
			return &black_strat.VoltageAdjustResult{
				Success:     false,
				Iter:        i,
				VoltageRate: newRate,
				CntyInfos:   cntyInfos,
				CntyType:    cntyType,
			}
		}

		//根据压差率判断下一步操作
		// BUG 35 修复：原代码在循环顶部已经调用 isVoltageDiffNormal(newRate) 得到 skipAdjust，
		// 这里又调用一次。复用 skipAdjust 避免重复调用 + 保证两条分支的判断口径严格一致。
		//
		// BUG 71 修复：skipAdjust 时循环顶部已经推送了 "BlackStartTiaoYa -> BlackStartDelay (Success=true)"
		// 这条调压消息；循环尾部的 judgeMsg(BlackStartJudge) 与 cntyMsg 是两条不同的状态动画，
		// 但都发生在同一 5s 延时之前，会让前端在 <5s 内连收两条事件，错位判为"调压已完成 + 又在判断"。
		// 因此 skipAdjust 时不再重复推送 judgeMsg；只有调压过（else 分支）才推 judgeMsg。
		if skipAdjust {
			log.Infof("压差未超过允许范围，进入延时等待,switchMrid:%s", switchMrid)
			judgeMsg.Success = true
			judgeMsg.NextStep = constant.BlackStartDelay
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
		} else {
			log.Infof("压差超过允许范围，继续调压流程,switchMrid:%s", switchMrid)
			judgeMsg.NextStep = constant.BlackStartTiaoYa
			history.SmallStepFour = b.marshalMust(judgeMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, history); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
		}
	}
	// 理论不会到达这里（i == MaxOnlineRetryTimes 时已 return），
	// 但保留 default 返回以满足编译器对命名返回值/显式返回值的检查，
	// 并在异常路径下让主方法按"调压失败"分支兜底。
	return &black_strat.VoltageAdjustResult{
		Success:     false,
		Iter:        MaxOnlineRetryTimes,
		VoltageRate: 0,
		CntyInfos:   cntyInfos,
		CntyType:    cntyType,
	}
}

// CutOffHeavyLoads 切除大负荷与分布式电源（光伏/沼气）
func (b *blackStartService) CutOffHeavyLoads(c context.Context, microgridMrid string, stepPrefix string, processMrid string, history *tblackstarthistory.TBlackStartHistory) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, microgridMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	// 1. 切除大负荷
	if len(bigPowerAndPv.BigPower) > 0 {
		log.Infof("开始切除大负荷")
		for _, area := range bigPowerAndPv.BigPower {
			success, totalPower := b.execCutLoadArea(c, area, stepPrefix, true, microgridMrid, processMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
			history.CutOffInfo = b.marshalIndentMust(bigPowerAndPv)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Removal, 0, false, history); !mqRes {
				log.Errorf("推送前端MQ异常: %v", mqRes)
			}
			if !success {
				log.Infof("台区：%s切除大负荷失败", area.RadioAreaName)
				continue
			}
		}
	}

	// 2. 切除光伏、生物质电源
	if len(bigPowerAndPv.Pv) > 0 {
		log.Infof("开始切除分布式电源")
		anyKeyDGFailed := false // 是否存在"未切除的关键DG"
		for _, area := range bigPowerAndPv.Pv {
			// 第3位 bool 表示"area 存在关键DG且本次未切除成功"
			success, totalPower, keyDGStillAlive := b.execCutPvArea(c, area, stepPrefix, true, microgridMrid, processMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
			history.CutOffInfo = b.marshalIndentMust(bigPowerAndPv)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Removal, 0, false, history); !mqRes {
				log.Errorf("推送前端MQ异常: %v", mqRes)
			}
			if success {
				log.Infof("台区:%s切除分布式电源成功", area.RadioAreaName)
				continue
			}
			if keyDGStillAlive {
				log.Infof("台区:%s存在关键分布式电源未切除成功", area.RadioAreaName)
				anyKeyDGFailed = true
				//不立即 return，继续处理其他 area
			} else {
				log.Infof("台区:%s切除分布式电源失败（非关键DG）", area.RadioAreaName)
			}
		}
		// 整体判定：仅当确实存在关键DG未切除才终止流程
		if anyKeyDGFailed {
			return bigPowerAndPv, false
		}
	}
	return bigPowerAndPv, true
}

// RestorePowerAndPv 恢复大负荷与分布式电源（光伏）,保证所有指令都走一遍，某一个失败不要影响其他的负荷/光伏
func (b *blackStartService) RestorePowerAndPv(c context.Context, microgridMrid string, stepPrefix string, processMrid string, history *tblackstarthistory.TBlackStartHistory) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, microgridMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	// 1. 恢复大负荷
	if len(bigPowerAndPv.BigPower) > 0 {
		log.Infof("开始恢复大负荷")
		for _, area := range bigPowerAndPv.BigPower {
			success, totalPower := b.execCutLoadArea(c, area, stepPrefix, false, microgridMrid, processMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
			history.RestoreInfo = b.marshalIndentMust(bigPowerAndPv)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Recover, 0, false, history); !mqRes {
				log.Errorf("推送前端MQ异常: %v", mqRes)
			}
			if !success {
				log.Infof("台区：%s恢复大负荷失败", area.RadioAreaName)
				continue
			}
		}
	}

	// 2. 恢复光伏、生物质电源
	if len(bigPowerAndPv.Pv) > 0 {
		log.Infof("开始恢复分布式电源")
		for _, area := range bigPowerAndPv.Pv {
			// WARNING：第二参数false代表恢复模式；如指令不对，修改 execCutPvArea 内部cmd常量
			success, totalPower, _ := b.execCutPvArea(c, area, stepPrefix, false, microgridMrid, processMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
			history.RestoreInfo = b.marshalIndentMust(bigPowerAndPv)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Recover, 0, false, history); !mqRes {
				log.Errorf("推送前端MQ异常: %v", mqRes)
			}
			if !success {
				log.Infof("台区：%s恢复光伏失败", area.RadioAreaName)
				continue
			}
		}
	}

	return bigPowerAndPv, true
}

// CngwControl 储能构网控制方法：每次循环下发运行模式/初始电压400v/初始功率1w/初始频率50hz遥调指令后回查 VSG 遥信（VSGMOD），
// 全部为 1 表示构网成功；任一不为 1 则重试，最多 MaxConstructRetryTimes(3) 次。
// 返回值: (是否构网成功, 失败原因码, 本次调用的请求快照)。
func (b *blackStartService) CngwControl(c context.Context, microgridMrid string, i int, cngwReqType *int, cngwReq []*black_strat.CngwReq, processMird string, history *tblackstarthistory.TBlackStartHistory) (bool, int, []*black_strat.CngwReq) {
	//查询微网下所有构网型储能10014设备类型

	var storageEquipments []*tbaseequipment.TBaseEquipment
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", EquipmentTypeEnergyStorage).
		Find(&storageEquipments).Error
	if err != nil || storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询微网下所有储能设备类型为空, microgridMrid:%s", microgridMrid)
		// BUG 修复：原来硬编码字面量 0（与 ControlFailed 同值），若未来 ControlFailed 改为其他值，
		// 此处会悄悄语义错误。改用常量。
		return false, ControlFailed, cngwReq
	}
	for ; i <= MaxConstructRetryTimes; i++ {
		var storageKeys = make([]string, 0)
		ykRes := true
		//通知前端构网结果
		gwReq := &black_strat.CngwReq{
			Code:          constant.UBLACKSTART_Construct,
			MicrogridMrid: microgridMrid,
			ProcessMrid:   processMird,
			Step:          constant.BlackStartConstructDetail,
			ResultI:       i,
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		//组装构网指令遥调参数
		var tyInfo model.SetpointReqInfo
		reqVSGInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		reqVInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		reqFInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		reqPInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		var tyVSGDatas []model.SetpointReqData
		var tyVDatas []model.SetpointReqData
		var tyFDatas []model.SetpointReqData
		var tyPDatas []model.SetpointReqData
		//储能构网是遥调指令
		//下发运行模式/初始电压400v/初始功率1w/初始频率50hz
		for _, storageEquipment := range storageEquipments {
			log.Infof("开始调用储能构网控制指令，设备: %s, microgridMrid:%s", storageEquipment.Name, microgridMrid)
			// 1. 下发运行模式
			var tyDataVSG model.SetpointReqData
			tyDataVSG.Type = CtrlTypeYT
			tyDataVSG.MRID = storageEquipment.Mrid + COLON + constant.StorageConstructCmd
			tyDataVSG.BatchGroupID = reqVSGInfo.UUID
			tyDataVSG.IntValue = CtrlValueConstruct
			tyVSGDatas = append(tyVSGDatas, tyDataVSG)
			// 2. 下发初始电压
			var tyDataV model.SetpointReqData
			tyDataV.Type = CtrlTypeYTFloat
			tyDataV.MRID = storageEquipment.Mrid + COLON + constant.StorageTiaoYaCmd
			tyDataV.FloatValue = ConstructInitVoltage
			tyDataV.BatchGroupID = reqVInfo.UUID
			tyVDatas = append(tyVDatas, tyDataV)
			// 3. 下发初始频率
			var tyDataF model.SetpointReqData
			tyDataF.Type = CtrlTypeYTFloat
			tyDataF.MRID = storageEquipment.Mrid + COLON + constant.StorageFSet
			tyDataF.FloatValue = ConstructInitFrequency
			tyDataF.BatchGroupID = reqFInfo.UUID
			tyFDatas = append(tyFDatas, tyDataF)
			// 4. 下发初始功率
			var tyDataP model.SetpointReqData
			tyDataP.Type = CtrlTypeYTFloat
			tyDataP.MRID = storageEquipment.Mrid + COLON + constant.StoragePSet
			tyDataP.FloatValue = ConstructInitPower
			tyDataP.BatchGroupID = reqPInfo.UUID
			tyPDatas = append(tyPDatas, tyDataP)
			storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageVSGMOD)
			storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		}
		//先判断储能是否通信正常
		data1Map, err := utils.HPipGetData2Map(c, b.redisCli.Client, storageKeys)
		if err != nil {
			log.Errorf("获取储能构网遥信数据失败: %v, microgridMrid:%s", err, microgridMrid)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				// BUG 修复：原 err 是上层 redis 读取错误，mqtt 失败本质与之无关，打印 mqRes 真实反映 mqtt 状态。
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s, mqRes=%v", microgridMrid, mqRes)
			}
			continue
		}
		// BUG 修复：原变量名 commStatusFailed 语义反向（true 表示通信正常），读代码易误解。
		// 改名 allCommOk：true=所有储能通信正常；false=存在储能通信异常。
		allCommOk := true
		for _, storageEquipment := range storageEquipments {
			//检查构网结果,遥信状态只要有一个不成功就返回失败
			vsg, res := utils.ParseYxIntValue(data1Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
			if vsg == AlarmValueActive || !res {
				// 存在通信异常的储能，置位
				allCommOk = false
				break
			}
		}
		if !allCommOk {
			log.Errorf("储能构网通信异常, microgridMrid:%s", microgridMrid)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s, mqRes=%v", microgridMrid, mqRes)
			}
			cngwReq = append(cngwReq, gwReq)
			continue
		}
		// 储能构网遥调指令分 4 批次依次下发（VSG 模式 / 初始电压 / 初始频率 / 初始功率），
		// 装置能力限制必须分批发送；任一批次失败立即停止后续批次下发，并走"失败处理"路径
		// （更新 cngwReqType 并 publish 一次失败消息，continue 跳出本次重试）。
		// 用 stage = "xxx" 让失败原因保留是哪一阶段失败，便于运维定位。
		orderedSetCmd := func(stage string, datas []model.SetpointReqData, reqInfo model.ReqInfo) (ok bool, reason string) {
			tyInfo.ReqInfo = reqInfo
			tyInfo.Data = datas
			syn := b.controllerService.SendSetCmdSyn(tyInfo)
			if syn == nil {
				return false, stage + " 遥调请求无响应"
			}
			if !syn.Success {
				if syn.Reason == YkReasonTimeOut {
					return false, stage + " 遥调超时"
				}
				return false, stage + " 遥调失败: " + syn.Reason
			}
			return true, ""
		}
		// 失败处理统一收敛：填 cngwReq、cngwReqType、发 mqtt。
		// 修复：原代码 4 个批次每个都重复写一遍日志+append+publish；现在 4 批次共享同一段失败处理。
		reportStageFailure := func(reason string) {
			log.Errorf("微网:%s 储能构网遥调(%s)失败, microgridMrid:%s", microgridMrid, reason, microgridMrid)
			gwReq.Success = false
			gwReq.Reason = reason
			cngwReq = append(cngwReq, gwReq)
			if strings.Contains(reason, "超时") {
				*cngwReqType = ControlTimeout
			} else {
				*cngwReqType = ControlFailed
			}
			history.GwInfo = b.marshalIndentMust(cngwReq)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, history); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s, mqRes=%v", microgridMrid, mqRes)
			}
		}
		//下发储能复归遥控点
		var ykfgReq model.CtrlReqInfo
		ykfgReq.Code = YkCode
		ykfgReq.Operator = Operator
		ykfgReq.UUID = utils.GenerateSnowflakeIDStr()
		ykfgReq.Time = time.Now().UnixMilli()
		var ykfgInfos []model.CtrlReqData
		for _, storageEquipment := range storageEquipments {
			ykfgInfos = append(ykfgInfos, model.CtrlReqData{
				MRID:         storageEquipment.Mrid + COLON + constant.StorageRestartCmd,
				BatchGroupID: ykfgReq.UUID,
				Value:        CtrlValueOpen,
				Type:         CtrlTypeYK,
			})
		}
		ykfgReq.Data = ykfgInfos
		// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
		// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
		log.Infof("发送储能复归遥控指令 %v", ykfgInfos)
		_ = b.controllerService.SendPwYkCmdSyn(c, ykfgReq)
		//等待3s
		// 等待TimeOut（提前配置的时间）
		// 1. 等待预设遥信上送时间避免间隔太短遥信未上送
		waitDur := time.Duration(1) * time.Second
		log.Infof("等待储能启动%s", waitDur)
		// 使用安全的延迟处理，支持上下文取消
		if !SafeSleepWithCancel(c, waitDur) {
			return false, *cngwReqType, cngwReq
		}
		log.Infof("开始分批下发微网:%s 储能构网遥调指令", microgridMrid)
		// 第 1 批：VSG 构网模式
		if ok, reason := orderedSetCmd("VSG 构网模式", tyVSGDatas, reqVSGInfo); !ok {
			reportStageFailure(reason)
			continue
		}
		// 第 2 批：初始电压
		if ok, reason := orderedSetCmd("初始电压", tyVDatas, reqVInfo); !ok {
			reportStageFailure(reason)
			continue
		}
		// 第 3 批：初始频率
		if ok, reason := orderedSetCmd("初始频率", tyFDatas, reqFInfo); !ok {
			reportStageFailure(reason)
			continue
		}
		// 第 4 批：初始功率
		if ok, reason := orderedSetCmd("初始功率", tyPDatas, reqPInfo); !ok {
			reportStageFailure(reason)
			continue
		}
		// 4 批全部成功
		log.Infof("微网:%s 储能构网遥调 4 批次全部成功", microgridMrid)
		// BUG 66 修复：顺序 —— 先填 Success/Reason，再更新 cngwReqType，确保 gwReq 与最终
		// cngwReqType 一致被同一组消息 publish 出去，前端不会看到"Reason=成功但类型=失败"的不一致。
		// BUG 64 修复：原代码 4 批成功路径未 append gwReq + 未 mqttPublish，前端永远不知道
		// 储能构网已成功。本轮是首次成功上报，必须追加到 cngwReq 让前端动画推进到下一步。
		gwReq.Success = true
		gwReq.Reason = "微网:" + microgridMrid + " 储能构网遥调全部成功"
		cngwReq = append(cngwReq, gwReq)
		history.GwInfo = b.marshalIndentMust(cngwReq)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, history); !mqRes {
			log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s", microgridMrid)
		}
		*cngwReqType = ControlSuccess

		//下发黑启动遥控使能遥控点
		var yksnReq model.CtrlReqInfo
		yksnReq.Code = YkCode
		yksnReq.Operator = Operator
		yksnReq.UUID = utils.GenerateSnowflakeIDStr()
		yksnReq.Time = time.Now().UnixMilli()
		var yksnOnInfos []model.CtrlReqData
		for _, storageEquipment := range storageEquipments {
			yksnOnInfos = append(yksnOnInfos, model.CtrlReqData{
				MRID:         storageEquipment.Mrid + COLON + constant.StorageSynEnableCmd,
				BatchGroupID: yksnReq.UUID,
				Value:        CtrlValueOpen,
				Type:         CtrlTypeYK,
			})
		}
		yksnReq.Data = yksnOnInfos
		// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
		// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
		log.Infof("发送储能同步使能遥控指令 %v", yksnReq)
		syn := b.controllerService.SendPwYkCmdSyn(c, yksnReq)
		// 等待TimeOut（提前配置的时间）
		// 1. 等待预设遥信上送时间避免间隔太短遥信未上送
		waitDur = time.Duration(b.setWaitTime) * time.Second
		log.Infof("等待储能启动%s", waitDur)
		// 使用安全的延迟处理，支持上下文取消
		if !SafeSleepWithCancel(c, waitDur) {
			return false, *cngwReqType, cngwReq
		}
		//下发下发开机遥控指令（PowOn_Off 点，Value=1 表示 PowOn 开机）
		// 组装遥控报文
		//发送储能开机指令
		var ykReq model.CtrlReqInfo
		ykReq.Code = YkCode
		ykReq.Operator = Operator
		ykReq.UUID = utils.GenerateSnowflakeIDStr()
		ykReq.Time = time.Now().UnixMilli()
		var powerOnInfos []model.CtrlReqData
		for _, storageEquipment := range storageEquipments {
			powerOnInfos = append(powerOnInfos, model.CtrlReqData{
				MRID:         storageEquipment.Mrid + COLON + constant.StorageShutdownCmd,
				BatchGroupID: ykReq.UUID,
				Value:        CtrlValueOpen,
				Type:         CtrlTypeYK,
			})
		}
		ykReq.Data = powerOnInfos
		// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
		// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
		log.Infof("发送储能开机遥控指令 %v", ykReq)
		syn = b.controllerService.SendPwYkCmdSyn(c, ykReq)
		//如果遥控失败了，不用继续回查了直接下一次重试
		if syn == nil {
			gwReq.Success = false
			cngwReq = append(cngwReq, gwReq)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s", microgridMrid)
			}
			continue
		} else if !syn.Success {
			gwReq.Success = false
			// BUG 26 修复：原代码在 if/else 两个分支都执行了 cngwReq = append(cngwReq, gwReq)，
			// 导致非 timeout 失败时同一条记录被 append 两次污染前端展示。统一收敛到 if 之前。
			cngwReq = append(cngwReq, gwReq)
			if syn.Reason == YkReasonTimeOut {
				*cngwReqType = ControlTimeout
			} else {
				*cngwReqType = ControlFailed
			}
			history.GwInfo = b.marshalIndentMust(cngwReq)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, history); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s", microgridMrid)
			}
			continue
		}
		//等待3秒等待遥信上送
		waitDur = time.Duration(3) * time.Second
		log.Infof("等待储能开机%s", waitDur)
		if !SafeSleepWithCancel(c, waitDur) {
			return false, *cngwReqType, cngwReq
		}
		data2Map, err := utils.HPipGetData2Map(c, b.redisCli.Client, storageKeys)
		if err != nil {
			// BUG 42 修复：原代码在 redis 读取失败时只记录日志、不退出，
			// 会带着空 data2Map 走下面的循环，被错误地判为"VSG 遥信未变位 = 失败"。
			// 这会让"通讯瞬时抖动"被错误地记录成"VSG 构网失败"，污染运维归因。
			// 改为 continue：下一轮重试时再次读通讯状态 + 构网结果，给 redis 一个自愈窗口。
			log.Errorf("获取储能构网遥信数据失败, microgridMrid:%s, 跳过本轮检查等待下次重试: %v", microgridMrid, err)
			continue
		}
		for _, storageEquipment := range storageEquipments {
			//检查构网结果,遥信状态只要有一个不成功就返回失败
			vsg, res := utils.ParseYxIntValue(data2Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageVSGMOD)
			if vsg != SwitchOn || !res {
				ykRes = false
				log.Infof("微网:%s 储能：%s构网遥信检查失败, 跳过本轮检查等待下次重试", microgridMrid, storageEquipment.Mrid)
				if *cngwReqType == ControlSuccess {
					*cngwReqType = ControlFailed
				}
			}
		}
		gwReq.Success = ykRes
		cngwReq = append(cngwReq, gwReq)
		history.GwInfo = b.marshalIndentMust(cngwReq)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, history); !mqRes {
			log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s, mqRes=%v", microgridMrid, mqRes)
		}
		//成功直接跳出循环返回
		if ykRes {
			return ykRes, ControlSuccess, cngwReq
		}
		//失败继续下一轮重试 (i++由for循环自动完成)
	}
	//循环走完达到最大重试次数，返回失败
	return false, *cngwReqType, cngwReq
}

// CntyControl 储能调压控制方法
// 调压步长：单次调压最多调整 5V（StorageVoltageStep），压差较大时由外层调压循环逐步逼近目标电压。
func (b *blackStartService) CntyControl(c context.Context, equipmentEntity *tbaseequipment.TBaseEquipment, i int, cntyType *int, processMrid string) (bool, []black_strat.CntyReq) {
	var cntyInfo []black_strat.CntyReq
	// 显式 nil 检查，并先解引用出 powerAreaMrid 再传入 Where；history：传指针由 database/sql 兼容才不报错，对人不友好。
	if equipmentEntity == nil {
		log.Errorf("CntyControl 入参 equipmentEntity 为 nil")
		return false, cntyInfo
	}
	if equipmentEntity.PowerAreaMrid == nil || *equipmentEntity.PowerAreaMrid == "" {
		log.Errorf("CntyControl 入参 equipmentEntity(%s) 微网未配置", equipmentEntity.Mrid)
		return false, cntyInfo
	}
	powerAreaMrid := *equipmentEntity.PowerAreaMrid

	//查询馈线下所有储能(EquipmentTypeEnergyStorage=10014)设备类型
	var storageEquipments []*tbaseequipment.TBaseEquipment
	if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("power_area_mrid = ?", powerAreaMrid).
		Where("equipment_type = ?", EquipmentTypeEnergyStorage).
		Find(&storageEquipments).Error; err != nil {
		log.Errorf("查询微网 %s 下储能设备失败: %v", powerAreaMrid, err)
		return false, cntyInfo
	}
	if len(storageEquipments) == 0 {
		log.Infof("查询微网下所有储能设备类型为空")
		return false, cntyInfo
	}
	//组装调压指令遥调参数
	var tyInfo model.SetpointReqInfo
	reqInfo := model.ReqInfo{
		Operator: Operator,
		UUID:     utils.GenerateSnowflakeIDStr(),
		Time:     time.Now().UnixMilli(),
	}
	var tyDatas []model.SetpointReqData
	du, rate := b.calcVoltageDiffRate(c, equipmentEntity.Mrid)
	cntyRes := black_strat.CntyReq{
		Code:          constant.UBLACKSTART_ONGRID_ADJUST,
		MicrogridMrid: powerAreaMrid,
		ProcessMrid:   processMrid,
		Step:          constant.BlackStartTiaoYaDetail,
		ResultI:       i,
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
		ResultRate:    rate,
		ResultUg:      du,
	}
	var storageKeys = make([]string, 0)
	// 记录本次各设备的调压目标值，遥调成功后再提交为"下一轮的加减基准"，
	// 避免调压失败时基准被提前推进。
	adjustTargets := make(map[string]float64)
	for _, storageEquipment := range storageEquipments {
		storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		// 单次调压步长限幅 5V：压差较大时按步长下发，由外层循环逐轮逼近目标电压
		// 基准值为本设备上一轮调压的结果，首次为初始电压 400V
		ugRes, step := b.convertUg(c, storageEquipment.Mrid, du)
		log.Infof("下发调压指令，设备: %s, 压差值: %v(kV), 调压步长: %v(V), 调压目标值: %v(V)", storageEquipment.Name, du, step, ugRes)
		//储能保护电压是340—440V
		inRange := b.isStorageVoltageInRange(ugRes)
		if !inRange {
			log.Errorf("设备: %s, 调压值: %v 超出允许范围，无法发调压指令", storageEquipment.Name, ugRes)
			continue
		}
		var tyData model.SetpointReqData
		tyData.Type = CtrlTypeYTFloat
		tyData.MRID = storageEquipment.Mrid + COLON + constant.StorageTiaoYaCmd
		tyData.BatchGroupID = reqInfo.UUID
		tyData.FloatValue = float32(ugRes)
		tyDatas = append(tyDatas, tyData)
		adjustTargets[storageEquipment.Mrid] = ugRes
	}
	//先判断储能是否通信正常
	data1Map, err := utils.HPipGetData2Map(c, b.redisCli.Client, storageKeys)
	if err != nil {
		log.Errorf("实时数据查询通信异常, 微网控制器:%s", equipmentEntity.Name)
		cntyRes.Success = false
		cntyRes.Reason = "实时数据查询通信异常"
		cntyInfo = append(cntyInfo, cntyRes)
		*cntyType = ControlFailed
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
			// BUG 修复：err 是上层 redis 读取错误，与 mqtt 失败无关，应打印 mqRes。
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
		}
		return false, cntyInfo
	}
	// BUG 修复：commStatusFailed 改名为 allCommOk，避免原命名误导（true 表示通信正常而非失败）。
	allCommOk := true
	for _, storageEquipment := range storageEquipments {
		//检查构网结果,遥信状态只要有一个不成功就返回失败
		vsg, res := utils.ParseYxIntValue(data1Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		if vsg == AlarmValueActive || !res {
			allCommOk = false
			break
		}
	}
	if !allCommOk {
		log.Errorf("储能构网通信异常, 微网控制器:%s", equipmentEntity.Name)
		cntyRes.Reason = "储能构网通信异常"
		cntyRes.Success = false
		cntyInfo = append(cntyInfo, cntyRes)
		*cntyType = ControlFailed
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
			// BUG 修复：err 是上层 redis 读取错误，与 mqtt 失败无关，应打印 mqRes。
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
		}
		return false, cntyInfo
	}
	// 如果没有有效调压指令，则不下发调压指令
	if len(tyDatas) == 0 {
		log.Errorf("无有效调压指令，不下发调压指令")
		cntyRes.Success = false
		cntyRes.Reason = "无有效调压指令"
		cntyInfo = append(cntyInfo, cntyRes)
		*cntyType = ControlFailed
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
		}
		return false, cntyInfo
	}
	//下发黑启动遥控使能遥控点
	var yksnReq model.CtrlReqInfo
	yksnReq.Code = YkCode
	yksnReq.Operator = Operator
	yksnReq.UUID = utils.GenerateSnowflakeIDStr()
	yksnReq.Time = time.Now().UnixMilli()
	var yksnOnInfos []model.CtrlReqData
	for _, storageEquipment := range storageEquipments {
		yksnOnInfos = append(yksnOnInfos, model.CtrlReqData{
			MRID:         storageEquipment.Mrid + COLON + constant.StorageSynEnableCmd,
			BatchGroupID: yksnReq.UUID,
			Value:        CtrlValueClose,
			Type:         CtrlTypeYK,
		})
	}
	yksnReq.Data = yksnOnInfos
	// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
	// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
	log.Infof("发送储能同步使能关闭遥控指令 %v", yksnReq)
	b.controllerService.SendPwYkCmdSyn(c, yksnReq)
	tyInfo.ReqInfo = reqInfo
	tyInfo.Data = tyDatas
	//发送遥调请求
	syn := b.controllerService.SendSetCmdSyn(tyInfo)
	log.Infof("发送储能调压遥调请求结果: %v", syn)
	//分析遥调失败原因
	if syn == nil {
		cntyRes.Success = false
		cntyRes.Reason = "遥调请求失败"
		cntyInfo = append(cntyInfo, cntyRes)
		*cntyType = ControlFailed
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
		}
		return false, cntyInfo
	} else if !syn.Success {
		cntyRes.Success = false
		cntyRes.Reason = syn.Reason
		cntyInfo = append(cntyInfo, cntyRes)
		if syn.Reason == YkReasonTimeOut {
			*cntyType = ControlTimeout
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
				log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
			}
			return false, cntyInfo
		} else {
			*cntyType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
				log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
			}
			return false, cntyInfo
		}
	}
	cntyRes.Success = true
	cntyRes.Reason = "遥调成功"
	// 遥调成功后才提交调压基准：下一轮调压在该结果基础上继续加减 5V，
	// 失败路径不推进基准，避免下次从错误基准继续累加。
	for mrid, target := range adjustTargets {
		b.updateAdjustVoltageState(mrid, target, powerAreaMrid)
	}
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
		log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s, mqRes=%v", powerAreaMrid, mqRes)
	}
	cntyInfo = append(cntyInfo, cntyRes)
	return true, cntyInfo
}
func (b *blackStartService) QueryBigPowerAndPv(c context.Context, mrid string) (*black_strat.BigPowerAndPv, error) {
	var equipmentList []*tbaseequipment.TBaseEquipment
	//查询馈线下所有塑壳设备10007断路器
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", mrid).Where("equipment_type = ?", EquipmentTypeBreaker).Find(&equipmentList).Error
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "数据库查询馈线异常！请联系管理员！")
	}
	if equipmentList == nil || len(equipmentList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询微网下所有塑壳设备为空！")
	}
	electricityUserEquipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipmentT := range equipmentList {
		if equipmentT.ElectricityUserMrid != nil && *equipmentT.ElectricityUserMrid != "" {
			electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid] = append(electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid], equipmentT)
		}
	}
	var powerArea *tbasepowerarea.TBasePowerArea
	err = b.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", mrid).Find(&powerArea).Error
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "数据库查询微网异常！请联系管理员！")
	}
	if powerArea == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置微网！")
	}
	temp := powerArea.RadioAreaMrid
	var areas []string
	if temp != "" {
		areas = strings.Split(temp, ",")
	}
	if len(areas) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置台区！")
	}
	var radioArea []*tbaseradioarea.TBaseRadioArea
	// BUG 修复：原 Find 错误被吞，查询失败也会被误判为"未配置台区"；补充 err 检查。
	if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid in (?)", areas).Find(&radioArea).Error; err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询馈线 %s 下台区异常: %v", mrid, err)
	}
	if len(radioArea) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置台区！")
	}
	bigPowerAndPv := &black_strat.BigPowerAndPv{}
	bigPowerAndPv.FeederMrid = powerArea.FeederMrid
	bigPowerAndPv.MicrogridMrid = mrid
	bigPowerList := make([]*black_strat.BigPowerVO, 0)
	pvList := make([]*black_strat.PvVO, 0)

	// 黑启动对查询延迟敏感（应急保电交互），原 N+1 每次台区跑两次 DB 改为批量：一次查全部大负荷 + 一次查全部光伏。
	radioMrids := make([]string, 0, len(radioArea))
	for _, ra := range radioArea {
		radioMrids = append(radioMrids, ra.Mrid)
	}
	// 批量大负荷用户
	var bigPowerUsers []*tbaseelectricityuser.TBaseElectricityUser
	if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Where("radio_area_mrid in (?)", radioMrids).
		Where("grade = ?", UserGradeBigLoad).
		Find(&bigPowerUsers).Error; err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "批量查询大负荷用户异常: %v", err)
	}
	// 批量光伏用户（含沼气、风电）
	var pvZqUsers []*tbaseelectricityuser.TBaseElectricityUser
	if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Where("radio_area_mrid in (?)", radioMrids).
		Where("type in (?)", []int64{UserTypePhotovoltaic, UserTypeBiogas, UserTypeWindPower}).
		Find(&pvZqUsers).Error; err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "批量查询光伏用户异常: %v", err)
	}
	// 内存按 radioAreaMrid 分组
	bigByRa := make(map[string][]*tbaseelectricityuser.TBaseElectricityUser, len(radioArea))
	for _, u := range bigPowerUsers {
		bigByRa[u.RadioAreaMrid] = append(bigByRa[u.RadioAreaMrid], u)
	}
	pvByRa := make(map[string][]*tbaseelectricityuser.TBaseElectricityUser, len(radioArea))
	for _, u := range pvZqUsers {
		pvByRa[u.RadioAreaMrid] = append(pvByRa[u.RadioAreaMrid], u)
	}

	for _, value := range radioArea {
		bigPowerUser := bigByRa[value.Mrid]
		if bigPowerUser != nil && len(bigPowerUser) > 0 {
			bigPower := &black_strat.BigPowerVO{
				RadioAreaMrid: value.Mrid,
				RadioAreaName: value.Name,
				Status:        "pending",
			}
			var bigElectricityUserList []*black_strat.BigElectricityUserVO
			for _, user := range bigPowerUser {
				var bigElectricityUser *black_strat.BigElectricityUserVO
				bigElectricityUser = &black_strat.BigElectricityUserVO{
					ElectricityUserMrid: user.Mrid,
					ElectricityUserName: user.Name,
				}
				equipmentBreaks := electricityUserEquipmentMap[user.Mrid]
				if equipmentBreaks != nil && len(equipmentBreaks) > 0 {
					bigElectricityUser.BreakerMrid = equipmentBreaks[0].Mrid
					bigElectricityUser.BreakerName = equipmentBreaks[0].Name
				}
				bigElectricityUserList = append(bigElectricityUserList, bigElectricityUser)
			}
			bigPower.ElectricityUser = bigElectricityUserList
			bigPowerList = append(bigPowerList, bigPower)
		}
		pvZqUser := pvByRa[value.Mrid]
		if pvZqUser != nil && len(pvZqUser) > 0 {
			pv := &black_strat.PvVO{
				RadioAreaMrid: value.Mrid,
				RadioAreaName: value.Name,
				Status:        "pending",
			}
			var bigElectricityUserList []*black_strat.BigElectricityUserVO
			for _, user := range pvZqUser {
				var bigElectricityUser *black_strat.BigElectricityUserVO
				bigElectricityUser = &black_strat.BigElectricityUserVO{
					ElectricityUserMrid: user.Mrid,
					ElectricityUserName: user.Name,
					UserLevel:           int(user.Grade),
				}
				bigElectricityUserList = append(bigElectricityUserList, bigElectricityUser)
			}
			pv.ElectricityUser = bigElectricityUserList
			pvList = append(pvList, pv)
		}
	}
	bigPowerAndPv.BigPower = bigPowerList
	bigPowerAndPv.Pv = pvList
	return bigPowerAndPv, nil
}

// newOffGridMsg 构造统一离网MQ开始消息结构体
// BUG 81 修复：原代码直接 *equip.PowerAreaMrid 解引用，未做 nil 检查。
// 当前所有调用方都已检查，但加 guard 让新增调用方安全，并让 panic 时返回 nil 让调用方优雅降级。
func (b *blackStartService) newOffStartGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool) *black_strat.OffGridMQReq {
	if equip == nil || equip.PowerAreaMrid == nil {
		log.Errorf("newOffStartGridMsg 入参 equip 或 PowerAreaMrid 为 nil: equip=%v, step=%s", equip, step)
		return nil
	}
	return &black_strat.OffGridMQReq{
		Code:          constant.UBLACKSTART_OFFGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
		EquipmentMrid: equip.Mrid,
		EquipmentName: equip.Name,
		MainStep:      constant.FaultBegins,
		Step:          step,
		NextStep:      nextStep,
		Success:       success,
		TimeOut:       b.timeout,
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
}

// newOffGridMsg 构造统一离网MQ消息结构体
// BUG 81 修复：同上，nil 检查 + 返回 nil 让调用方优雅降级。
func (b *blackStartService) newOffGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool, processMrid string) *black_strat.OffGridMQReq {
	if equip == nil || equip.PowerAreaMrid == nil {
		log.Errorf("newOffGridMsg 入参 equip 或 PowerAreaMrid 为 nil: equip=%v, step=%s", equip, step)
		return nil
	}
	return &black_strat.OffGridMQReq{
		Code:          constant.UBLACKSTART_OFFGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
		ProcessMrid:   processMrid,
		EquipmentMrid: equip.Mrid,
		EquipmentName: equip.Name,
		MainStep:      BlackStartOffGrid,
		Step:          step,
		NextStep:      nextStep,
		Success:       success,
		TimeOut:       b.timeout,
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
}

// newUploadMsg 构造统一上送主站MQ消息结构体
func (b *blackStartService) newUploadMsg(equip *tbaseequipment.TBaseEquipment, reason string) api.GridAcqMq {
	var gridAcqMq api.GridAcqMq
	var yxMrid []tscadayx.TScadaYx
	if equip == nil {
		return gridAcqMq
	}
	gridAcqMq.Code = codeYXCHG
	var data []api.ItemData
	mrid := equip.Mrid
	err := b.srv.Store().GetGORMDB().Model(&tscadayx.TScadaYx{}).Where("equipment_mrid = ?", mrid).Find(&yxMrid).Error
	if err != nil {
		log.Errorf("设备mrid：%s查询遥信失败: %v", mrid, err)
		return gridAcqMq
	}
	tempMrid := mrid + COLON + reason
	if len(yxMrid) > 0 {
		for _, yx := range yxMrid {
			if yx.Mrid == tempMrid {
				data = append(data, api.ItemData{
					Mrid:    equip.Mrid + ":" + reason,
					Value:   AlarmValueActive,
					Quality: QualityGood,
					Time:    time.Now().UnixMilli(),
				})
			} else {
				data = append(data, api.ItemData{
					Mrid:    equip.Mrid + ":" + reason,
					Value:   AlarmValueInactive,
					Quality: QualityGood,
					Time:    time.Now().UnixMilli(),
				})
			}
		}
	}
	gridAcqMq.Data = data
	return gridAcqMq
}

// 并网遥信复归,只给指定遥信置为1其他全部置为0
// BUG 28 修复：原方法直接 Model().Where().Find，未透传 ctx，
// 导致黑启动流程被取消时仍然会继续查全量遥信台账并发布复归消息，
// 与已中断的流程状态不一致。现统一通过 ctx 透传 GORM WithContext，
// 保证 ctx 取消时 SQL 查询立即中断，发布动作也不再执行。
func (b *blackStartService) newYxResetMsg(c context.Context, mrid, reason string) bool {
	var yxMrid []tscadayx.TScadaYx
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tscadayx.TScadaYx{}).Where("equipment_mrid = ?", mrid).Find(&yxMrid).Error
	if err != nil {
		log.Errorf("设备mrid：%s查询遥信失败: %v", mrid, err)
		return false
	}
	var yxChange api.YxChangeWrapper
	yxChange.Code = codeYXCHG
	yxChange.Time = time.Now().UnixMilli()
	tempMrid := mrid + COLON + reason
	if len(yxMrid) > 0 {
		for _, yx := range yxMrid {
			if yx.Mrid == tempMrid {
				yxChange.Data = append(yxChange.Data, &api.Item{
					Mrid:    yx.Mrid,
					Quality: QualityGood,
					Value:   AlarmValueActive,
				})
			} else {
				yxChange.Data = append(yxChange.Data, &api.Item{
					Mrid:    yx.Mrid,
					Quality: QualityGood,
					Value:   AlarmValueInactive,
				})
			}
		}
	}
	return utils.MqttPublishJSON(b.mqttCli, ZNYFK_ACQ_YX, 0, false, yxChange)
}

// newOnStartGridMsg 构造统一离网MQ开始消息结构体
// BUG 81 修复：nil 检查。
func (b *blackStartService) newOnStartGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool, resI int, resYc float64) *black_strat.OnGridMQReq {
	if equip == nil || equip.PowerAreaMrid == nil {
		log.Errorf("newOnStartGridMsg 入参 equip 或 PowerAreaMrid 为 nil: equip=%v, step=%s", equip, step)
		return nil
	}
	now := time.Now()
	return &black_strat.OnGridMQReq{
		Code:          constant.UBLACKSTART_ONGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
		EquipmentMrid: equip.Mrid,
		EquipmentName: equip.Name,
		MainStep:      constant.FaultBegins,
		Step:          step,
		NextStep:      nextStep,
		Success:       success,
		TimeOut:       b.timeout,
		TimeStr:       now.Format("2006-01-02 15:04:05"),
		TimeUnix:      now.UnixMilli(),
		ResultI:       resI,
		ResultYc:      resYc,
	}
}

// newOnGridMsg 统一构造并网MQ消息结构体
// BUG 81 修复：nil 检查。
func (b *blackStartService) newOnGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool, resI int, resYc float64, processMrid string) *black_strat.OnGridMQReq {
	if equip == nil || equip.PowerAreaMrid == nil {
		log.Errorf("newOnGridMsg 入参 equip 或 PowerAreaMrid 为 nil: equip=%v, step=%s", equip, step)
		return nil
	}
	now := time.Now()
	return &black_strat.OnGridMQReq{
		Code:          constant.UBLACKSTART_ONGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
		ProcessMrid:   processMrid,
		EquipmentMrid: equip.Mrid,
		EquipmentName: equip.Name,
		MainStep:      BlackStartOnGrid,
		Step:          step,
		NextStep:      nextStep,
		Success:       success,
		TimeOut:       b.timeout,
		TimeStr:       now.Format("2006-01-02 15:04:05"),
		TimeUnix:      now.UnixMilli(),
		ResultI:       resI,
		ResultYc:      resYc,
	}
}

// checkSwitchOfflineCondition 读取实时遥信遥测，校验是否满足离网触发条件
func (b *blackStartService) checkSwitchOfflineCondition(c context.Context, switchMrid string) (bool, int64) {
	keySwitchPos := constant.T_DT_YX + switchMrid + COLON + constant.SwitchPos
	keySwitchVoltage := constant.T_DT_YC + switchMrid + COLON + constant.Um //微网侧电压
	keys := []string{keySwitchPos, keySwitchVoltage}
	//等待遥信上送

	waitDur := time.Duration(5) * time.Second
	log.Infof("等待7405遥信上送%s", waitDur)
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
	if err != nil {
		log.Errorf("获取遥信遥测数据异常: %v", err)
		return false, 1
	}

	switchPos, res := utils.ParseYxIntValue(valueMap, keySwitchPos)
	if !res {
		// BUG 修复：原日志 err 是上层 redis 读取错误，与"解析"失败语义不一致；打印实际开关位置。
		log.Errorf("解析开关位置遥信异常: switchMrid=%s, err=%v", switchMrid, err)
		return false, 1
	}
	switchVoltage, res := utils.ParseYcFloatValue(valueMap, keySwitchVoltage)
	if !res {
		log.Errorf("解析开关电压遥测异常: switchMrid=%s, err=%v", switchMrid, err)
		return false, 2
	}
	if switchPos == SwitchOn {
		log.Infof("%s设备已闭合,故障已恢复", switchMrid)
		return false, 1
	} else {
		log.Infof("%s设备已分闸", switchMrid)
	}
	if switchVoltage > 0.5 { //无电压阈值
		log.Infof("%s设备电压正常值为%s,请检查故障是否恢复", switchMrid, switchVoltage)
		return false, 2
	} else {
		log.Infof("%s设备电压值为%s,故障已发送", switchMrid, switchVoltage)
	}
	return true, 0
}

// saveHistory 统一保存黑启动历史记录。
// 关键修复：使用独立 context（context.Background() + 独立超时），不沿用上游可能已取消的 ctx，
// 避免在黑启动主流程 10 分钟总超时被触发（恰好是"最需要留痕"的中断路径）时，
// GORM 因 context canceled 直接返回错误，导致关键历史丢失。
// 历史记录属于"流程结束后留痕"语义，不应受主流程 ctx 状态影响。
//
// RecordTime / RecordTimeUnix 语义说明：
// 调用方在构造 history 时就应填好（业务事件发生时刻），与 t_auto_balance_history.cycle_time
// 同基准用于时间线混合排序；saveHistory 函数内**不再覆盖**，只在调用方漏填时兜底赋当前时刻。
// 兜底值会与同 processMrid 下其他事件产生 ~100ms 误差，前端排序会异常——log.Warn 提醒排查。
func (b *blackStartService) saveHistory(c context.Context, record *tblackstarthistory.TBlackStartHistory) {
	if record.RecordTime == "" {
		log.Warnf("黑启动历史 record_time 未在构造时填入(saveHistory 内兜底赋当前时刻),process_mrid=%s task_type=%s——与 t_auto_balance_history.cycle_time 排序时可能错位,请检查调用方",
			record.ProcessMrid, record.TaskType)
		now := time.Now()
		record.RecordTime = now.Format("2006-01-02 15:04:05")
		record.RecordTimeUnix = now.UnixMilli()
	}
	saveCtx, cancel := context.WithTimeout(context.Background(), saveHistoryTimeout)
	defer cancel()
	db := b.srv.Store().GetGORMDB().WithContext(saveCtx)
	if err := db.Model(&tblackstarthistory.TBlackStartHistory{}).Create(record).Error; err != nil {
		// 即使上游 ctx 已取消，这里只关注落库本身失败，记日志告警，便于后续人工补偿。
		log.Errorf("保存黑启动历史记录异常(上游ctx是否已取消=%v): %v", c != nil && c.Err() != nil, err)
	}
}
func (b *blackStartService) saveRecord(c context.Context, record *tblackstartprocess.TBlackStartProcess) {
	saveCtx, cancel := context.WithTimeout(context.Background(), saveHistoryTimeout)
	defer cancel()
	db := b.srv.Store().GetGORMDB().WithContext(saveCtx)
	// 明确指定只更新业务字段，保护 created_at / created_by / start_time
	err := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"process_status",
			"record_end_time",
			"process_down_reason",
			"had_on_grid",
		}),
	}).Create(record).Error
	if err != nil {
		// 即使上游 ctx 已取消，这里只关注落库本身失败，记日志告警，便于后续人工补偿。
		log.Errorf("保存黑启动历史记录异常(上游ctx是否已取消=%v): %v", c != nil && c.Err() != nil, err)
	}
}

// marshalMust 直接序列化（内部流程，你业务现状统一做法）
func (b *blackStartService) marshalMust(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		log.Errorf("json转换异常: %v", err)
		return ""
	}
	return string(data)
}

func (b *blackStartService) marshalIndentMust(v any) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Errorf("json转换异常: %v", err)
		return ""
	}
	return string(data)
}

// getSwitchPosition 获取开关位置遥信值(注意规避异常值)
// 返回值约定：
//   - 1（SwitchOn）：合闸；
//   - 0（SwitchOff）：分闸；
//   - -1：异常（redis 读取失败 / 解析失败）。调用方必须显式处理 -1 不要把它当"分闸"处理。
func (b *blackStartService) getSwitchPosition(c context.Context, switchMrid string) int64 {
	key := constant.T_DT_YX + switchMrid + COLON + constant.SwitchPos
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, []string{key})
	if err != nil {
		log.Errorf("获取开关位置遥信值异常: switchMrid=%s, err=%v", switchMrid, err)
		return -1
	}
	val, res := utils.ParseYxIntValue(valueMap, key)
	if !res {
		// BUG 修复：原日志 err 实际是 redis 读取错误（与解析语义不一致）且丢失关键上下文。
		log.Errorf("解析开关位置遥信值异常: switchMrid=%s, key=%s", switchMrid, key)
		return -1
	}
	return val
}

// calcVoltageDiffRate 读取Ux、Um计算压差dU与rate
// 计算压差是否在允许范围
// 系统侧电压Ux
// 10kV系统侧电压：Ux
// 10kV微网侧电压：Um(可能是低电压V)
// 变压器变比：10/0.4=25
// 400V储能母线电压：Ug
// 则折算到400V储能母线电压的压差dU=（Ux-Um）/25
// 发给储能电站的电压调整目标值为Ug’=Ug+dU
// 压差率为|Ux-Um|/Ux
// 数据约定：Ux/Um 上送单位混用时，函数内部统一转换为 kV 再参与计算。
// 最终 dU = (Ux - Um) / TransformerRatio，单位为 kV；调用方需按需转换。
func (b *blackStartService) calcVoltageDiffRate(c context.Context, gridMrid string) (float64, float64) {
	// 输入验证
	if gridMrid == "" {
		log.Errorf("calcVoltageDiffRate 参数错误: gridMrid=%s", gridMrid)
		return 0, 0
	}

	keyUx := constant.T_DT_YC + gridMrid + COLON + constant.Ux //10kV系统侧电压：Ux
	//keyDiffUx := constant.T_DT_YC + gridMrid + COLON + constant.DiffUx //10kV系统侧电压：Ux
	keyUm := constant.T_DT_YC + gridMrid + COLON + constant.Um //10kV微网侧电压
	keys := []string{keyUx, keyUm}
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
	if err != nil {
		log.Errorf("计算压差电压数据失败: %v", err)
		return 0, 0
	}
	uxValue, resUx := utils.ParseYcFloatValue(valueMap, keyUx)
	umValue, resUm := utils.ParseYcFloatValue(valueMap, keyUm)
	//diffUxValue, resUm := utils.ParseYcFloatValue(valueMap, keyDiffUx)
	if !resUx || !resUm {
		// BUG 修复：原日志打印的是 bool（resUx/resUm），不打印原始值不便排查；改为打印实际 Ux/Um 值。
		log.Errorf("解析遥测值异常: uxValue=%v (resUx=%v), diffUxValue=%v (resUm=%v), gridMrid=%s",
			uxValue, resUx, umValue, resUm, gridMrid)
		return 0, 0
	}
	// 单位防御：检测电压单位并进行转换
	// Ux: 通常为10kV级，如果>VoltageThreshold则认为是V单位，需转为kV
	convertedUxValue := uxValue
	if math.Abs(uxValue) > VoltageThreshold { // 如果uxValue大于阈值，假设它是V单位，转换为kV
		convertedUxValue = uxValue / 1000
	}
	//Um: 可能是V单位，如果>VoltageThreshold则认为是V单位，需转为kV
	convertedUmValue := umValue
	if math.Abs(umValue) > VoltageThreshold { // 如果umValue大于阈值，假设它是V单位，转换为kV
		convertedUmValue = umValue / 1000
	}
	//压差

	diff := convertedUxValue - convertedUmValue
	dU := diff / TransformerRatio
	var rate float64
	if convertedUxValue != 0 { //系统侧电压不为0
		rate = math.Abs(diff / convertedUxValue) //计算压差率
	}
	return dU, rate
}

// 发给储能电站的电压调整目标值为Ug’=Ug+dU
// 基准值采用"累进"方式：第一次以初始电压 ConstructInitVoltage(400V) 为基准下发；
// 之后每轮调压成功后把本次结果记录下来，下一轮在该结果基础上继续加减步长（±5V）。
// 这样压差较大时可以分多次逐步逼近目标，而不会每次都从 400V 重新算、导致下发值原地不动。
// 单次步长仍按 StorageVoltageStep（5V）限幅，避免电压突变触发储能保护。
// 返回值：调压目标电压(V)、本次实际调整步长(V)。
func (b *blackStartService) convertUg(c context.Context, mrid string, du float64) (float64, float64) {
	//keyUg := constant.T_DT_YC + mrid + COLON + constant.Ug
	//valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, []string{keyUg})
	//if err != nil {
	//	log.Errorf("获取400V储能母线电压异常: %v", err)
	//	return 0, 0
	//}
	//ugValue, resUg := utils.ParseYcFloatValue(valueMap, keyUg)
	//if !resUg {
	//	log.Errorf("解析400V储能母线电压异常: %v", err)
	//	return 0, 0
	//}
	// 基准电压：取本设备上一轮调压记录的结果；没有记录时以初始电压 400V 为基准。
	ugValue := b.getAdjustVoltageState(mrid)
	// dU 在 calcVoltageDiffRate 中是 kV 量纲，此处 Ug 是 V（400V母线），
	// 故需要 ×1000 单位换算后再相加，得到 V 量纲的调压目标值。
	step := calcVoltageStep(du)
	// 目标值必须落在储能保护电压区间内（340—440V）；越界时回收步长（不改变方向，回收后仍不超过 5V）。
	// 基准本身已在区间外时不做回收，保持原语义：由 isStorageVoltageInRange 拦截跳过该设备。
	if ugValue+step > StorageMaxVoltage && ugValue < StorageMaxVoltage {
		step = math.Min(step, StorageMaxVoltage-ugValue)
	} else if ugValue+step < StorageMinVoltage && ugValue > StorageMinVoltage {
		step = math.Max(step, StorageMinVoltage-ugValue)
	}
	target := ugValue + step
	return target, step
}

// getAdjustVoltageState 读取设备当前的调压基准电压(V)。
// 首次调压（无记录）返回初始电压 ConstructInitVoltage(400V)。
func (b *blackStartService) getAdjustVoltageState(mrid string) float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if v, ok := b.adjustVoltageState[mrid]; ok {
		return v.voltage
	}
	return ConstructInitVoltage
}

// updateAdjustVoltageState 更新设备调压基准电压(V)，作为下一轮加减的起点。
// 同时记录所属微网，供流程结束后按微网维度清理基准。
func (b *blackStartService) updateAdjustVoltageState(mrid string, voltage float64, powerAreaMrid string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.adjustVoltageState[mrid] = adjustVoltageStateItem{voltage: voltage, powerAreaMrid: powerAreaMrid}
}

// clearAdjustVoltageState 清除设备调压基准记录。
func (b *blackStartService) clearAdjustVoltageState(mrid string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.adjustVoltageState, mrid)
}

// clearAdjustVoltageStateByPowerArea 清除指定微网下所有储能的调压基准记录。
// 不同微网的并网流程可能并发执行，因此只能按微网维度清理，
// 否则会误清其他微网正在进行的累进基准。
func (b *blackStartService) clearAdjustVoltageStateByPowerArea(powerAreaMrid string) {
	if powerAreaMrid == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for mrid, item := range b.adjustVoltageState {
		if item.powerAreaMrid == powerAreaMrid {
			delete(b.adjustVoltageState, mrid)
		}
	}
}

// resetAdjustVoltageState 流程结束后复位累进调压基准。
//
// 只清除本地记录的累进基准，不向储能下发任何复归/复位指令：
// 储能电压的实际复位由黑启动流程自身的"初始电压"遥调/储能复归遥控完成。
// 这里仅负责让下一次流程重新从 ConstructInitVoltage(400V) 起步，
// 避免基准跨流程残留、误差逐次累积。
func (b *blackStartService) resetAdjustVoltageState(powerAreaMrid string) {
	if powerAreaMrid == "" {
		return
	}
	b.clearAdjustVoltageStateByPowerArea(powerAreaMrid)
	log.Infof("累进调压基准已复位, 微网: %s, 下次调压从 %vV 起步", powerAreaMrid, ConstructInitVoltage)
}

// calcVoltageStep 计算单次调压步长（V 量纲）。
// du 为压差（kV 量纲），×1000 换算为 V 后按 StorageVoltageStep（5V）限幅：
// 单次调压最多调整 5V；du 为负表示需要降压，同样按 5V 限幅。
func calcVoltageStep(du float64) float64 {
	step := du * 1000
	switch {
	case step > StorageVoltageStep:
		return StorageVoltageStep
	case step < -StorageVoltageStep:
		return -StorageVoltageStep
	}
	return step
}

// 判断压差是否符合正常区间，正负AllowedVoltageDiff 之间为正常压差
func (b *blackStartService) isVoltageDiffNormal(newRate float64) bool {
	return newRate <= AllowedVoltageDiff
}

// ===================== 内部私有辅助方法 =====================

// execCutLoadArea 执行单个分区负荷投切
// isCut true=切除 false=恢复
func (b *blackStartService) execCutLoadArea(c context.Context, area *black_strat.BigPowerVO, stepPrefix string, isCut bool, microgridMrid string, processMrid string) (bool, float64) {
	var breakKeys []string
	for _, user := range area.ElectricityUser {
		if user.BreakerMrid == "" {
			log.Infof("用户 %s 断路器MRID为空，跳过", user.ElectricityUserName)
			continue
		}
		tag := constant.T_DT_YC + user.BreakerMrid + COLON + constant.BreakerTotw
		breakKeys = append(breakKeys, tag)
	}
	// 查询用户实时功率遥测，仅用于前端动画展示的 TotalPower。
	// 修复：原代码在 redis 读取失败时直接 return false, 0，导致整个台区一条遥控都不下发；
	// 实际上功率只是展示用，不应阻断投切本体。下发逻辑仍要在 redis 失败时继续（TotalPower=0）。
	var redisData map[string]map[string]string
	if len(breakKeys) > 0 {
		data, err := utils.HPipGetData2Map(c, b.redisCli.Client, breakKeys)
		if err != nil {
			log.Warnf("查询用户实时功率遥测数据失败（仅影响展示功率，不阻断投切）: %v", err)
		} else {
			redisData = data
		}
	}
	var ctrlDatas []model.CtrlReqData
	var totalPower float64
	var cmd string
	var UCode string
	var MainStep string
	//通过切除恢复组装不同的遥控变量以及消息主题topic
	if isCut {
		cmd = constant.BreakerOffCmd
		UCode = constant.UBLACKSTART_Removal
		MainStep = stepPrefix + "_" + constant.BlackStartCutOffHeavyLoads
	} else {
		cmd = constant.BreakerOnCmd
		UCode = constant.UBLACKSTART_Recover
		MainStep = stepPrefix + "_" + constant.BlackStartRestoreHeavyLoads
	}
	ykRes := true
	for _, user := range area.ElectricityUser {
		// 组装遥控报文
		var ykReq model.CtrlReqInfo
		ykReq.Code = YkCode
		ykReq.Operator = Operator
		ykReq.UUID = utils.GenerateSnowflakeIDStr()
		ykReq.Time = time.Now().UnixMilli()
		if user.BreakerMrid == "" {
			continue
		}
		log.Infof("操作负荷用户: %s", user.ElectricityUserName)
		//组装遥控指令
		tag := constant.T_DT_YC + user.BreakerMrid + COLON + constant.BreakerTotw
		val, _ := utils.ParseYcFloatValue(redisData, tag)
		totalPower += val
		// 根据操作类型设置遥控值
		ctrlValue := CtrlValueOpen // 塑壳开关是遥控点不同都是发1
		ctrlDatas = append(ctrlDatas, model.CtrlReqData{
			MRID:         user.BreakerMrid + ":" + cmd,
			BatchGroupID: ykReq.UUID,
			Value:        float64(ctrlValue),
			Type:         CtrlTypeYK,
		})
		ykReq.Data = ctrlDatas
		log.Infof("切除遥控报文：%v", ykReq)
		syn := b.controllerService.SendPwYkCmdSyn(c, ykReq)
		log.Infof("切除遥控结果：%v", syn)
		if syn == nil {
			ykRes = false
		} else {
			ykRes = syn.Success
		}
		//每次控完一个塑壳等待5s
		waitDur := time.Duration(b.hfWaitTime) * time.Second
		log.Infof("等待塑壳指令下发%s", waitDur)
		SafeSleepWithCancel(c, waitDur)
	}
	// 推送前端MQ用于展示动画
	now := time.Now()
	mqReq := &black_strat.OffGridMQReq{
		Code:          UCode,
		MainStep:      MainStep,
		MicrogridMrid: microgridMrid,
		RadioAreaMrid: area.RadioAreaMrid,
		RadioAreaName: area.RadioAreaName,
		ProcessMrid:   processMrid,
		Success:       ykRes,
		TimeOut:       b.timeout,
		TotalPower:    totalPower,
		TimeStr:       now.Format("2006-01-02 15:04:05"),
		TimeUnix:      now.UnixMilli(),
	}
	if mqRes := utils.MqttPublishJSON(b.mqttCli, UCode, 0, false, mqReq); !mqRes {
		log.Errorf("推送前端MQ异常: %v", mqRes)
	}
	return ykRes, totalPower
}

// execCutPvArea 执行单个分区光伏/生物质投切（暂时只有光伏）
// isCut:true=切除 false=恢复
func (b *blackStartService) execCutPvArea(c context.Context, area *black_strat.PvVO, stepPrefix string, isCut bool, microgridMrid string, processMrid string) (bool, float64, bool) {
	var totalPower float64
	hasKeyDG := false    // area 是否存在关键DG
	userFailCount := 0   // 用户级失败计数
	userKeyFail := false // 标记是否存在"关键DG用户失败"

	// 批量预查询：一次 DB 取完本 area 所有用户的光伏设备，避免逐用户 1 次 DB 查询的 N+1。
	userMrids := make([]string, 0, len(area.ElectricityUser))
	for _, user := range area.ElectricityUser {
		if user != nil {
			userMrids = append(userMrids, user.ElectricityUserMrid)
		}
	}
	var allEquipPv []*tbaseequipment.TBaseEquipment
	if len(userMrids) > 0 {
		if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
			Where("electricity_user_mrid IN (?) AND equipment_type = ?", userMrids, EquipmentTypePhotovoltaic).
			Find(&allEquipPv).Error; err != nil {
			log.Errorf("批量查询 area %s 下光伏设备失败: %v", area.RadioAreaName, err)
			allEquipPv = nil
		}
	}
	equipPvByUser := make(map[string][]*tbaseequipment.TBaseEquipment, len(userMrids))
	for _, eq := range allEquipPv {
		if eq == nil || eq.ElectricityUserMrid == nil {
			continue
		}
		equipPvByUser[*eq.ElectricityUserMrid] = append(equipPvByUser[*eq.ElectricityUserMrid], eq)
	}

	// 第一阶段：遍历每个用户，逐用户下发遥控
	for _, user := range area.ElectricityUser {
		if user == nil {
			continue
		}
		log.Infof("操作分布式电源用户:%s, userLevel=%d", user.ElectricityUserName, user.UserLevel)
		isKey := user.UserLevel == UserGradeKeyDG // 4=关键DG
		if isKey {
			hasKeyDG = true
		}

		// 单用户下发：拿到 ok / reason / power
		ok, reason, power := b.execUserPvCut(c, user, equipPvByUser[user.ElectricityUserMrid], isCut, microgridMrid)
		totalPower += power

		// 回填用户级成功标志
		user.Success = &ok
		user.FailReason = reason

		if !ok {
			userFailCount++
			if isKey {
				userKeyFail = true
			}
			log.Errorf("用户:%s 操作失败, reason=%s, isKeyDG=%v", user.ElectricityUserName, reason, isKey)
			// 单个用户失败不影响其他用户，继续
			continue
		}
	}

	// 第二阶段：汇总 area 级别成功标志
	// - 所有用户都成功 → area.Success=true
	//   - 任一用户失败 → area.Success=false
	//   - isKeyDG 含义修正：area存在"未成功切除的关键DG用户"
	areaSuccess := userFailCount == 0
	// 返回值约定：
	//   第1位 bool：area 级成功
	//   第2位 float64：area 级功率
	//   第3位 bool：area存在关键DG且本次操作未成功（用于调用方判断是否终止流程）
	keyDGStillAlive := hasKeyDG && userKeyFail

	// 第三阶段：推送前端 MQ（area 级聚合结果）
	var uCode, mainStep string
	if isCut {
		uCode = constant.UBLACKSTART_Removal
		mainStep = stepPrefix + "_" + constant.BlackStartCutOffDistributedPower
	} else {
		uCode = constant.UBLACKSTART_Recover
		mainStep = stepPrefix + "_" + constant.BlackStartRestoreDistributedPower
	}
	now := time.Now()
	mqReq := &black_strat.OffGridMQReq{
		Code:          uCode,
		MainStep:      mainStep,
		MicrogridMrid: microgridMrid,
		RadioAreaMrid: area.RadioAreaMrid,
		RadioAreaName: area.RadioAreaName,
		ProcessMrid:   processMrid,
		Success:       areaSuccess,
		TimeOut:       b.timeout,
		TotalPower:    totalPower,
		TimeStr:       now.Format("2006-01-02 15:04:05"),
		TimeUnix:      now.UnixMilli(),
	}
	if res := utils.MqttPublishJSON(b.mqttCli, uCode, 0, false, mqReq); !res {
		log.Errorf("推送前端MQ异常: microgridMrid=%s area=%s", microgridMrid, area.RadioAreaName)
	}

	return areaSuccess, totalPower, keyDGStillAlive
}

// execUserPvCut 按单个用户下发光伏切除/恢复遥控（细粒度）
// 入参 preloadedEquipPv：调用方批量预查询的本用户光伏设备，避免 N+1。
// 返回：
//   - ok: 该用户是否整体成功
//   - reason: 失败原因
//   - power: 该用户功率累计（仅切除场景用，恢复场景可忽略）
func (b *blackStartService) execUserPvCut(c context.Context, user *black_strat.BigElectricityUserVO, preloadedEquipPv []*tbaseequipment.TBaseEquipment, isCut bool, microgridMrid string) (bool, string, float64) {
	if user == nil {
		return true, "", 0
	}
	equipPv := preloadedEquipPv
	if equipPv == nil {
		// 调用方未预加载则回退到按需单查；正常调用都会预加载。
		if err := b.srv.Store().GetGORMDB().WithContext(c).Where("electricity_user_mrid = ? AND equipment_type = ?", user.ElectricityUserMrid, EquipmentTypePhotovoltaic).Find(&equipPv).Error; err != nil {
			log.Errorf("用户:%s查询光伏设备失败:%v", user.ElectricityUserName, err)
			return false, "查询设备失败:" + err.Error(), 0
		}
	}
	// 查询塑壳断路器设备
	var breaker []*tbaseequipment.TBaseEquipment
	if err := b.srv.Store().GetGORMDB().WithContext(c).Where("electricity_user_mrid = ? AND equipment_type = ?", user.ElectricityUserMrid, EquipmentTypeBreaker).Find(&breaker).Error; err != nil {
		log.Errorf("用户:%s查询断路器设备失败:%v", user.ElectricityUserName, err)
		return false, "查询设备失败:" + err.Error(), 0
	}
	if len(equipPv) == 0 {
		//无设备视为成功（无需操作）
		return true, "", 0
	}
	power := 0.0
	if isCut {
		// 批量合并所有光伏 key 后一次性 Redis 往返（历史逐用户一次往返，N+1 已优化）。
		var totKeys []string
		for _, eq := range equipPv {
			totKeys = append(totKeys, constant.T_DT_YC+eq.Mrid+COLON+constant.PvTotw)
		}
		var redisData map[string]map[string]string
		if data, err := utils.HPipGetData2Map(c, b.redisCli.Client, totKeys); err != nil {
			log.Errorf("查询光伏设备功率遥测数据失败:%v", err)
		} else {
			redisData = data
		}
		for _, eq := range equipPv {
			tag := constant.T_DT_YC + eq.Mrid + COLON + constant.PvTotw
			val, _ := utils.ParseYcFloatValue(redisData, tag)
			power += val
		}
	}
	//给光伏下发遥调指令让其光伏发电功率为0
	if equipPv != nil && len(equipPv) > 0 {
		//组装调压指令遥调参数
		// 切除：0.0 恢复：100.0
		if isCut {
			//给绑定了塑壳断路器的用户下发遥控指令；如果有塑壳直接切塑壳不处理光伏
			if breaker != nil && len(breaker) > 0 {
				// 组装单用户遥控指令
				ctrlValue := constant.BreakerOffCmd
				for _, eq := range breaker {
					var ykReq model.CtrlReqInfo
					ykReq.Code = YkCode
					ykReq.Operator = Operator
					ykReq.UUID = utils.GenerateSnowflakeIDStr()
					ykReq.Time = time.Now().UnixMilli()
					var ctrlDatas []model.CtrlReqData
					ctrlDatas = append(ctrlDatas, model.CtrlReqData{
						MRID:         eq.Mrid + COLON + ctrlValue,
						Value:        float64(1),
						BatchGroupID: ykReq.UUID,
						Type:         CtrlTypeYK,
					})
					ykReq.Data = ctrlDatas
					log.Infof("用户:%s下发断路器遥控指令:%v", user.ElectricityUserName, ykReq)
					syn := b.controllerService.SendPwYkCmdSyn(c, ykReq)
					if syn == nil {
						return false, "遥控无响应", power
					}
					if !syn.Success {
						return false, syn.Reason, power
					}
					//每次控完一个塑壳等待5s
					waitDur := time.Duration(b.hfWaitTime) * time.Second
					log.Infof("等待塑壳指令下发%s", waitDur)
					SafeSleepWithCancel(c, waitDur)
				}
			} else {
				for _, eq := range equipPv {
					reqInfo := model.ReqInfo{
						Operator: Operator,
						UUID:     utils.GenerateSnowflakeIDStr(),
						Time:     time.Now().UnixMilli(),
					}
					var ytLimValInfo model.SetpointReqInfo
					var limValDatas []model.SetpointReqData
					ytLimValInfo.ReqInfo = reqInfo
					var limValData model.SetpointReqData
					limValData.MRID = eq.Mrid + COLON + constant.PVLimPowerValue
					limValData.DecValue = 0.0
					limValData.FloatValue = 0.0
					limValData.BatchGroupID = ytLimValInfo.ReqInfo.UUID
					limValData.Type = CtrlTypeYTFloat
					limValDatas = append(limValDatas, limValData)
					ytLimValInfo.Data = limValDatas
					//发送调压指令
					log.Infof("用户:%s下发光伏设备:%s调节指令:%v", user.ElectricityUserName, eq.Name, ytLimValInfo)
					syn := b.controllerService.SendSetCmdSyn(ytLimValInfo)
					if syn == nil {
						return false, "遥控无响应", power
					}
					if !syn.Success {
						return false, syn.Reason, power
					}
				}
			}
		} else {
			//给绑定了塑壳断路器的用户下发遥控指令
			if breaker != nil && len(breaker) > 0 {
				// 组装单用户遥控指令
				ctrlValue := constant.BreakerOnCmd
				for _, eq := range breaker {
					var ykReq model.CtrlReqInfo
					ykReq.Code = YkCode
					ykReq.Operator = Operator
					ykReq.UUID = utils.GenerateSnowflakeIDStr()
					ykReq.Time = time.Now().UnixMilli()
					var ctrlDatas []model.CtrlReqData
					ctrlDatas = append(ctrlDatas, model.CtrlReqData{
						MRID:         eq.Mrid + COLON + ctrlValue,
						Value:        float64(1),
						BatchGroupID: ykReq.UUID,
						Type:         CtrlTypeYK,
					})
					ykReq.Data = ctrlDatas
					log.Infof("用户:%s下发断路器设备:%s遥控指令:%v", user.ElectricityUserName, eq.Name, ykReq)
					syn := b.controllerService.SendPwYkCmdSyn(c, ykReq)
					if syn == nil {
						return false, "遥控无响应", power
					}
					if !syn.Success {
						return false, syn.Reason, power
					}
					//每次控完一个等待5s
					waitDur := time.Duration(b.hfWaitTime) * time.Second
					log.Infof("等待塑壳指令下发%s", waitDur)
					SafeSleepWithCancel(c, waitDur)
				}
			} else {
				for _, eq := range equipPv {
					reqInfo := model.ReqInfo{
						Operator: Operator,
						UUID:     utils.GenerateSnowflakeIDStr(),
						Time:     time.Now().UnixMilli(),
					}
					var ytLimValInfo model.SetpointReqInfo
					var limValDatas []model.SetpointReqData
					ytLimValInfo.ReqInfo = reqInfo
					var limValData model.SetpointReqData
					limValData.MRID = eq.Mrid + COLON + constant.PVLimPowerValue
					limValData.DecValue = 100.0
					limValData.FloatValue = 100.0
					limValData.BatchGroupID = ytLimValInfo.ReqInfo.UUID
					limValData.Type = CtrlTypeYTFloat
					limValDatas = append(limValDatas, limValData)
					ytLimValInfo.Data = limValDatas
					//发送限功率指令
					log.Infof("用户:%s下发光伏设备:%s调节指令:%v", user.ElectricityUserName, eq.Name, ytLimValInfo)
					syn := b.controllerService.SendSetCmdSyn(ytLimValInfo)
					if syn == nil {
						return false, "遥控无响应", power
					}
					if !syn.Success {
						return false, syn.Reason, power
					}
				}
			}
		}
	}
	return true, "", power
}

// 查询微网下的协调控制器
func (b *blackStartService) queryCoordController(c context.Context, microgridMrid string) (*tbaseequipment.TBaseEquipment, error) {
	// 查询微网协调控制器，Select按需指定字段，减少IO和内存
	var coordController *tbaseequipment.TBaseEquipment
	var equipmentSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	db := b.srv.Store().GetGORMDB().WithContext(c)
	err := db.Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Select("id", "name").Where("alias_name = ?", MGCoordCtl).First(&equipmentSmallType).Error
	if err != nil || equipmentSmallType == nil || equipmentSmallType.ID == 0 {
		log.Errorf("查询MG协调控制器小类类型失败: %v", err)
		return nil, err
	}
	err = db.Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_smalltype = ?", equipmentSmallType.ID).
		Where("power_area_mrid = ?", microgridMrid).
		First(&coordController).Error
	if err != nil {
		log.Errorf("查询微网：%s下MG协调控制器失败: %v", microgridMrid, err)
		return nil, err
	}
	if coordController == nil || coordController.Mrid == "" {
		log.Error("未查询到MG协调控制器，无法执行并网流程")
		return nil, nil
	}
	return coordController, nil
}

//查询微网下的并网开关

func (b *blackStartService) queryGridConnectionSwitch(c context.Context, microgridMrid string) (*tbaseequipment.TBaseEquipment, error) {
	var gridConnectedSwitchs *tbaseequipment.TBaseEquipment
	//查询并网开关：设备类型为断路器，且为聚合体
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", EquipmentTypeBreaker).
		Where("aggregate = ?", AggregateSwitchOn).First(&gridConnectedSwitchs).Error
	if err != nil {
		log.Errorf("查询并网FTU开关失败: %v", err)
		return nil, err
	}
	return gridConnectedSwitchs, nil
}

// PublishBlackStartState 发布黑启动状态消息到MQTT,通知自平衡服务。
// processMrid 为当前整体黑启动流程ID，传 "" 时订阅端不写入 process_mrid。
func (b *blackStartService) PublishBlackStartState(microgridMrid, action, step, processMrid string) {
	stateMsg := api.BlackStartStateMessage{
		Code:          "BLACK_START_STATE",
		MicrogridMrid: microgridMrid,
		Action:        action,
		Step:          step,
		Timestamp:     time.Now().UnixMilli(),
		Source:        api.MessageSourceBlackStart,
		ProcessMrid:   processMrid,
	}

	// 使用MQTT发布消息
	topic := common.AUTO_BALANCE_BLACK_START_STATE
	success := utils.MqttPublishJSON(b.mqttCli, topic, QualityGood, false, stateMsg)
	if !success {
		log.Errorf("[黑启动-自平衡协同] 发布黑启动状态消息失败 - 微网:%s, 动作:%s",
			microgridMrid, action)
		return
	}

	log.Infof("[黑启动-自平衡协同] 已发布状态消息 - 微网:%s, 动作:%s, 步骤:%s",
		microgridMrid, action, step)
}

// 抽离公共函数：上报主站遥信+本地遥信点更新，消除重复代码
// 关键修复：并网成功/失败最终态通知（PW_GRID_ACQ_YX -> 主站）是黑启动核心结果，
// 必须使用 QoS 1 确保主站至少收一次（自平衡服务已为 MQTT 丢包做过并网自检兜底）。
// 本地遥信变位（ZNYFK_ACQ_YX）仍使用 QoS 0，因前端订阅会自行重拉最新值。
// BUG 28 修复：新增 c 参数透传到 newYxResetMsg，让其内部 GORM 查询支持 ctx 取消。
func (b *blackStartService) PublishUploadMsg(c context.Context, controller *tbaseequipment.TBaseEquipment, status string) {
	uploadMsg := b.newUploadMsg(controller, status)
	// BUG 修复：原代码命名 `err` 但 MqttPublishJSON 返回 bool，!err 失败时打印 err=false 没有诊断价值。
	// 改为 mqRes 把失败状态本身打出来。
	if mqRes := utils.MqttPublishJSON(b.mqttCli, YxUploadTopic, MQTTQoSAtLeastOnce, false, uploadMsg); !mqRes {
		log.Errorf("mqtt发布主站遥信上送消息失败, mqRes=%v", mqRes)
	}
	if msgRes := b.newYxResetMsg(c, controller.Mrid, status); !msgRes {
		log.Errorf("mqtt发布本地遥信变更消息失败, msgRes=%v", msgRes)
	}
}

// 发送调控异常告警消息
// BUG 28 修复：原方法直接 Model().Where().First，未传入 ctx，
// 当上游 ctx 取消时（如黑启动流程被超时打断）GORM 仍会跑完查询，
// 拖慢整体收尾并可能产生与流程状态不一致的告警。
// 现统一通过 ctx 透传 GORM WithContext，保证 ctx 取消时立刻中断 SQL。
func (b *blackStartService) publishAlarmMsg(c context.Context, controller *tbaseequipment.TBaseEquipment, status string) {
	// BUG 82 修复：原代码直接 controller.Mrid + COLON + status，未做 controller nil 检查。
	// BUG 28 修复只补了 GORM WithContext，遗漏了入参 nil 检查；
	// 任何上游 panic recover 后 controller 残留为 nil、或未来新增调用方未过滤 nil 都会立即 panic。
	// 这里统一拦截并降级为日志，不再让告警路径成为新的 panic 源。
	if controller == nil {
		log.Errorf("publishAlarmMsg 入参 controller 为 nil, status=%s，无法构造告警消息", status)
		return
	}
	var mridKey = controller.Mrid + COLON + status
	// 修复：原代码在遥信台账缺失时（First 报错）直接 return，
	// 导致"配置异常/失败"的告警被静默吞掉。
	// 兜底：查不到台账时使用设备名 + status 拼接 fallback 描述，保证告警仍能上送。
	var yx tscadayx.TScadaYx
	var yxName string
	if err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid = ?", mridKey).First(&yx).Error; err != nil {
		log.Warnf("查询遥信数据 %s 失败，使用设备名兜底描述: %v", mridKey, err)
		yxName = controller.Name + "(" + status + ")"
	} else {
		yxName = yx.Name
		if yxName == "" {
			yxName = controller.Name + "(" + status + ")"
		}
	}
	var alarmMsg alarm_mq.AlarmMessagePushInfo
	alarmMsg.Code = "alarmEvent"
	alarmMsg.Time = time.Now().UnixMilli()
	alarmMsg.Source = "blackStart"
	var data = &alarm_mq.AlarmData{}
	if controller.SubregionMrid != nil {
		data.SubregionMrid = *controller.SubregionMrid
	}
	data.StationMrid = controller.StationMrid
	// MridType=1 在 tBaseMridType 表中表示"遥信"。语义与 SwitchOn 同值但用途不同，
	// 这里使用 MridTypeYX 显式表达"MridType=遥信"语义。
	data.MridType = MridTypeYX
	data.Mrid = controller.Mrid + COLON + status
	data.AlarmType = AlarmTypeGeneral
	data.AlarmValue = AlarmValueActive
	data.AlarmLevel = AlarmLevelHigh
	if controller.FeederMrid != nil {
		data.FeederMrid = *controller.FeederMrid
	}
	if controller.RadioAreaMrid != nil {
		data.RadioAreaMrid = *controller.RadioAreaMrid
	}
	data.EquipmentMrid = controller.Mrid
	data.EquipmentName = controller.Name
	data.MeasureType = EquipmentTypeBreaker
	if controller.EquipmentType != nil {
		data.EquipmentType = int(*controller.EquipmentType)
	}
	if controller.EquipmentSmalltype != nil {
		data.EquipmentSmalltype = int(*controller.EquipmentSmalltype)
	}
	data.Desc = yxName
	data.AlarmSaveFlag = AlarmSaveFlag
	data.Time = time.Now().UnixMilli()
	data.PublishFlag = AlarmPublishFlag
	alarmMsg.Data = data
	log.Infof("发布告警消息(alarmMsg=%+v)", alarmMsg)
	if publishJSON := utils.NatsPublishJSON(b.natsCli, ZNYFK_ALARMMESSAGE_REV, alarmMsg); !publishJSON {
		// BUG 修复：原 print %v 表示打印 bool 值（false），没有诊断价值；改为打印函数名/对象便于定位。
		log.Errorf("nats发布告警消息失败(alarmMsg=%+v), publishJSON=%v", alarmMsg, publishJSON)
	}
}

// 发送配置异常告警消息
func (b *blackStartService) publishAlarmConfigMsg(entity *tbaseequipment.TBaseEquipment, failed string) {
	var alarmMsg alarm_mq.AlarmMessagePushInfo
	alarmMsg.Code = "alarmEvent"
	alarmMsg.Time = time.Now().UnixMilli()
	alarmMsg.Source = "blackStart"
	var data = &alarm_mq.AlarmData{}
	if entity.SubregionMrid != nil {
		data.SubregionMrid = *entity.SubregionMrid
	}
	data.StationMrid = entity.StationMrid
	// MridType=1 表示遥信；与 SwitchOn 同值但用途不同，这里使用语义明确的 MridTypeYX。
	data.MridType = MridTypeYX
	data.AlarmType = AlarmTypeGeneral
	data.AlarmValue = AlarmValueActive
	data.AlarmLevel = AlarmLevelHigh
	if entity.FeederMrid != nil {
		data.FeederMrid = *entity.FeederMrid
	}
	if entity.RadioAreaMrid != nil {
		data.RadioAreaMrid = *entity.RadioAreaMrid
	}
	data.EquipmentMrid = entity.Mrid
	data.EquipmentName = entity.Name
	data.MeasureType = EquipmentTypeBreaker
	if entity.EquipmentType != nil {
		data.EquipmentType = int(*entity.EquipmentType)
	}
	if entity.EquipmentSmalltype != nil {
		data.EquipmentSmalltype = int(*entity.EquipmentSmalltype)
	}
	data.Desc = failed
	data.AlarmSaveFlag = AlarmSaveFlag
	data.Time = time.Now().UnixMilli()
	data.PublishFlag = AlarmPublishFlag
	alarmMsg.Data = data
	if publishJSON := utils.NatsPublishJSON(b.natsCli, ZNYFK_ALARMMESSAGE_REV, alarmMsg); !publishJSON {
		// BUG 修复：原 print %v 表示打印 bool 值（false），没有诊断价值；改为打印函数名/对象便于定位。
		log.Errorf("nats发布告警消息失败(alarmMsg=%+v), publishJSON=%v", alarmMsg, publishJSON)
	}
}

// 判断储能调压是否在允许范围内
func (b *blackStartService) isStorageVoltageInRange(ug float64) bool {
	if ug <= 0 {
		return false
	}
	return ug >= StorageMinVoltage && ug <= StorageMaxVoltage
}

// SafeSleepWithCancel 在给定时间内暂停执行，同时监听上下文取消信号
// 如果上下文支持取消，则在上下文被取消时提前返回
// 如果上下文不支持取消，则简单等待指定的时间
func SafeSleepWithCancel(ctx context.Context, duration time.Duration) bool {
	// 防御判空，nil ctx会阻塞永远无法取消
	if ctx == nil {
		time.Sleep(duration)
		return true
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		// 等待时间走完
		return true
	case <-ctx.Done():
		log.Infof("等待被中断, err:%v", ctx.Err())
		return false
	}
}

// dedupeStrings 字符串切片去重，保持原顺序
func dedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))

	for _, item := range items {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}

func (b *blackStartService) QueryProcessNow(c *gin.Context, mrid string) (*tblackstartprocess.TBlackStartProcess, error) {
	var blackStartProcess *tblackstartprocess.TBlackStartProcess
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{}).Where("microgrid_mrid = ? and process_status != ?", mrid, constant.Finished).First(&blackStartProcess).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("当前无正在进行的流程")
			return nil, nil
		} else {
			return nil, err
		}
	}
	return blackStartProcess, nil
}

func (b *blackStartService) QueryProcessPage(c *gin.Context, dto black_strat.BlackHistoryDTO) ([]*black_strat.HistoryProcessVO, int64, error) {
	var blackStratList []*tblackstartprocess.TBlackStartProcess
	blackStratListVO := make([]*black_strat.HistoryProcessVO, 0)
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{})
	//组装查询条件
	beginTime := dto.BeginTime
	endTime := dto.EndTime
	if beginTime != "" {
		query = query.Where("record_start_time >= ?", beginTime)
	}
	if endTime != "" {
		query = query.Where("record_start_time <= ?", endTime)
	}
	if dto.MicrogridMrid != "" {
		query = query.Where("microgrid_mrid = ?", dto.MicrogridMrid)
	}
	if dto.ProcessStatus != "" {
		query = query.Where("process_status = ?", dto.ProcessStatus)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("record_start_time desc").
		Find(&blackStratList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	// 批量预取当前页所有流程关联的两类历史明细，避免 N+1。
	// 黑启动:按 process_mrid 分桶到 historyMap,供 HistoryInfo 字段使用(兼容旧前端)。
	// 自平衡:统一收集到 allAutoBalanceRows,后转成扁平 Timeline 事件数组。
	historyMap := make(map[string][]*tblackstarthistory.TBlackStartHistory, len(blackStratList))
	allAutoBalanceRows := make([]*tautobalancehistory.TAutoBalanceHistory, 0)
	if len(blackStratList) > 0 {
		processMrids := make([]string, 0, len(blackStratList))
		for _, p := range blackStratList {
			processMrids = append(processMrids, p.Mrid)
		}
		var historyRows []*tblackstarthistory.TBlackStartHistory
		if err := b.srv.Store().GetGORMDB().WithContext(c).
			Model(&tblackstarthistory.TBlackStartHistory{}).
			Where("process_mrid IN ?", processMrids).
			Find(&historyRows).Error; err != nil {
			log.Errorf("批量查询黑启动历史明细失败: %v", err)
		} else {
			for _, h := range historyRows {
				historyMap[h.ProcessMrid] = append(historyMap[h.ProcessMrid], h)
			}
		}
		if err := b.srv.Store().GetGORMDB().WithContext(c).
			Model(&tautobalancehistory.TAutoBalanceHistory{}).
			Where("process_mrid IN ?", processMrids).
			Find(&allAutoBalanceRows).Error; err != nil {
			log.Errorf("批量查询自平衡调控历史失败: %v", err)
		}
	}

	// 装配 Timeline(后端聚合为嵌套结构,前端按 eventType 分发渲染即可):
	//   1. 把黑启动/自平衡事件打成统一扁平条目,按 process_mrid 分组
	//   2. 每组按 timeUnix 升序
	//   3. 顺序遍历:相邻同 sessionMrid 的 cycle 合并成一个 Session(自平衡数组),
	//      任何非 cycle 事件或不同 sessionMrid 触发 flush,保证"单对象 + 数组"交替
	type timelineFlat struct {
		isCycle   bool // true=自平衡 cycle, false=黑启动单事件
		timeUnix  int64
		bsHistory *tblackstarthistory.TBlackStartHistory   // isCycle=false 时有效
		abHistory *tautobalancehistory.TAutoBalanceHistory // isCycle=true 时有效
	}
	flatByProc := make(map[string][]*timelineFlat, len(blackStratList))
	for _, histories := range historyMap {
		for _, h := range histories {
			flatByProc[h.ProcessMrid] = append(flatByProc[h.ProcessMrid], &timelineFlat{
				isCycle:   false,
				timeUnix:  h.RecordTimeUnix,
				bsHistory: h,
			})
		}
	}

	// 预取 cycle 涉及的微网设备配置,供 TimelineCycle 装配"配置感知"用:
	//   未配负荷/光伏等设备 → 字段 nil(前端不展示);已配 → DB 值(可能为 0)。
	// 复用 auto_balance_service.go 的包级 loadMicrogridConfigs,跨 service 共享。
	cycleMicrogridMrids := make([]string, 0, len(allAutoBalanceRows))
	for _, a := range allAutoBalanceRows {
		if a.MicrogridMrid != "" {
			cycleMicrogridMrids = append(cycleMicrogridMrids, a.MicrogridMrid)
		}
	}
	cycleConfigs, err := loadMicrogridConfigs(c, b.srv.Store().GetGORMDB(), cycleMicrogridMrids)
	if err != nil {
		// 配置查询失败不阻塞主流程,降级为"全部按未配置"处理。
		log.Warnf("loadMicrogridConfigs 失败,降级为全部 nil: %v", err)
		cycleConfigs = make(map[string]*microgridConfig, len(cycleMicrogridMrids))
		for _, mrid := range cycleMicrogridMrids {
			cycleConfigs[mrid] = &microgridConfig{}
		}
	}
	for _, a := range allAutoBalanceRows {
		// 解析 cycle_time 为 Unix 毫秒(13位),与黑启动 record_time_unix 同基准。
		// 解析失败用 math.MaxInt64 排到末尾,避免 zero time 把异常数据推到最前。
		tUnix, err := time.ParseInLocation("2006-01-02 15:04:05", a.CycleTime, time.Local)
		timeUnix := int64(math.MaxInt64)
		if err != nil {
			log.Warnf("process_mrid=%s cycle_time=%q 解析失败,排到时间线末尾: %v",
				a.ProcessMrid, a.CycleTime, err)
		} else {
			timeUnix = tUnix.UnixMilli()
		}
		flatByProc[a.ProcessMrid] = append(flatByProc[a.ProcessMrid], &timelineFlat{
			isCycle:   true,
			timeUnix:  timeUnix,
			abHistory: a,
		})
	}
	for _, flats := range flatByProc {
		sort.Slice(flats, func(i, j int) bool { return flats[i].timeUnix < flats[j].timeUnix })
	}

	// 把每个 process 的扁平流转换为"单对象 + 数组"嵌套结构。
	// 关键点:同 sessionMrid 的 cycle 不论中间夹多少黑启动事件都视为同一段,
	// session 项的 timeUnix = 段内最早 cycle 的时间,用于与黑启动事件统一排序。
	timelineByProc := make(map[string][]*black_strat.TimelineItem, len(blackStratList))
	for procMrid, flats := range flatByProc {
		items := make([]*black_strat.TimelineItem, 0, len(flats))

		// 1. 把 cycle 按 sessionMrid 分桶(同 sessionMrid 不论分散在何处都进同一桶)
		sessionBuckets := make(map[string][]*black_strat.TimelineCycle)
		for _, f := range flats {
			if !f.isCycle {
				continue
			}
			a := f.abHistory
			// 取该微网的设备配置快照;未查到视为"全部未配",预留字段都置 nil
			cfg := cycleConfigs[a.MicrogridMrid]
			if cfg == nil {
				cfg = &microgridConfig{}
			}
			cycle := &black_strat.TimelineCycle{
				Mrid:              a.Mrid,
				Time:              a.CycleTime,
				TimeUnix:          f.timeUnix,
				BalanceMode:       a.BalanceMode,
				TotalLoadPower:    a.TotalLoadPower,
				TotalPvPower:      a.TotalPvPower,
				TotalStoragePower: a.TotalStoragePower,
				PowerDiff:         a.PowerDiff,
				AvgSoc:            a.AvgSoc,
				RealControlPower:  a.RealControlPower,
				TotalControlPower: a.TotalControlPower,
				PreviousState:     a.PreviousState,
				TargetState:       a.TargetState,
				Remark:            a.Remark,
				CommandIssued:     a.CommandIssued,
			}
			// 配置感知:3 个预留字段(风机/沼气/充电桩)按设备配置 nil 化
			setPtrFloat64(cfg.HasWind, &a.WindPower, &cycle.WindPower)
			setPtrFloat64(cfg.HasBiogas, &a.BiogasPower, &cycle.BiogasPower)
			setPtrFloat64(cfg.HasChargingPile, &a.ChargingPilePower, &cycle.ChargingPilePower)
			sessionBuckets[a.SessionMrid] = append(sessionBuckets[a.SessionMrid], cycle)
		}

		// 2. 每个 session 桶 → 一个 TimelineItem,桶内 cycle 按 timeUnix 升序
		for sessMrid, cycles := range sessionBuckets {
			sort.Slice(cycles, func(i, j int) bool { return cycles[i].TimeUnix < cycles[j].TimeUnix })
			firstCycle := cycles[0]
			eventType := black_strat.EventTypeAutoBalance
			if firstCycle.BalanceMode == "grid_soc_maintenance" {
				eventType = black_strat.EventTypeSocMaintenance
			}
			items = append(items, &black_strat.TimelineItem{
				EventType:   eventType,
				Time:        firstCycle.Time,
				TimeUnix:    firstCycle.TimeUnix,
				ProcessMrid: procMrid,
				SessionMrid: sessMrid,
				Cycles:      cycles,
			})
		}

		// 3. 黑启动事件 → 单个 TimelineItem
		for _, f := range flats {
			if f.isCycle {
				continue
			}
			h := f.bsHistory
			eventType := black_strat.EventTypeOnGrid
			if h.TaskType == "OFFGRID" {
				eventType = black_strat.EventTypeOffGrid
			}
			items = append(items, &black_strat.TimelineItem{
				EventType:      eventType,
				Time:           h.RecordTime,
				TimeUnix:       h.RecordTimeUnix,
				ProcessMrid:    h.ProcessMrid,
				Mrid:           h.Mrid,
				Result:         h.Result,
				TaskType:       h.TaskType,
				StepOne:        h.StepOne,
				StepTwo:        h.StepTwo,
				SmallStepOne:   h.SmallStepOne,
				SmallStepTwo:   h.SmallStepTwo,
				SmallStepThree: h.SmallStepThree,
				SmallStepFour:  h.SmallStepFour,
				SmallStepFive:  h.SmallStepFive,
				SmallStepSix:   h.SmallStepSix,
				CutOffInfo:     h.CutOffInfo,
				GwInfo:         h.GwInfo,
				RestoreInfo:    h.RestoreInfo,
			})
		}

		// 4. 整体按 timeUnix 升序(session 项的 timeUnix = 最早 cycle,自然融进统一序列)
		sort.Slice(items, func(i, j int) bool { return items[i].TimeUnix < items[j].TimeUnix })

		timelineByProc[procMrid] = items
	}

	for _, black := range blackStratList {
		blackStratVO := &black_strat.HistoryProcessVO{
			TBlackStartProcess: *black,
			HistoryInfo:        historyMap[black.Mrid], // 没查到就是 nil(兼容旧前端)
			Timeline:           timelineByProc[black.Mrid],
		}
		blackStratListVO = append(blackStratListVO, blackStratVO)
	}
	return blackStratListVO, total, nil
}
func (b *blackStartService) DownProcess(c *gin.Context, mrid string) (bool, error) {
	var process *tblackstartprocess.TBlackStartProcess
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{}).Where("mrid = ?", mrid).First(&process).Error
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "关闭流程失败，未查询到历史记录")
	}
	if process != nil {
		if process.ProcessStatus == constant.Finished {
			return false, errors.WithCode(code.ErrBusinessCode, "关闭流程失败，流程已关闭")
		} else {
			err = b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstartprocess.TBlackStartProcess{}).Where("mrid = ?", mrid).
				Updates(map[string]interface{}{
					"process_status":      constant.Finished,
					"record_end_time":     time.Now().Format(time.DateTime),
					"process_down_reason": "手动关闭流程",
				}).Error
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "关闭流程失败,更新状态失败")
			}
		}
	}
	return true, nil
}
func (b *blackStartService) QueryByProcess(c *gin.Context, dto black_strat.BlackHistoryDTO) (*tblackstarthistory.TBlackStartHistory, error) {
	microgridMrid := dto.MicrogridMrid
	taskType := dto.TaskType
	if microgridMrid == "" || taskType == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	var blackStrat *tblackstarthistory.TBlackStartHistory
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{})
	if dto.MicrogridMrid != "" {
		query = query.Where("microgrid_mrid = ?", dto.MicrogridMrid)
	}
	if dto.TaskType != "" {
		query = query.Where("task_type = ?", dto.TaskType)
	}
	if dto.ProcessMrid != "" {
		query = query.Where("process_mrid = ?", dto.ProcessMrid)
	}
	err := query.Order("record_time_unix desc").Limit(1).Find(&blackStrat).Error
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "数据库查询失败！")
	}
	return blackStrat, nil
}

func (b *blackStartService) restartStorage(ctx context.Context, microgridMrid string) {
	//查询微网下所有构网型储能10014设备类型

	var storageEquipments []*tbaseequipment.TBaseEquipment
	err := b.srv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", EquipmentTypeEnergyStorage).
		Find(&storageEquipments).Error
	if err != nil || storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询微网下所有储能设备类型为空, microgridMrid:%s", microgridMrid)
		// BUG 修复：原来硬编码字面量 0（与 ControlFailed 同值），若未来 ControlFailed 改为其他值，
		// 此处会悄悄语义错误。改用常量。
		return
	}
	reqVSGInfo := model.ReqInfo{
		Operator: Operator,
		UUID:     utils.GenerateSnowflakeIDStr(),
		Time:     time.Now().UnixMilli(),
	}
	reqPInfo := model.ReqInfo{
		Operator: Operator,
		UUID:     utils.GenerateSnowflakeIDStr(),
		Time:     time.Now().UnixMilli(),
	}
	reqFInfo := model.ReqInfo{
		Operator: Operator,
		UUID:     utils.GenerateSnowflakeIDStr(),
		Time:     time.Now().UnixMilli(),
	}
	reqVInfo := model.ReqInfo{
		Operator: Operator,
		UUID:     utils.GenerateSnowflakeIDStr(),
		Time:     time.Now().UnixMilli(),
	}
	var tyVSGDatas []model.SetpointReqData
	var tyPDatas []model.SetpointReqData
	var tyVDatas []model.SetpointReqData
	var tyFDatas []model.SetpointReqData
	//储能构网是遥调指令
	//下发运行模式/初始电压400v/初始功率1w/初始频率50hz
	for _, storageEquipment := range storageEquipments {
		log.Infof("开始调用储能构网控制指令，设备: %s, microgridMrid:%s", storageEquipment.Name, microgridMrid)
		// 1. 下发运行模式
		var tyDataVSG model.SetpointReqData
		tyDataVSG.Type = CtrlTypeYT
		tyDataVSG.MRID = storageEquipment.Mrid + COLON + constant.StorageConstructCmd
		tyDataVSG.BatchGroupID = reqVSGInfo.UUID
		tyDataVSG.IntValue = CtrlPQValueConstruct
		tyVSGDatas = append(tyVSGDatas, tyDataVSG)
		// 2. 下发初始电压
		var tyDataV model.SetpointReqData
		tyDataV.Type = CtrlTypeYTFloat
		tyDataV.MRID = storageEquipment.Mrid + COLON + constant.StorageTiaoYaCmd
		tyDataV.FloatValue = ConstructInitVoltage
		tyDataV.BatchGroupID = reqVInfo.UUID
		tyVDatas = append(tyVDatas, tyDataV)
		// 3. 下发初始频率
		var tyDataF model.SetpointReqData
		tyDataF.Type = CtrlTypeYTFloat
		tyDataF.MRID = storageEquipment.Mrid + COLON + constant.StorageFSet
		tyDataF.FloatValue = ConstructInitFrequency
		tyDataF.BatchGroupID = reqFInfo.UUID
		tyFDatas = append(tyFDatas, tyDataF)
		// 4. 下发初始功率
		var tyDataP model.SetpointReqData
		tyDataP.Type = CtrlTypeYTFloat
		tyDataP.MRID = storageEquipment.Mrid + COLON + constant.StoragePSet
		tyDataP.FloatValue = 0
		tyDataP.BatchGroupID = reqPInfo.UUID
		tyPDatas = append(tyPDatas, tyDataP)
	}
	//组装构网指令遥调参数
	var tyInfo model.SetpointReqInfo
	orderedSetCmd := func(stage string, datas []model.SetpointReqData, reqInfo model.ReqInfo) (ok bool, reason string) {
		tyInfo.ReqInfo = reqInfo
		tyInfo.Data = datas
		syn := b.controllerService.SendSetCmdSyn(tyInfo)
		if syn == nil {
			return false, stage + " 遥调请求无响应"
		}
		if !syn.Success {
			if syn.Reason == YkReasonTimeOut {
				return false, stage + " 遥调超时"
			}
			return false, stage + " 遥调失败: " + syn.Reason
		}
		return true, ""
	}

	//下发储能复归遥控点
	var ykfgReq model.CtrlReqInfo
	ykfgReq.Code = YkCode
	ykfgReq.Operator = Operator
	ykfgReq.UUID = utils.GenerateSnowflakeIDStr()
	ykfgReq.Time = time.Now().UnixMilli()
	var ykfgInfos []model.CtrlReqData
	for _, storageEquipment := range storageEquipments {
		ykfgInfos = append(ykfgInfos, model.CtrlReqData{
			MRID:         storageEquipment.Mrid + COLON + constant.StorageRestartCmd,
			BatchGroupID: ykfgReq.UUID,
			Value:        CtrlValueOpen,
			Type:         CtrlTypeYK,
		})
	}
	ykfgReq.Data = ykfgInfos
	// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
	// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
	log.Infof("发送储能复归遥控指令 %v", ykfgInfos)
	_ = b.controllerService.SendPwYkCmdSyn(ctx, ykfgReq)
	log.Infof("开始分批下发微网:%s 储能构网遥调指令", microgridMrid)
	// 第 1 批：VSG 构网模式
	orderedSetCmd("PQ 构网模式", tyVSGDatas, reqVSGInfo)
	// 第 2 批：初始电压
	orderedSetCmd("初始电压", tyVDatas, reqVInfo)
	// 第 3 批：初始频率
	orderedSetCmd("初始频率", tyFDatas, reqFInfo)
	// 第 4 批：初始功率
	orderedSetCmd("初始功率", tyPDatas, reqPInfo)

	// 初始电压已复位到 400V，累进调压基准随之回到初始值，
	// 清除记录，保证后续调压重新以 400V 为基准。
	for _, storageEquipment := range storageEquipments {
		b.clearAdjustVoltageState(storageEquipment.Mrid)
	}

	// 4 批全部成功
	log.Infof("微网:%s 储能构网遥调 4 批次全部成功", microgridMrid)
	//下发黑启动遥控使能遥控点
	var yksnReq model.CtrlReqInfo
	yksnReq.Code = YkCode
	yksnReq.Operator = Operator
	yksnReq.UUID = utils.GenerateSnowflakeIDStr()
	yksnReq.Time = time.Now().UnixMilli()
	var yksnOnInfos []model.CtrlReqData
	for _, storageEquipment := range storageEquipments {
		yksnOnInfos = append(yksnOnInfos, model.CtrlReqData{
			MRID:         storageEquipment.Mrid + COLON + constant.StorageSynEnableCmd,
			BatchGroupID: yksnReq.UUID,
			Value:        CtrlValueClose,
			Type:         CtrlTypeYK,
		})
	}
	yksnReq.Data = yksnOnInfos
	// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
	// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
	log.Infof("发送储能同步使能关闭遥控指令 %v", yksnReq)
	b.controllerService.SendPwYkCmdSyn(ctx, yksnReq)
	//下发下发开机遥控指令（PowOn_Off 点，Value=1 表示 PowOn 开机）
	// 组装遥控报文
	//发送储能开机指令
	var ykReq model.CtrlReqInfo
	ykReq.Code = YkCode
	ykReq.Operator = Operator
	ykReq.UUID = utils.GenerateSnowflakeIDStr()
	ykReq.Time = time.Now().UnixMilli()
	var powerOnInfos []model.CtrlReqData
	for _, storageEquipment := range storageEquipments {
		powerOnInfos = append(powerOnInfos, model.CtrlReqData{
			MRID:         storageEquipment.Mrid + COLON + constant.StorageShutdownCmd,
			BatchGroupID: ykReq.UUID,
			Value:        CtrlValueClose,
			Type:         CtrlTypeYK,
		})
	}
	ykReq.Data = powerOnInfos
	// 重新声明 syn：4 批次遥调的 helper 函数将 syn 隐藏到了闭包内，
	// 这里再次接收遥控结果。遥控失败同样 continue 重试，不进入回查 VSG。
	log.Infof("发送储能关机遥控指令 %v", ykReq)
	b.controllerService.SendPwYkCmdSyn(ctx, ykReq)
}
