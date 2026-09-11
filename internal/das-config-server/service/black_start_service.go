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
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/spf13/viper"
	"math"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// ===================== 业务流程说明 =====================
// 本服务实现微网黑启动两大流程：
//   - 离网 (OfflineProcess)：并网开关跳闸 -> 等待 timeout -> 校验开关/电压 -> 推送前端 -> 储能构网(VSG,最多3次) -> 恢复负荷/PV -> 通知主站成功 + 自平衡开启
//   - 并网 (OnlineProcess) ：主站下发并网开始遥控 -> 自平衡停止 -> 切除大负荷/PV(关键PV失败直接失败) -> 通知主站 ReadySt -> 储能循环调压(最多6次/30s) -> 恢复负荷/PV -> 通知主站成功 + 自平衡完成
//
// 并发安全：通过 runningProcesses + sync.RWMutex 防止同一开关/微网流程重复触发。
//
// 关键状态上报：publishUploadMsg (主站遥信上送) + publishAlarmMsg (告警NATS)。
// 关键数据持久化：saveHistory (t_black_start_history 表，含 StepOne/SmallStepXxx/RestoreInfo 等)。
// =====================================================
type blackStartService struct {
	srv               srv_interface.Service
	xmlUtil           common.XmlModelUtil
	redisCli          *redis.Redis
	mqttCli           *mqttclient.Client
	natsCli           *message.NATSClient
	controllerService *controlService.ControlService
	timeout           int64
	setWaitTime       int64
	runningProcesses  map[string]bool // 记录正在执行的流程
	mu                sync.RWMutex    // 保护 runningProcesses 的读写锁
}

func newBlackStartService(srv srv_interface.Service) srv_interface.BlackStartService {
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis客户端失败：%v", err)
	}
	timeout := viper.GetInt64("microgrid.blackStart.time")
	setWaitTime := viper.GetInt64("microgrid.blackStart.setWaitTime")
	client, err := message.GetNATSClient()
	if err != nil {
		log.Errorf("获取NATS客户端失败：%v", err)
	}
	return &blackStartService{
		srv:               srv,
		xmlUtil:           common.XmlModelUtil{},
		redisCli:          redisCli,
		mqttCli:           mqttclient.Cli,
		natsCli:           client,
		controllerService: controlService.GetControlService(),
		timeout:           timeout,
		setWaitTime:       setWaitTime,
		runningProcesses:  make(map[string]bool),
	}
}

const (
	COLON                  = ":"                      //冒号
	MaxOnlineRetryTimes    = 6                        //并网失败最大重试次数
	MaxConstructRetryTimes = 3                        //构网失败最大重试次数
	SwitchOn               = 1                        //开关合闸
	SwitchOff              = 0                        //开关分闸
	YkCode                 = "YkCode"                 //遥控操作码
	Operator               = "@@DISPATCH@@"           //遥控操作人
	BlackStartOffGrid      = "BlackStartOffGrid"      //黑启动离网
	BlackStartOnGrid       = "BlackStartOnGrid"       //黑启动并网
	MGCoordCtl             = "MGCoordCtl"             // MG协调控制
	BreakerType            = 10007                    // 断路器类型
	codeYKReq              = "YKReq"                  // 遥控消息code
	codeYKRsp              = "YKRsp"                  // 遥控消息code
	codeYXCHG              = "YXCHG"                  // 遥信变位Code
	GridConnStartCtl       = ":GridConn_StartCtl"     // 并网启动遥控点
	YxUploadTopic          = "PW_GRID_ACQ_YX"         // 上送主站遥信点mq主题
	ZNYFK_ACQ_YX           = "ZNYFK_ACQ_YX"           // 发送遥信变位mq主题
	ZNYFK_ALARMMESSAGE_REV = "ZNYFK_ALARMMESSAGE_REV" // 发送遥信告警Nats主题
	//1为成功，0为调控失败，-1为超时，-2为切除关键光伏失败
	YkReasonTimeOut = "超时" // 遥控操作超时原因
	ControlSuccess  = 1
	ControlFailed   = 0
	ControlTimeout  = -1
	ControlKeyPv    = -2

	// 设备类型常量
	EquipmentTypeBreaker       = 10007 // 断路器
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
	CtrlTypeYTFloat = 0 // 遥调浮点数
	CtrlTypeYX      = 2 // 遥信

	// 遥控值常量
	CtrlValueOpen          = 1     // 开启/合闸
	CtrlValueClose         = 0     // 关闭/分闸
	CtrlValueConstruct     = 3     // 构网值
	ConstructInitVoltage   = 400.0 // 构网初始化电压值 400v
	ConstructInitFrequency = 50.0  //构网初始化频率值
	ConstructInitPower     = 1.0   //构网初始化功率

	// 遥测遥信质量常量
	QualityGood = 1 // 质量好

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
)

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
	db := b.srv.Store().GetGORMDB()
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
				b.srv.BlackStartService().OnlineProcess(ctx, powerAreaMrid)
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
	result := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", microgridMrid).Where("equipment_type = ?", EquipmentTypeBreaker).Where("aggregate = ?", SwitchOn).First(&equipmentEntity)
	if result.Error != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到设备")
	}
	return &black_strat.InitialDataVO{
		EquipmentMrid: equipmentEntity.Mrid,
		EquipmentName: equipmentEntity.Name,
		OutTime:       int(b.timeout),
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

func (b *blackStartService) OfflineProcess(c context.Context, switchMrid string) {
	// 检查流程是否已经在运行中,避免遥信抖动重复执行
	b.mu.Lock()
	if b.runningProcesses[switchMrid] {
		b.mu.Unlock()
		log.Infof("开关 %s 的离网流程已在执行中，跳过重复执行", switchMrid)
		return
	}
	// 标记流程开始执行
	b.runningProcesses[switchMrid] = true
	b.mu.Unlock()

	// 确保流程结束后清理标记
	defer func() {
		b.mu.Lock()
		delete(b.runningProcesses, switchMrid)
		b.mu.Unlock()
		// 捕获并处理 panic
		if r := recover(); r != nil {
			// 打印 panic 问题
			log.Errorf("OnlineProcess 发生 panic: %v, stack: %s", r, debug.Stack())
		}
	}()

	//离网流程发起
	if switchMrid == "" {
		return
	}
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
	// 2. 黑启动校验条件：检查并网开关状态是否恢复，以及电压是否正常
	ok := b.checkSwitchOfflineCondition(c, switchMrid)
	if !ok {
		return
	}
	//如果达到触发条件开始黑启动流程
	//初始化黑启动历史记录载体
	history := &tblackstarthistory.TBlackStartHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		FeederMrid:    feederMrid,
		MicrogridMrid: powerAreaMrid,
		TaskType:      "OFFGRID",
	}
	// ========== 步骤1：故障开始推送 ==========
	//组装故障开始消息并且发送给前端
	startMsg := b.newOffStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, true)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, startMsg); !mqRes {
		log.Errorf("mqtt发布黑启动开始消息失败:%v", mqRes)
	}
	history.StepOne = b.marshalMust(startMsg)
	// ========== 步骤2：并网开关断开后所有设备自动脱扣断电，无需手动切除大负荷/PV。 ==========
	// 此处仅推送"切除完成"的前端动画消息，用于前端状态推进。
	cutMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartCutOff, constant.BlackStartConstruct, true)
	history.SmallStepOne = b.marshalMust(cutMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, cutMsg); !mqRes {
		log.Errorf("mqtt发布黑启动切除大负荷消息失败:%v", mqRes)
	}
	log.Infof("切除大负荷成功")
	//开始调用储能构网控制指令
	// ========== 步骤3：储能构网 ==========
	//组装构网开始消息并且发送给前端
	cngwMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartConstruct, constant.BlackStartRecover, false)
	var cngwReqInfo []*black_strat.CngwReq
	cngwReqType := ControlSuccess
	cngwSuccess, controlRes, infoCngw := b.CngwControl(c, powerAreaMrid, 1, &cngwReqType, cngwReqInfo)
	cngwMsg.Success = cngwSuccess
	if !cngwSuccess {
		cngwMsg.NextStep = constant.BlackStartReport
		history.GwInfo = b.marshalIndentMust(infoCngw)
		history.SmallStepTwo = b.marshalMust(cngwMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, cngwMsg); !mqRes {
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
		reportMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartReport, "", true)
		history.SmallStepFour = b.marshalMust(reportMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, reportMsg); !mqRes {
			log.Errorf("mqtt发布黑启动报告消息失败:%v", mqRes)
		}
		//推送消息给主站并产生告警
		b.publishUploadMsg(controller, status)
		//发送告警消息
		b.publishAlarmMsg(controller, status)
		//持久化历史记录
		b.saveHistory(c, history)
		return
	}
	history.GwInfo = b.marshalIndentMust(infoCngw)
	history.SmallStepTwo = b.marshalMust(cngwMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, cngwMsg); !mqRes {
		log.Errorf("mqtt发布储能构网控制指令消息失败:%v", mqRes)
	}
	log.Infof("调用储能构网控制指令成功")
	// ========== 步骤4：恢复负荷与光伏 ==========
	restoreInfo, restoreSuccess := b.RestorePowerAndPv(c, *equipmentEntity.PowerAreaMrid, BlackStartOffGrid)
	restoreMsg := b.newOffGridMsg(equipmentEntity, constant.BlackStartRecover, "", restoreSuccess)
	history.SmallStepThree = b.marshalMust(restoreMsg)
	history.RestoreInfo = b.marshalIndentMust(restoreInfo)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_OFFGRID, 0, false, restoreMsg); !mqRes {
		log.Errorf("mqtt发布黑启动恢复负荷与光伏消息失败:%v", mqRes)
	}
	//通知主站黑启动成功
	b.publishUploadMsg(controller, constant.BlackStartSuccess)
	// 最终持久化整条记录
	b.saveHistory(c, history)
	//离网成功,黑启动完成，通知自平衡开启
	b.PublishBlackStartState(*equipmentEntity.PowerAreaMrid, BlackStartOffGrid, api.StepFinish)
	log.Infof("离网流程判断结束")
}
func (b *blackStartService) OnlineProcess(c context.Context, microgridMrid string) {
	// 检查流程是否已经在运行中,避免遥信抖动重复执行
	b.mu.Lock()
	if b.runningProcesses[microgridMrid] {
		b.mu.Unlock()
		log.Infof("微网 %s 的并网流程已在执行中，跳过重复执行", microgridMrid)
		return
	}
	// 标记流程开始执行
	b.runningProcesses[microgridMrid] = true
	b.mu.Unlock()

	// 确保流程结束后清理标记
	defer func() {
		b.mu.Lock()
		delete(b.runningProcesses, microgridMrid)
		b.mu.Unlock()
		// 捕获并处理 panic
		if r := recover(); r != nil {
			// 打印 panic 错误日志
			log.Errorf("OnlineProcess 发生 panic: %v, stack: %s", r, debug.Stack())
		}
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

	powerAreaMrid := *equipmentEntity.PowerAreaMrid
	if equipmentEntity.FeederMrid == nil || *equipmentEntity.FeederMrid == "" {
		log.Errorf("%s设备馈线未配置！请检查配置！", switchMrid)
		b.publishAlarmConfigMsg(equipmentEntity, switchMrid+"并网启动异常：馈线未配置！请检查配置！")
		return
	}
	//通知自平衡停止定时
	b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepStart)
	feederMrid := *equipmentEntity.FeederMrid
	//初始化并网历史记录载体
	history := &tblackstarthistory.TBlackStartHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		FeederMrid:    feederMrid,
		MicrogridMrid: microgridMrid,
		TaskType:      "ONGRID",
	}
	// ========== 步骤1：并网开始推送 ==========
	startMsg := b.newOnStartGridMsg(equipmentEntity, constant.FaultBegins, constant.BlackStartCutOff, true, 0, 0)
	history.StepOne = b.marshalMust(startMsg)
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, startMsg); !mqRes {
		log.Errorf("mqtt发布并网开始消息失败,switchMrid:%s err:%v", switchMrid, err)
	}
	// ========== 步骤2：切除大负荷与分布式电源 ==========
	cutOffInfo, cutSuccess := b.CutOffHeavyLoads(c, microgridMrid, BlackStartOnGrid)
	cutMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartCutOff, constant.BlackStartTiaoYa, cutSuccess, 0, 0)
	history.CutOffInfo = b.marshalIndentMust(cutOffInfo)
	//只有当关键分布式光伏切除失败时这一步才失败
	if cutSuccess {
		log.Infof("切除大负荷与光伏成功,并网开关:%s", switchMrid)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, cutMsg); !mqRes {
			log.Errorf("mqtt发布并网切除大负荷与光伏消息失败,switchMrid:%s err:%v", switchMrid, err)
		}
	} else {
		log.Infof("切除大负荷与光伏失败,switchMrid:%s", switchMrid)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, cutMsg); !mqRes {
			log.Errorf("mqtt发布并网切除大负荷与光伏消息失败,switchMrid:%s err:%v", switchMrid, err)
		}
		history.SmallStepOne = b.marshalMust(cutMsg)
		//通知主站切除失败
		b.publishUploadMsg(controller, constant.GridConnFailKeyDGSt)
		//发送告警消息
		b.publishAlarmMsg(controller, constant.GridConnFailKeyDGSt)
		//持久化历史记录
		b.saveHistory(c, history)
		//通知自平衡并网失败继续自平衡
		b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFailure)
		return
	}
	history.SmallStepOne = b.marshalMust(cutMsg)
	// 步骤3前置：发布遥信 GridConnStartReadySt(1) 给主站，告知"微网协调控制器已就绪可开始调压并网"。
	log.Infof("开始调用储能调压控制迭代流程,微网:%s", microgridMrid)
	b.publishUploadMsg(controller, constant.GridConnStartReadySt)
	// ========== 步骤3：储能循环调压 ==========
	b.runVoltageAdjustLoop(c, equipmentEntity, controller, history, powerAreaMrid, microgridMrid)
	b.newYxResetMsg(controller.Mrid, constant.GridConnStartReadySt, AlarmValueInactive) // 遥信复归
}

// runVoltageAdjustLoop 并网调压迭代循环
// 流程：
//  1. 计算当前压差率 dU/rate
//  2. 若 rate <= AllowedVoltageDiff(0.05)，跳过调压直接进入延时
//  3. 若 rate > 阈值，下发调压遥调指令
//  4. 延时 5s 后查询并网开关位置（getSwitchPosition）
//  5. 合闸成功 -> 进入步骤4恢复负荷/PV
//  6. 合闸失败 -> 最多重试 6 次（5s * 6 = 30s），仍失败则上报并网失败
//     储能保护电压是340—440V，超过这个范围会自动触发过压或欠压保护
func (b *blackStartService) runVoltageAdjustLoop(c context.Context, equipmentEntity *tbaseequipment.TBaseEquipment, controller *tbaseequipment.TBaseEquipment, history *tblackstarthistory.TBlackStartHistory, powerAreaMrid, microgridMrid string) {
	switchMrid := equipmentEntity.Mrid
	cntyType := ControlSuccess
	var cntyInfos []black_strat.CntyReq
	//最多重试 6 次（每次间隔 5s，共 30s），对应需求"30秒即重试6次"。
	//初始化数据让rate大于0.05，第一次进入会先计算压差率再决定是否调压
	for i := 1; i <= MaxOnlineRetryTimes; i++ {
		//计算压差率，决定是否需要调压
		dU, newRate := b.calcVoltageDiffRate(c, equipmentEntity.Mrid)
		skipAdjust := b.isVoltageDiffNormal(newRate)
		if skipAdjust {
			if i == 1 {
				//首次进入如果无需调控，记录日志，便于前端展示
				cntyMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartTiaoYa, constant.BlackStartDelay, false, i, newRate)
				history.SmallStepTwo = b.marshalMust(cntyMsg)
				if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, cntyMsg); !mqRes {
					log.Errorf("mqtt发布并网调压消息失败,switchMrid:%s", switchMrid)
				}
			}
			//压差在允许范围内，跳过调压直接进入延迟等待
			log.Infof("压差未超过允许范围，进入延时等待,switchMrid:%s", switchMrid)
		} else {
			//压差超出允许范围，执行调压操作
			cntyMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartTiaoYa, constant.BlackStartDelay, false, i, newRate)
			cntyRes, cntyReq := b.CntyControl(c, equipmentEntity, i, &cntyType)
			cntyInfos = append(cntyInfos, cntyReq...)
			if cntyRes {
				log.Infof("调用储能调压控制指令成功,switchMrid:%s", switchMrid)
				cntyMsg.Success = true
			} else {
				cntyMsg.Success = false
				log.Infof("调用储能调压控制指令失败,switchMrid:%s", switchMrid)
			}
			history.SmallStepTwo = b.marshalMust(cntyMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, cntyMsg); !mqRes {
				log.Errorf("mqtt发布并网调压消息失败,switchMrid:%s", switchMrid)
			}
		}

		delayMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartDelay, constant.BlackStartJudge, true, i, newRate)
		// 等待5s
		waitDur := 5 * time.Second
		log.Infof("等待%s", waitDur)

		// 使用安全的延迟处理，支持上下文取消
		if !SafeSleepWithCancel(c, waitDur) {
			//如果延迟被取消，则记录历史
			history.GwInfo = b.marshalIndentMust(cntyInfos)
			b.saveHistory(c, history)
			b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFailure)
			return
		}
		history.SmallStepThree = b.marshalMust(delayMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, delayMsg); !mqRes {
			log.Errorf("mqtt发布并网延迟消息失败,switchMrid:%s", switchMrid)
		}
		swPos := b.getSwitchPosition(c, switchMrid)
		judgeMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartJudge, "", false, i, newRate)
		judgeMsg.ResultI = i
		judgeMsg.ResultYc = dU
		//如果并网成功则进入恢复负荷与分布式光伏并且跳出循环
		if swPos == SwitchOn {
			log.Infof("并网成功,switchMrid:%s", switchMrid)
			judgeMsg.Success = true
			judgeMsg.NextStep = constant.BlackStartRecover
			history.SmallStepFour = b.marshalMust(judgeMsg)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, judgeMsg); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
			// ========== 步骤4：恢复负荷与光伏 ==========
			log.Infof("开始恢复大负荷与电源,switchMrid:%s", switchMrid)
			restoreInfo, restoreSuccess := b.RestorePowerAndPv(c, microgridMrid, BlackStartOnGrid)
			restoreMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartRecover, "", restoreSuccess, i, newRate)
			history.SmallStepFive = b.marshalMust(restoreMsg)
			history.RestoreInfo = b.marshalIndentMust(restoreInfo)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, restoreMsg); !mqRes {
				log.Errorf("mqtt发布并网恢复消息失败,switchMrid:%s", switchMrid)
			}
			history.GwInfo = b.marshalIndentMust(cntyInfos)
			//通知主站并网成功并且存盘
			b.publishUploadMsg(controller, constant.GridConnStartSuccessSt)
			b.saveHistory(c, history)
			//通知自平衡并网成功停止自平衡
			b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFinish)
			return
		}
		judgeMsg.Success = false
		//如果重试次数达到最大值则发送并网失败请求
		if i >= MaxOnlineRetryTimes {
			history.SmallStepFour = b.marshalMust(judgeMsg)
			judgeMsg.NextStep = constant.BlackStartReport
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, judgeMsg); !mqRes {
				log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
			}
			log.Infof("并网失败, 重试达到最大次数%d, 发送并网失败请求,switchMrid:%s", MaxOnlineRetryTimes, switchMrid)
			reportMsg := b.newOnGridMsg(equipmentEntity, constant.BlackStartReport, "", false, i, newRate)
			history.SmallStepSix = b.marshalMust(reportMsg)
			//根据cntyType设置不同的状态，控制超时和控制失败
			status := constant.GridConnStartFailedSt
			switch cntyType {
			case ControlTimeout:
				status = constant.GridConnFailTimeoutSt
			case ControlKeyPv:
				status = constant.GridConnFailKeyDGSt
			}
			//通知主站并网失败并且存盘
			b.publishUploadMsg(controller, status)
			//发送告警消息
			b.publishAlarmMsg(controller, status)
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, reportMsg); !mqRes {
				log.Errorf("mqtt发布并网报告消息失败,switchMrid:%s", switchMrid)
			}
			history.GwInfo = b.marshalIndentMust(cntyInfos)
			b.saveHistory(c, history)
			//通知自平衡并网失败继续自平衡
			b.PublishBlackStartState(powerAreaMrid, BlackStartOnGrid, api.StepFailure)
			return
		}

		//根据压差率判断下一步操作
		if b.isVoltageDiffNormal(newRate) {
			log.Infof("压差未超过允许范围，进入延时等待,switchMrid:%s", switchMrid)
			judgeMsg.NextStep = constant.BlackStartDelay
		} else {
			log.Infof("压差超过允许范围，继续调压流程,switchMrid:%s", switchMrid)
			judgeMsg.NextStep = constant.BlackStartTiaoYa
		}
		history.SmallStepFour = b.marshalMust(judgeMsg)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID, 0, false, judgeMsg); !mqRes {
			log.Errorf("mqtt发布并网判断消息失败,switchMrid:%s", switchMrid)
		}
	}
}

// CutOffHeavyLoads 切除大负荷与分布式电源（光伏/沼气）
func (b *blackStartService) CutOffHeavyLoads(c context.Context, microgridMrid string, stepPrefix string) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, microgridMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	// 1. 切除大负荷
	if len(bigPowerAndPv.BigPower) > 0 {
		log.Infof("开始切除大负荷")
		for _, area := range bigPowerAndPv.BigPower {
			success, totalPower := b.execCutLoadArea(c, area, stepPrefix, true, microgridMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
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
			success, totalPower, keyDGStillAlive := b.execCutPvArea(c, area, stepPrefix, true, microgridMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")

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
func (b *blackStartService) RestorePowerAndPv(c context.Context, microgridMrid string, stepPrefix string) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, microgridMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	// 1. 恢复大负荷
	if len(bigPowerAndPv.BigPower) > 0 {
		log.Infof("开始恢复大负荷")
		for _, area := range bigPowerAndPv.BigPower {
			success, totalPower := b.execCutLoadArea(c, area, stepPrefix, false, microgridMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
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
			success, totalPower, _ := b.execCutPvArea(c, area, stepPrefix, false, microgridMrid)
			area.TotalPower = totalPower
			area.Success = success
			if success {
				area.Status = "success"
			} else {
				area.Status = "fail"
			}
			area.OperateTime = time.Now().Format("2006-01-02 15:04:05")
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
func (b *blackStartService) CngwControl(c context.Context, microgridMrid string, i int, cngwReqType *int, cngwReq []*black_strat.CngwReq) (bool, int, []*black_strat.CngwReq) {
	//查询微网下所有构网型储能10014设备类型
	var storageEquipments []*tbaseequipment.TBaseEquipment
	err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", EquipmentTypeEnergyStorage).
		Find(&storageEquipments).Error
	if err != nil || storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询微网下所有储能设备类型为空, microgridMrid:%s", microgridMrid)
		return false, 0, cngwReq
	}
	for ; i <= MaxConstructRetryTimes; i++ {
		var storageKeys = make([]string, 0)
		ykRes := true
		//通知前端构网结果
		gwReq := &black_strat.CngwReq{
			Code:          constant.UBLACKSTART_Construct,
			MicrogridMrid: microgridMrid,
			Step:          constant.BlackStartConstructDetail,
			ResultI:       i,
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		//组装构网指令遥调参数
		var tyInfo model.SetpointReqInfo
		reqInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		var tyDatas []model.SetpointReqData
		//储能构网是遥调指令
		//下发运行模式/初始电压400v/初始功率1w/初始频率50hz
		for _, storageEquipment := range storageEquipments {
			log.Infof("开始调用储能构网控制指令，设备: %s, microgridMrid:%s", storageEquipment.Name, microgridMrid)
			// 1. 下发运行模式
			var tyDataVSG model.SetpointReqData
			tyDataVSG.Type = CtrlTypeYT
			tyDataVSG.MRID = storageEquipment.Mrid + COLON + constant.StorageConstructCmd
			tyDataVSG.IntValue = CtrlValueConstruct
			tyDatas = append(tyDatas, tyDataVSG)
			// 2. 下发初始电压
			var tyDataV model.SetpointReqData
			tyDataV.Type = CtrlTypeYTFloat
			tyDataV.MRID = storageEquipment.Mrid + COLON + constant.StorageTiaoYaCmd
			tyDataV.DecValue = ConstructInitVoltage
			tyDatas = append(tyDatas, tyDataV)
			// 3. 下发初始频率
			var tyDataF model.SetpointReqData
			tyDataF.Type = CtrlTypeYTFloat
			tyDataF.MRID = storageEquipment.Mrid + COLON + constant.StorageFSet
			tyDataF.DecValue = ConstructInitFrequency
			tyDatas = append(tyDatas, tyDataF)
			// 4. 下发初始功率
			var tyDataP model.SetpointReqData
			tyDataP.Type = CtrlTypeYTFloat
			tyDataP.MRID = storageEquipment.Mrid + COLON + constant.StoragePSet
			tyDataP.DecValue = ConstructInitPower
			tyDatas = append(tyDatas, tyDataP)
			storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageVSGMOD)
			storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		}
		//先判断储能是否通信正常
		data1Map, err := utils.HPipGetData2Map(c, b.redisCli.Client, storageKeys)
		if err != nil {
			log.Errorf("获取储能构网遥信数据失败: %v, microgridMrid:%s", err, microgridMrid)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
			}
			continue
		}
		//标识通信状态
		var commStatusFailed = true
		for _, storageEquipment := range storageEquipments {
			//检查构网结果,遥信状态只要有一个不成功就返回失败
			vsg, res := utils.ParseYxIntValue(data1Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
			if vsg == AlarmValueActive || !res {
				// 遥信状态只要有一个通信异常就返回失败
				commStatusFailed = false
				break
			}
		}
		if !commStatusFailed {
			log.Errorf("储能构网通信异常, microgridMrid:%s", microgridMrid)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
			}
			continue
		}
		tyInfo.ReqInfo = reqInfo
		tyInfo.Data = tyDatas
		syn := b.controllerService.SendSetCmdSyn(tyInfo)
		if syn != nil {
			log.Infof("微网：%s储能构网遥调请求结果: %v", microgridMrid, syn.Success)
			gwReq.Reason = fmt.Sprintf("微网：%s储能构网遥调请求结果: %s", microgridMrid, syn.Reason)
			if syn.Reason == "" || syn.Success {
				*cngwReqType = ControlSuccess
			} else if syn.Reason == YkReasonTimeOut {
				*cngwReqType = ControlTimeout
			} else {
				*cngwReqType = ControlFailed
			}
		}
		// 等待TimeOut（提前配置的时间）
		// 1. 等待预设遥信上送时间避免间隔太短遥信未上送
		waitDur := time.Duration(b.setWaitTime) * time.Second
		log.Infof("等待储能启动%s", waitDur)
		// 使用安全的延迟处理，支持上下文取消
		if !SafeSleepWithCancel(c, waitDur) {
			return false, *cngwReqType, cngwReq
		}
		//下发下发开机遥控指令（PowOn_Off 点，Value=1 表示 PowOn 开机）
		var powerOnInfos []model.CtrlReqData
		for _, storageEquipment := range storageEquipments {
			powerOnInfos = append(powerOnInfos, model.CtrlReqData{
				MRID:  storageEquipment.Mrid + COLON + constant.StorageShutdownCmd,
				Value: CtrlValueOpen,
				Type:  CtrlTypeYK,
			})
		}
		// 组装遥控报文
		//发送储能开机指令
		var ykReq model.CtrlReqInfo
		ykReq.Code = YkCode
		ykReq.Operator = Operator
		ykReq.UUID = utils.GenerateSnowflakeIDStr()
		ykReq.Time = time.Now().UnixMilli()
		ykReq.Data = powerOnInfos
		syn = b.controllerService.SendPwYkCmdSyn(c, ykReq)
		//如果遥控失败了，不用继续回查了直接下一次重试
		if syn == nil {
			gwReq.Success = false
			cngwReq = append(cngwReq, gwReq)
			*cngwReqType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
				log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
			}
			continue
		} else if !syn.Success {
			gwReq.Success = false
			cngwReq = append(cngwReq, gwReq)
			if syn.Reason == YkReasonTimeOut {
				*cngwReqType = ControlTimeout
				if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
					log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
				}
				continue
			} else {
				*cngwReqType = ControlFailed
				if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
					log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
				}
				continue
			}
		}

		data2Map, err := utils.HPipGetData2Map(c, b.redisCli.Client, storageKeys)
		if err != nil {
			log.Errorf("获取储能构网遥信数据失败: %v, microgridMrid:%s", err, microgridMrid)
		}
		for _, storageEquipment := range storageEquipments {
			//检查构网结果,遥信状态只要有一个不成功就返回失败
			vsg, res := utils.ParseYxIntValue(data2Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageVSGMOD)
			if vsg != SwitchOn || !res {
				ykRes = false
				if *cngwReqType == ControlSuccess {
					*cngwReqType = ControlFailed
				}
			}
		}
		gwReq.Success = ykRes
		cngwReq = append(cngwReq, gwReq)
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_Construct, 0, false, gwReq); !mqRes {
			log.Errorf("mqtt发布储能构网消息失败, microgridMrid:%s err:%v", microgridMrid, err)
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
func (b *blackStartService) CntyControl(c context.Context, equipmentEntity *tbaseequipment.TBaseEquipment, i int, cntyType *int) (bool, []black_strat.CntyReq) {
	//查询馈线下所有储能10014设备类型
	var cntyInfo []black_strat.CntyReq
	var storageEquipments []*tbaseequipment.TBaseEquipment
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", equipmentEntity.PowerAreaMrid).Where("equipment_type = ?", 10014).Find(&storageEquipments)
	if storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询馈线下所有储能设备类型为空")
		return false, cntyInfo
	}
	powerAreaMrid := ""
	if equipmentEntity.PowerAreaMrid != nil {
		powerAreaMrid = *equipmentEntity.PowerAreaMrid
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
		Step:          constant.BlackStartTiaoYaDetail,
		ResultI:       i,
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
		ResultRate:    rate,
		ResultUg:      du,
	}
	var storageKeys = make([]string, 0)
	for _, storageEquipment := range storageEquipments {
		storageKeys = append(storageKeys, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		ugRes := b.convertUg(c, storageEquipment.Mrid, du)
		log.Infof("下发调压指令，设备: %s, 压差值: %v, 调压值: %v", storageEquipment.Name, du, ugRes)
		//储能保护电压是340—440V
		inRange := b.isStorageVoltageInRange(ugRes)
		if !inRange {
			log.Errorf("设备: %s, 调压值: %v 超出允许范围，无法发调压指令", storageEquipment.Name, ugRes)
			continue
		}
		var tyData model.SetpointReqData
		tyData.Type = CtrlTypeYTFloat
		tyData.MRID = storageEquipment.Mrid + COLON + constant.StorageTiaoYaCmd
		tyData.DecValue = ugRes
		tyDatas = append(tyDatas, tyData)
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
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, err)
		}
		return false, cntyInfo
	}
	//标识通信状态
	var commStatusFailed = true
	for _, storageEquipment := range storageEquipments {
		//检查构网结果,遥信状态只要有一个不成功就返回失败
		vsg, res := utils.ParseYxIntValue(data1Map, common_config.T_DT_YX+storageEquipment.Mrid+COLON+constant.StorageCommStatus)
		if vsg == AlarmValueActive || !res {
			// 遥信状态只要有一个通信异常就返回失败
			commStatusFailed = false
			break
		}
	}
	if !commStatusFailed {
		log.Errorf("储能构网通信异常, 微网控制器:%s", equipmentEntity.Name)
		cntyRes.Reason = "储能构网通信异常"
		cntyRes.Success = false
		cntyInfo = append(cntyInfo, cntyRes)
		*cntyType = ControlFailed
		if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, err)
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
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, err)
		}
		return false, cntyInfo
	}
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
			log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, syn.Reason)
		}
		return false, cntyInfo
	} else if !syn.Success {
		cntyRes.Success = false
		cntyRes.Reason = syn.Reason
		cntyInfo = append(cntyInfo, cntyRes)
		if syn.Reason == YkReasonTimeOut {
			*cntyType = ControlTimeout
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
				log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, syn.Reason)
			}
			return false, cntyInfo
		} else {
			*cntyType = ControlFailed
			if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
				log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, syn.Reason)
			}
			return false, cntyInfo
		}
	}
	cntyRes.Success = true
	cntyRes.Reason = "遥调成功"
	if mqRes := utils.MqttPublishJSON(b.mqttCli, constant.UBLACKSTART_ONGRID_ADJUST, 0, false, cntyRes); !mqRes {
		log.Errorf("mqtt发布储能调压消息失败, microgridMrid:%s err:%v", powerAreaMrid, syn.Reason)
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
	var radioArea []*tbaseradioarea.TBaseRadioArea
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid in (?)", areas).Find(&radioArea)
	if radioArea == nil || len(radioArea) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置台区！")
	}
	bigPowerAndPv := &black_strat.BigPowerAndPv{}
	bigPowerAndPv.FeederMrid = powerArea.FeederMrid
	bigPowerAndPv.MicrogridMrid = mrid
	bigPowerList := make([]*black_strat.BigPowerVO, 0)
	pvList := make([]*black_strat.PvVO, 0)
	for _, value := range radioArea {
		//查询所有大负荷用户（用户级别为7）
		var bigPowerUser []*tbaseelectricityuser.TBaseElectricityUser
		err := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("radio_area_mrid = ?", value.Mrid).Where("grade = ?", UserGradeBigLoad).Find(&bigPowerUser).Error
		if err != nil {
			log.Errorf("台区：%s，查询大负荷用户异常: %v", value.Name, err)
			continue
		}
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
		var pvZqUser []*tbaseelectricityuser.TBaseElectricityUser
		err = b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("radio_area_mrid = ?", value.Mrid).Where("type in (?)", []int64{UserTypePhotovoltaic, UserTypeBiogas, UserTypeWindPower}).Find(&pvZqUser).Error
		if err != nil {
			log.Errorf("台区：%s，查询光伏用户异常: %v", value.Name, err)
			continue
		}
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
func (b *blackStartService) newOffStartGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool) *black_strat.OffGridMQReq {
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
func (b *blackStartService) newOffGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool) *black_strat.OffGridMQReq {
	return &black_strat.OffGridMQReq{
		Code:          constant.UBLACKSTART_OFFGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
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
func (b *blackStartService) newUploadMsg(equip *tbaseequipment.TBaseEquipment, reason string) (api.GridAcqMq, api.YxChangeWrapper) {
	var gridAcqMq api.GridAcqMq
	var yxChange api.YxChangeWrapper
	gridAcqMq.Code = codeYXCHG
	var data []api.ItemData
	data = append(data, api.ItemData{
		Mrid:    equip.Mrid + ":" + reason,
		Value:   1,
		Quality: QualityGood,
		Time:    time.Now().UnixMilli(),
	})
	gridAcqMq.Data = data
	yxChange.Code = codeYXCHG
	yxChange.Time = time.Now().UnixMilli()
	yxChange.Data = append(yxChange.Data, &api.Item{
		Mrid:    equip.Mrid + ":" + reason,
		Quality: QualityGood,
		Value:   AlarmValueActive,
	})
	return gridAcqMq, yxChange
}

// 遥信复归
func (b *blackStartService) newYxResetMsg(mrid, reason string, value int) bool {
	var yxChange api.YxChangeWrapper
	yxChange.Code = codeYXCHG
	yxChange.Time = time.Now().UnixMilli()
	yxChange.Data = append(yxChange.Data, &api.Item{
		Mrid:    mrid + ":" + reason,
		Quality: QualityGood,
		Value:   value,
	})
	return utils.MqttPublishJSON(b.mqttCli, ZNYFK_ACQ_YX, 0, false, yxChange)
}

// newOnStartGridMsg 构造统一离网MQ开始消息结构体
func (b *blackStartService) newOnStartGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool, resI int, resYc float64) *black_strat.OnGridMQReq {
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
func (b *blackStartService) newOnGridMsg(equip *tbaseequipment.TBaseEquipment, step, nextStep string, success bool, resI int, resYc float64) *black_strat.OnGridMQReq {
	now := time.Now()
	return &black_strat.OnGridMQReq{
		Code:          constant.UBLACKSTART_ONGRID,
		MicrogridMrid: *equip.PowerAreaMrid,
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
func (b *blackStartService) checkSwitchOfflineCondition(c context.Context, switchMrid string) bool {
	keySwitchPos := constant.T_DT_YX + switchMrid + COLON + constant.SwitchPos
	keySwitchVoltage := constant.T_DT_YC + switchMrid + COLON + constant.SwitchVoltage
	keys := []string{keySwitchPos, keySwitchVoltage}
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
	if err != nil {
		log.Errorf("获取遥信遥测数据异常: %v", err)
		return false
	}

	switchPos, res := utils.ParseYxIntValue(valueMap, keySwitchPos)
	if !res {
		log.Errorf("解析遥信值异常: %v", err)
		return false
	}
	switchVoltage, res := utils.ParseYcFloatValue(valueMap, keySwitchVoltage)
	if !res {
		log.Errorf("解析遥测值异常: %v", err)
		return false
	}
	if switchPos == SwitchOn {
		log.Infof("%s设备已闭合,故障已恢复", switchMrid)
		return false
	}
	if switchVoltage > 0 {
		log.Infof("%s设备电压正常,请检查故障是否恢复", switchMrid)
		return false
	}
	return true
}

// saveHistory 统一保存黑启动历史记录
func (b *blackStartService) saveHistory(c context.Context, record *tblackstarthistory.TBlackStartHistory) {
	now := time.Now()
	record.RecordTime = now.Format("2006-01-02 15:04:05")
	record.RecordTimeUnix = now.UnixMilli()
	db := b.srv.Store().GetGORMDB().WithContext(c)
	err := db.Model(&tblackstarthistory.TBlackStartHistory{}).Create(record).Error
	if err != nil {
		log.Errorf("保存黑启动历史记录异常: %v", err)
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
func (b *blackStartService) getSwitchPosition(c context.Context, switchMrid string) int64 {
	key := constant.T_DT_YX + switchMrid + COLON + constant.SwitchPos
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, []string{key})
	if err != nil {
		log.Errorf("获取开关位置遥信值异常: %v", err)
		return -1
	}
	val, res := utils.ParseYxIntValue(valueMap, key)
	if !res {
		log.Errorf("switchMrid: %s 解析遥信值异常: %v", switchMrid, err)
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
	keyUm := constant.T_DT_YC + gridMrid + COLON + constant.Um //10kV微网侧电压
	keys := []string{keyUx, keyUm}
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
	if err != nil {
		log.Errorf("计算压差电压数据失败: %v", err)
		return 0, 0
	}
	uxValue, resUx := utils.ParseYcFloatValue(valueMap, keyUx)
	umValue, resUm := utils.ParseYcFloatValue(valueMap, keyUm)
	if !resUx || !resUm {
		log.Errorf("解析遥测值异常: Ux=%v, Um=%v", resUx, resUm)
		return 0, 0
	}
	// 单位防御：检测电压单位并进行转换
	// Ux: 通常为10kV级，如果>VoltageThreshold则认为是V单位，需转为kV
	convertedUxValue := uxValue
	if math.Abs(uxValue) > VoltageThreshold { // 如果uxValue大于阈值，假设它是V单位，转换为kV
		convertedUxValue = uxValue / 1000
	}
	// Um: 可能是V单位，如果>VoltageThreshold则认为是V单位，需转为kV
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
func (b *blackStartService) convertUg(c context.Context, mrid string, du float64) float64 {
	keyUg := constant.T_DT_YC + mrid + COLON + constant.Ug
	valueMap, err := utils.HPipGetData2Map(c, b.redisCli.Client, []string{keyUg})
	if err != nil {
		log.Errorf("获取400V储能母线电压异常: %v", err)
		return 0
	}
	ugValue, resUg := utils.ParseYcFloatValue(valueMap, keyUg)
	if !resUg {
		log.Errorf("解析400V储能母线电压异常: %v", err)
		return 0
	}
	// dU 在 calcVoltageDiffRate 中是 kV 量纲，此处 Ug 是 V（400V母线），
	// 故需要 ×1000 单位换算后再相加，得到 V 量纲的调压目标值。
	return ugValue + du*1000
}

// 判断压差是否符合正常区间，正负AllowedVoltageDiff 之间为正常压差
func (b *blackStartService) isVoltageDiffNormal(newRate float64) bool {
	return newRate <= AllowedVoltageDiff
}

// ===================== 内部私有辅助方法 =====================

// execCutLoadArea 执行单个分区负荷投切
// isCut true=切除 false=恢复
func (b *blackStartService) execCutLoadArea(c context.Context, area *black_strat.BigPowerVO, stepPrefix string, isCut bool, microgridMrid string) (bool, float64) {
	var breakKeys []string
	for _, user := range area.ElectricityUser {
		if user.BreakerMrid == "" {
			log.Infof("用户 %s 断路器MRID为空，跳过", user.ElectricityUserName)
			continue
		}
		tag := constant.T_DT_YC + user.BreakerMrid + COLON + constant.BreakerTotw
		breakKeys = append(breakKeys, tag)
	}
	// 查询用户实时功率遥测
	redisData, err := utils.HPipGetData2Map(c, b.redisCli.Client, breakKeys)
	if err != nil {
		log.Errorf("查询用户实时功率遥测数据失败: %v", err)
		return false, 0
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
	for _, user := range area.ElectricityUser {
		if user.BreakerMrid == "" {
			continue
		}
		log.Infof("操作负荷用户: %s", user.ElectricityUserName)
		//组装遥控指令
		tag := constant.T_DT_YC + user.BreakerMrid + COLON + constant.BreakerTotw
		val, _ := utils.ParseYcFloatValue(redisData, tag)
		totalPower += val
		// 根据操作类型设置遥控值
		ctrlValue := CtrlValueClose // 默认分闸/断开
		if !isCut {                 // 如果是恢复操作，则合闸
			ctrlValue = CtrlValueOpen
		}
		ctrlDatas = append(ctrlDatas, model.CtrlReqData{
			MRID:  user.BreakerMrid + ":" + cmd,
			Value: float64(ctrlValue),
			Type:  CtrlTypeYK,
		})
	}
	// 组装遥控报文
	var ykReq model.CtrlReqInfo
	ykReq.Code = YkCode
	ykReq.Operator = Operator
	ykReq.UUID = utils.GenerateSnowflakeIDStr()
	ykReq.Time = time.Now().UnixMilli()
	ykReq.Data = ctrlDatas
	syn := b.controllerService.SendPwYkCmdSyn(c, ykReq)
	log.Infof("切除遥控结果：%v", syn)
	ykRes := true
	if syn == nil {
		ykRes = false
	} else {
		ykRes = syn.Success
	}
	// 推送前端MQ用于展示动画
	now := time.Now()
	mqReq := &black_strat.OffGridMQReq{
		Code:          UCode,
		MainStep:      MainStep,
		MicrogridMrid: microgridMrid,
		RadioAreaMrid: area.RadioAreaMrid,
		RadioAreaName: area.RadioAreaName,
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
func (b *blackStartService) execCutPvArea(c context.Context, area *black_strat.PvVO, stepPrefix string, isCut bool, microgridMrid string) (bool, float64, bool) {
	var totalPower float64
	hasKeyDG := false    // area 是否存在关键DG
	userFailCount := 0   // 用户级失败计数
	userKeyFail := false // 标记是否存在"关键DG用户失败"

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
		ok, reason, power := b.execUserPvCut(c, user, isCut, microgridMrid)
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
// 返回：
//   - ok: 该用户是否整体成功
//   - reason: 失败原因
//   - power: 该用户功率累计（仅切除场景用，恢复场景可忽略）
func (b *blackStartService) execUserPvCut(c context.Context, user *black_strat.BigElectricityUserVO, isCut bool, microgridMrid string) (bool, string, float64) {
	if user == nil {
		return true, "", 0
	}
	power := 0.0
	// 查该用户下的光伏台账
	var equipPv []*tbaseequipment.TBaseEquipment
	db := b.srv.Store().GetGORMDB().WithContext(c)
	if err := db.Where("electricity_user_mrid = ? AND equipment_type = ?", user.ElectricityUserMrid, EquipmentTypePhotovoltaic).Find(&equipPv).Error; err != nil {
		log.Errorf("用户:%s查询光伏设备失败:%v", user.ElectricityUserName, err)
		return false, "查询设备失败:" + err.Error(), 0
	}
	if len(equipPv) == 0 {
		//无设备视为成功（无需操作）
		return true, "", 0
	}

	// 累计功率    var power float64
	if isCut {
		var totKeys []string
		for _, eq := range equipPv {
			totKeys = append(totKeys, constant.T_DT_YC+eq.Mrid+COLON+constant.PvTotw)
		}
		redisData, err := utils.HPipGetData2Map(c, b.redisCli.Client, totKeys)
		if err != nil {
			log.Errorf("查询光伏设备功率遥测数据失败:%v", err)
		}
		for _, eq := range equipPv {
			tag := constant.T_DT_YC + eq.Mrid + COLON + constant.PvTotw
			val, _ := utils.ParseYcFloatValue(redisData, tag)
			power += val
		}
	}

	// 组装单用户遥控指令
	ctrlValue := CtrlValueClose
	if !isCut {
		ctrlValue = CtrlValueOpen
	}
	var ctrlDatas []model.CtrlReqData
	for _, eq := range equipPv {
		ctrlDatas = append(ctrlDatas, model.CtrlReqData{
			MRID:  eq.Mrid + COLON + constant.PvShutdownCmd,
			Value: float64(ctrlValue),
			Type:  CtrlTypeYK,
		})
	}
	var ykReq model.CtrlReqInfo
	ykReq.Code = YkCode
	ykReq.Operator = Operator
	ykReq.UUID = utils.GenerateSnowflakeIDStr()
	ykReq.Time = time.Now().UnixMilli()
	ykReq.Data = ctrlDatas

	syn := b.controllerService.SendPwYkCmdSyn(c, ykReq)
	if syn == nil {
		return false, "遥控无响应", power
	}
	if !syn.Success {
		return false, syn.Reason, power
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
		Where("equipment_type = ?", BreakerType).
		Where("aggregate = ?", SwitchOn).First(&gridConnectedSwitchs).Error
	if err != nil {
		log.Errorf("查询并网FTU开关失败: %v", err)
		return nil, err
	}
	return gridConnectedSwitchs, nil
}

// PublishBlackStartState 发布黑启动状态消息到MQTT,通知自平衡服务
func (b *blackStartService) PublishBlackStartState(microgridMrid, action, step string) {
	stateMsg := api.BlackStartStateMessage{
		Code:          "BLACK_START_STATE",
		MicrogridMrid: microgridMrid,
		Action:        action,
		Step:          step,
		Timestamp:     time.Now().UnixMilli(),
		Source:        api.MessageSourceBlackStart,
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
func (b *blackStartService) publishUploadMsg(controller *tbaseequipment.TBaseEquipment, status string) {
	uploadMsg, yxChangeMsg := b.newUploadMsg(controller, status)
	if err := utils.MqttPublishJSON(b.mqttCli, YxUploadTopic, 0, false, uploadMsg); !err {
		log.Errorf("mqtt发布主站遥信上送消息失败:%v", err)
	}
	if err := utils.MqttPublishJSON(b.mqttCli, ZNYFK_ACQ_YX, 0, false, yxChangeMsg); !err {
		log.Errorf("mqtt发布本地遥信变更消息失败:%v", err)
	}
}

// 发送调控异常告警消息
func (b *blackStartService) publishAlarmMsg(controller *tbaseequipment.TBaseEquipment, status string) {
	var mridKey = controller.Mrid + COLON + status
	var yx tscadayx.TScadaYx
	if err := b.srv.Store().GetGORMDB().Model(&tscadayx.TScadaYx{}).Where("mrid = ?", mridKey).First(&yx).Error; err != nil {
		log.Errorf("查询遥信数据失败: %v", err)
		return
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
	data.MridType = SwitchOn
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
	data.Desc = yx.Name
	data.AlarmSaveFlag = AlarmSaveFlag
	data.Time = time.Now().UnixMilli()
	data.PublishFlag = AlarmPublishFlag
	alarmMsg.Data = data
	if publishJSON := utils.NatsPublishJSON(b.natsCli, ZNYFK_ALARMMESSAGE_REV, alarmMsg); !publishJSON {
		log.Errorf("nats发布告警消息失败:%v", publishJSON)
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
	data.MridType = SwitchOn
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
		log.Errorf("nats发布告警消息失败:%v", publishJSON)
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
