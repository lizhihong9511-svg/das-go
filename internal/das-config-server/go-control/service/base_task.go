package service

import (
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"log"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// YKTask 遥控任务接口
type YKTask interface {
	Run()
	SetTaskInfo(info *model.YKTaskInfo)
	GetTaskInfo() *model.YKTaskInfo
	SetRedisUtil(redisUtil *redis.Client)
	SetMQTTProducer(mqttProducer *mqtt.Client)
	SetLockInfo(lockInfo model.YKLockInfo)
	GetRunStatus() model.YKTaskRunStatus
	SetRunStatus(status model.YKTaskRunStatus)
	SendToGWProxy(result model.YKRspResult, reason string)
	SetTaskManager(taskManager *YKTaskListManager)
	SetPointLocker(pointLocker *YKPointLocker)
	// GetEffectiveMRIDs 返回任务实际需要操作的遥控点 mrid 列表
	// 单点任务返回 TaskInfo.YKData.MRID；批量同发任务返回 TaskInfo.BatchYKData 中的全部 mrid。
	GetEffectiveMRIDs() []string
}

// BaseTask 基础任务结构
type BaseTask struct {
	TaskInfo     *model.YKTaskInfo
	RedisUtil    *redis.Client
	MQTTProducer *mqtt.Client
	runStatus    atomic.Int32
	StartTime    int64
	IsDirectCtrl bool
	LockInfo     model.YKLockInfo
	TaskManager  *YKTaskListManager
	PointLocker  *YKPointLocker
}

// SetTaskInfo 设置任务信息
func (bt *BaseTask) SetTaskInfo(info *model.YKTaskInfo) {
	bt.TaskInfo = info
}

// GetEffectiveMRIDs 返回任务实际需要操作的遥控点 mrid 列表
//   - 单点任务：TaskInfo.YKData.MRID
//   - 批量同发任务：TaskInfo.BatchYKData 中的所有 mrid
//
// 注意：批量同发任务的 TaskInfo.YKData 为空（真实遥控点存放在 BatchYKData），
// 因此加锁 / 锁定校验 / 锁过期检测 / 提交失败回滚等场景都必须使用本方法，
// 而不能直接读取 TaskInfo.YKData.MRID，否则批量任务会退化为"对空 mrid 操作"。
func (bt *BaseTask) GetEffectiveMRIDs() []string {
	if bt == nil || bt.TaskInfo == nil {
		return nil
	}
	if len(bt.TaskInfo.BatchYKData) > 0 {
		mrids := make([]string, 0, len(bt.TaskInfo.BatchYKData))
		for _, data := range bt.TaskInfo.BatchYKData {
			if data.MRID != "" {
				mrids = append(mrids, data.MRID)
			}
		}
		return mrids
	}
	if bt.TaskInfo.YKData.MRID != "" {
		return []string{bt.TaskInfo.YKData.MRID}
	}
	return nil
}

// GetTaskInfo 获取任务信息
func (bt *BaseTask) GetTaskInfo() *model.YKTaskInfo {
	return bt.TaskInfo
}

// SetRedisUtil 设置Redis工具
func (bt *BaseTask) SetRedisUtil(redisUtil *redis.Client) {
	bt.RedisUtil = redisUtil
}

// SetMQTTProducer 设置MQTT生产者
func (bt *BaseTask) SetMQTTProducer(mqttProducer *mqtt.Client) {
	bt.MQTTProducer = mqttProducer
}

// SetLockInfo 设置锁定信息
func (bt *BaseTask) SetLockInfo(lockInfo model.YKLockInfo) {
	bt.LockInfo = lockInfo
}

// SetDirectCtrl 设置是否为直接控制
func (bt *BaseTask) SetDirectCtrl(direct bool) {
	bt.IsDirectCtrl = direct
}

// SetTaskManager 设置任务管理器
func (bt *BaseTask) SetTaskManager(taskManager *YKTaskListManager) {
	bt.TaskManager = taskManager
}

// SetPointLocker 设置遥控点锁定器
func (bt *BaseTask) SetPointLocker(pointLocker *YKPointLocker) {
	bt.PointLocker = pointLocker
}

// SetStartTime 设置任务开始时间
func (bt *BaseTask) SetStartTime(startTime int64) {
	bt.StartTime = startTime
}

// CleanupAfterTask 任务执行后的清理操作
// 参照 Java CtrlTask.run() 末尾逻辑：
// - 非遥控预置：移除任务队列 + 清除锁定
// - 遥控预置失败时：移除任务队列 + 清除锁定
//
// 按 GetEffectiveMRIDs() 逐点清理，兼容单点与批量同发（设点）任务
func (bt *BaseTask) CleanupAfterTask(resultReason *model.YKResultReason) {
	if bt.TaskInfo == nil {
		return
	}
	mrids := bt.GetEffectiveMRIDs()
	if len(mrids) == 0 {
		return
	}
	ykType := bt.TaskInfo.YKType

	// 除遥控预置外,全部业务执行完后,主动将监听队列中的与该点相关的所有任务都移除
	// 遥控预置: 如果失败了,需要及时清空锁定信息,否则下一次没法马上继续进行预置操作
	needCleanup := ykType != model.Select ||
		resultReason == nil || resultReason.YKResult != model.YKRspResultSuccess
	if !needCleanup {
		return
	}

	for _, mrid := range mrids {
		if bt.TaskManager != nil {
			bt.TaskManager.RemoveYKTaskByMRID(mrid)
		}
		if bt.PointLocker != nil {
			bt.PointLocker.DelLockInfo(mrid)
		}
	}
}

// CheckParameters 检查参数
func (bt *BaseTask) CheckParameters() bool {
	if bt.TaskInfo == nil {
		return false
	}
	if bt.RedisUtil == nil {
		return false
	}
	if bt.MQTTProducer == nil {
		return false
	}
	return true
}

// SaveYKRecord 保存遥控操作记录到数据库
func (bt *BaseTask) SaveYKRecord(ykRecordInfo *model.THistoryOperate) bool {
	if ykRecordInfo == nil {
		log.Println("遥控记录信息为空，跳过保存")
		return true
	}

	// 获取数据库实例（使用项目公共组件）
	gormDB, err := datasource.GetDataSourceManager().GetInstance("config")
	if err != nil {
		log.Printf("获取数据库实例失败: %v", err)
		return false
	}

	// 转换为达梦数据库模型
	dmRecord := &t_history_operate.THistoryOperate{
		Id:                  generateHistoryOperateID(), // 手动生成ID（达梦数据库不支持自增）
		Mrid:                ykRecordInfo.MRID,
		Name:                ykRecordInfo.Name,
		Type:                ykRecordInfo.Type,
		TypeText:            ykRecordInfo.TypeText,
		SmallType:           ykRecordInfo.SmallType,
		Value:               ykRecordInfo.Value,
		SmallTypeText:       ykRecordInfo.SmallTypeText,
		Result:              ykRecordInfo.Result,
		Params:              ykRecordInfo.Params,
		Reason:              ykRecordInfo.Reason,
		Operator:            ykRecordInfo.Operator,
		Time:                ykRecordInfo.Time,
		Content:             ykRecordInfo.Content,
		EquipmentMrid:       ykRecordInfo.EquipmentMrid,
		SubregionMrid:       ykRecordInfo.SubregionMrid,
		StationMrid:         ykRecordInfo.StationMrid,
		FeederMrid:          ykRecordInfo.FeederMrid,
		PowerAreaMrid:       ykRecordInfo.PowerAreaMrid,
		RadioAreaMrid:       ykRecordInfo.RadioAreaMrid,
		ElectricityUserMrid: ykRecordInfo.ElectricityUserMrid,
		GraphId:             ykRecordInfo.GraphId,
		GraphName:           ykRecordInfo.GraphName,
		EquipmentType:       ykRecordInfo.EquipmentType,
		EquipmentSmallType:  ykRecordInfo.EquipmentSmallType,
	}

	// 使用GORM的Create方法保存记录（达梦公共组件）
	if err := gormDB.Create(dmRecord).Error; err != nil {
		log.Printf("保存遥控操作记录失败: %v, 记录: %+v", err, ykRecordInfo)
		return false
	}

	log.Printf("遥控操作记录保存成功, MRID: %s, 操作人: %s, 结果: %d",
		ykRecordInfo.MRID, ykRecordInfo.Operator, ykRecordInfo.Result)
	return true
}

// GetOperDesc 获取操作描述
func (bt *BaseTask) GetOperDesc() string {
	switch bt.TaskInfo.YKType {
	case model.Select:
		if bt.IsDirectCtrl {
			return "直控-预置"
		}
		return "选控-预置"
	case model.Execute:
		if bt.IsDirectCtrl {
			return "直控-执行"
		}
		return "选控-执行"
	case model.Directctrl:
		return "直控"
	case model.Cancel:
		return "取消"
	case model.PWCallYx:
		return "总召遥信"
	case model.PWCallYc:
		return "总召遥测"
	case model.PWParamGet:
		return "参数查询"
	case model.PWParamSet:
		return "参数设置"
	case model.PWParamActivate:
		return "参数激活"
	case model.PWParamCancel:
		return "撤销参数设置"
	case model.Setpoint:
		return "设点"
	default:
		return "未知操作"
	}
}

// GenYKRecordInfo 生成遥控记录信息
// GenYKRecordInfo 生成遥控记录信息（与 Java: YKTask.genYKRecordInfo 对应）
func (bt *BaseTask) GenYKRecordInfo(ykCfg *model.TScadaYk, ykRspResult *model.YKResultReason) *model.THistoryOperate {
	if bt.TaskInfo == nil {
		return nil
	}

	// 确定操作结果
	result := model.OperateResultRequest // -1 请求
	if ykRspResult != nil {
		switch ykRspResult.YKResult {
		case model.YKRspResultSuccess:
			result = model.OperateResultSuccess // 1 成功
		case model.YKRspResultTimeout:
			result = model.OperateResultTimeout // 2 超时
		default:
			result = model.OperateResultFailed // 0 失败
		}
	}

	// chenfuqing 20230414: 直控时,不需要生成预置操作记录,除非预置出现异常（失败或超时）
	if bt.IsDirectCtrl && bt.TaskInfo.YKType == model.Select {
		if result == model.OperateResultRequest || result == model.OperateResultSuccess {
			return nil // 为空说明不需要生成操作记录
		}
	}

	ykRecordInfo := &model.THistoryOperate{
		Result:   int(result),
		Operator: bt.TaskInfo.Operator,
		Time:     time.Now().UnixMilli(),
	}

	if ykRspResult != nil {
		ykRecordInfo.Reason = ykRspResult.Reason
	}

	// 设置MRID和参数（与 Java 304-322 对应）
	switch bt.TaskInfo.YKType {
	case model.PWCallYx, model.PWCallYc, model.PWParamGet, model.PWParamSet, model.PWParamActivate, model.PWParamCancel:
		switch data := bt.TaskInfo.PwBaseData.(type) {
		case model.PWCallReqData:
			ykRecordInfo.MRID = data.DeviceId
			ykRecordInfo.Params = joinMapKeys(data.Paras)
			ykRecordInfo.Value = joinMapValues(data.Paras)
		case model.PWParamReqData:
			ykRecordInfo.MRID = data.DeviceId
			ykRecordInfo.Params = joinMapKeys(data.Paras)
			ykRecordInfo.Value = joinMapValues(data.Paras)
		case model.PWBaseData:
			ykRecordInfo.MRID = data.DeviceId
			ykRecordInfo.Params = joinMapKeys(data.Paras)
			ykRecordInfo.Value = joinMapValues(data.Paras)
		}
	default:
		if bt.TaskInfo.YKData.MRID != "" {
			ykRecordInfo.MRID = bt.TaskInfo.YKData.MRID
			parts := strings.Split(bt.TaskInfo.YKData.MRID, ":")
			if len(parts) > 1 {
				ykRecordInfo.Params = parts[1]
			}
			ykRecordInfo.Value = fmt.Sprintf("%d", int(bt.TaskInfo.YKData.Value))
		}
	}

	// 获取设备MRID（与 Java 297-347 对应）
	equipmentMrid := ""
	switch bt.TaskInfo.YKType {
	case model.PWCallYx, model.PWCallYc, model.PWParamGet, model.PWParamSet, model.PWParamActivate, model.PWParamCancel:
		switch data := bt.TaskInfo.PwBaseData.(type) {
		case model.PWCallReqData:
			equipmentMrid = data.DeviceId
		case model.PWParamReqData:
			equipmentMrid = data.DeviceId
		case model.PWBaseData:
			equipmentMrid = data.DeviceId
		}
	default:
		if bt.TaskInfo.YKData.EquipmentMRID != "" {
			equipmentMrid = bt.TaskInfo.YKData.EquipmentMRID
		} else if bt.TaskInfo.YKData.MRID != "" {
			parts := strings.Split(bt.TaskInfo.YKData.MRID, ":")
			if len(parts) > 0 {
				equipmentMrid = parts[0]
			}
		}
	}
	if equipmentMrid == "" && ykCfg != nil {
		equipmentMrid = ykCfg.EquipmentMrid
	}

	// 查询设备信息并填充关联字段（与 Java 348-369 对应）
	name := ""
	equipmentName := ""
	if bt.TaskInfo.YKData.Name != "" {
		name = bt.TaskInfo.YKData.Name
	}
	if name == "" && ykCfg != nil {
		name = ykCfg.Name
	}
	if equipmentMrid != "" && bt.RedisUtil != nil {
		baseTemp, _ := bt.RedisUtil.GetTBaseEquipment(equipmentMrid)
		if baseTemp != nil {
			ykRecordInfo.EquipmentMrid = equipmentMrid
			ykRecordInfo.SubregionMrid = baseTemp.SubregionMrid
			ykRecordInfo.StationMrid = baseTemp.StationMrid
			ykRecordInfo.FeederMrid = baseTemp.FeederMrid
			ykRecordInfo.PowerAreaMrid = baseTemp.PowerAreaMrid
			ykRecordInfo.RadioAreaMrid = baseTemp.RadioAreaMrid
			ykRecordInfo.ElectricityUserMrid = baseTemp.ElectricityUserMrid
			ykRecordInfo.EquipmentType = baseTemp.EquipmentType
			ykRecordInfo.EquipmentSmallType = baseTemp.EquipmentSmallType
			equipmentName = baseTemp.Name

			// 查询设备所属图形
			if baseTemp.FeederMrid != "" {
				feeder, _ := bt.RedisUtil.GetTBaseFeeder(baseTemp.FeederMrid)
				if feeder.MonitorGraph != "" {
					ykRecordInfo.GraphId = feeder.MonitorGraph
					ykRecordInfo.GraphName = feeder.Name + "单线图"
				}
			}
		}
	}
	if name == "" {
		name = equipmentName
	}
	ykRecordInfo.Name = name

	// 确定操作类型（与 Java 371-472 对应）
	operateType := -1
	switch bt.TaskInfo.YKType {
	case model.Cancel:
		if bt.TaskInfo.Code == config.YkCodeYtReq {
			operateType = int(model.OperateTypeYTCancel)
		} else {
			operateType = int(model.OperateTypeYKCancel)
		}
	case model.Select:
		if bt.IsDirectCtrl {
			if bt.TaskInfo.Code == config.YkCodeYtReq {
				operateType = int(model.OperateTypeYTDirectSelect)
			} else {
				operateType = int(model.OperateTypeYKDirectSelect)
			}
		} else {
			if bt.TaskInfo.Code == config.YkCodeYtReq {
				operateType = int(model.OperateTypeYTSelect)
			} else {
				operateType = int(model.OperateTypeYKSelect)
			}
		}
	case model.Execute:
		if bt.IsDirectCtrl {
			if bt.TaskInfo.Code == config.YkCodeYtReq {
				operateType = int(model.OperateTypeYTDirectExecute)
			} else {
				operateType = int(model.OperateTypeYKDirectExecute)
			}
		} else {
			if bt.TaskInfo.Code == config.YkCodeYtReq {
				operateType = int(model.OperateTypeYTExecute)
			} else {
				operateType = int(model.OperateTypeYKExecute)
			}
		}
	case model.CancelManset:
		operateType = int(model.OperateTypeCancelManset)
	case model.Manset:
		operateType = int(model.OperateTypeManset)
	case model.CancelHangtag:
		operateType = int(model.OperateTypeCancelHangtag)
	case model.Hangtag:
		operateType = int(model.OperateTypeHangtag)
	case model.Setpoint:
		operateType = int(model.OperateTypeSetpoint)
	case model.Fangwu:
		operateType = int(model.OperateTypeFangwu)
	case model.ManualReset:
		operateType = int(model.OperateTypeManualReset)
	case model.PWCallYx:
		operateType = int(model.OperateTypeCALLYx)
	case model.PWCallYc:
		operateType = int(model.OperateTypeCALLYc)
	case model.PWParamGet:
		operateType = int(model.OperateTypePWParamGet)
	case model.PWParamSet:
		operateType = int(model.OperateTypePWParamSet)
	case model.PWParamActivate:
		operateType = int(model.OperateTypePWParamActivate)
	case model.PWParamCancel:
		operateType = int(model.OperateTypePWParamCancel)
	}

	ykRecordInfo.Type = operateType
	ykCommonUtil := util.NewYKCommonUtil()
	operation := ykCommonUtil.GetOperateTypeDesc(operateType)
	ykRecordInfo.TypeText = operation // 操作大类文本值（此前遗漏，导致落库 typeText 为空）

	// 生成操作内容（与 Java 475-508 对应）
	content := ""
	isCtrlReqData := bt.TaskInfo.YKData.MRID != "" || bt.TaskInfo.YKData.Name != ""
	if isCtrlReqData && bt.TaskInfo.YKType != model.Cancel {
		// 从内存库读取遥控术语配置信息
		ykType := 0
		if ykCfg != nil {
			ykType = ykCfg.ControlType
		}
		strGlossary := ""
		ykGlossary, _ := bt.RedisUtil.GetTScadaYkGlossary(ykType, int(bt.TaskInfo.YKData.Value))
		if ykGlossary == nil {
			if bt.TaskInfo.YKData.Value == 1 {
				strGlossary = "控合"
			} else {
				strGlossary = "控分"
			}
		} else {
			strGlossary = ykGlossary.Term
		}
		content = operation + ":" + strGlossary
	} else {
		content = operation
	}
	content += "-" + result.Desc() // 如：选控-预置：控合-成功
	ykRecordInfo.Content = content

	return ykRecordInfo
}

// GetRunStatus 获取任务运行状态
func (bt *BaseTask) GetRunStatus() model.YKTaskRunStatus {
	return model.YKTaskRunStatus(bt.runStatus.Load())
}

// SetRunStatus 设置任务运行状态
func (bt *BaseTask) SetRunStatus(status model.YKTaskRunStatus) {
	bt.runStatus.Store(int32(status))
}

// SendToGWProxy 发送结果到网关代理
func (bt *BaseTask) SendToGWProxy(result model.YKRspResult, reason string) {
	if bt.TaskInfo == nil {
		log.Printf("遥控响应结果发送失败！原因：taskInfo is null!")
		return
	}

	// 根据任务信息生成响应信息
	rspInfo := NewRspInfoFactory().CreateRspInfo(bt.TaskInfo, result.Value(), reason)
	if rspInfo == nil {
		log.Printf("遥控响应结果发送失败！原因：rspInfo is null!")
		return
	}

	// 根据响应实体类型路由到对应的主题和标签（预留，不执行实际发送）
	bt.sendRspInfoToGWProxy(rspInfo)
}

// sendRspInfoToGWProxy 根据响应实体类型判断转换并预留发送
// 参照 Java GWProxyMQProducer.sendMsg 实现
func (bt *BaseTask) sendRspInfoToGWProxy(rspInfo model.RspInfoCarrier) {
	var dest string
	switch r := rspInfo.(type) {
	case *model.CtrlRspInfo:
		dest = config.MqTopicControlRespond + ":" + config.MqTagControl
		log.Printf("预留发送遥控响应结果到主题: %s, uuid=%s, code=%s", dest, r.UUID, r.Code)
		bt.handleCtrlRspInfo(r)
	case *model.PWCallRspInfo:
		dest = config.MqTopicControlRespond + ":" + config.MqTagPwcall
		log.Printf("预留发送配网总召响应结果到主题: %s, uuid=%s, code=%s", dest, r.UUID, r.Code)
		bt.handlePWCallRspInfo(r)
	case *model.PWParamRspInfo:
		dest = config.MqTopicControlRespond + ":" + config.MqTagPwparam
		log.Printf("预留发送配网参数响应结果到主题: %s, uuid=%s, code=%s", dest, r.UUID, r.Code)
		bt.handlePWParamRspInfo(r)
	}

	// TODO: 这里实际已废弃
	log.Printf("遥控 '%s' 响应结果已准备就绪，待发送到网关代理: dest=%s", bt.TaskInfo.Code, dest)
}

// resolveDeviceId 把遥控响应中的 mrid（下发时可能已被改写成二次设备 mrid）还原成一次设备 mrid。
//
// 与 Java ControlMQConsumer 的"二次转一次"语义等价，但实现不查库、不做 parent_mrid 反查：
// 下发前 ControlService.resolvePwYkData 已把原始一次设备 mrid 记进 CtrlReqData.EquipmentMRID，
// 该字段随请求透传到 TaskInfo（YKData / TwoYkData / BatchYKData 中），这里按响应 mrid 匹配取回。
//
// 相比 Java 的 eq(parent_mrid, id).get(0) 反查：
//   - 不会因"一个二次设备挂多台一次设备"而取错（反查只能靠数据库返回顺序猜）；
//   - SCU 控制自身、一次设备无 parentMrid 的场景也能返回真实一次设备（Java 为 ""）。
//
// 回退策略：取响应 mrid 冒号前半段。该值在 SCU/无二次设备场景下本身就是一次设备 mrid，
// 与改造前行为一致；仅在既有调用方未经过 resolvePwYkData 时才会退回二次设备 mrid。
func (bt *BaseTask) resolveDeviceId(rspMrid string) string {
	if rspMrid == "" {
		return ""
	}

	if bt.TaskInfo != nil {
		ykData := bt.TaskInfo.YKData
		twoYkData := bt.TaskInfo.TwoYkData

		// 单点任务：下发的 mrid 就是 YKData.MRID；双遥控任务的响应 mrid 同样是双遥控点 mrid
		if rspMrid == ykData.MRID {
			if ykData.EquipmentMRID != "" {
				return ykData.EquipmentMRID
			}
			// 双遥控点与真实下发的遥控点同属一台一次设备，互为兜底
			if bt.TaskInfo.IsTwoYk && twoYkData.EquipmentMRID != "" {
				return twoYkData.EquipmentMRID
			}
		}
		// 双遥控点：真正下发的 mrid 取自双遥控配置，与 YKData.MRID 不同
		if rspMrid == twoYkData.MRID && rspMrid != "" {
			if twoYkData.EquipmentMRID != "" {
				return twoYkData.EquipmentMRID
			}
			if ykData.EquipmentMRID != "" {
				return ykData.EquipmentMRID
			}
		}
		// 批量同发：逐点匹配
		for _, data := range bt.TaskInfo.BatchYKData {
			if data.MRID == rspMrid && data.EquipmentMRID != "" {
				return data.EquipmentMRID
			}
		}
	}

	if idx := strings.Index(rspMrid, ":"); idx > 0 {
		return rspMrid[:idx]
	}
	return rspMrid
}

// handleCtrlRspInfo 处理遥控响应并推送给前端
// 参照 Java ControlMQConsumer.handleMsg 实现
func (bt *BaseTask) handleCtrlRspInfo(rspInfo *model.CtrlRspInfo) {
	if rspInfo == nil || len(rspInfo.Data) == 0 {
		log.Printf("【遥控响应】消息中的data为空！过滤掉！ uuid=%s, code=%s", rspInfo.UUID, rspInfo.Code)
		return
	}

	/*将结果存放到内存库中,以便随时获取*/
	tmpControlResultList := make([]model.TmpControlResult, 0)
	for _, ctrlRspData := range rspInfo.Data {
		// 将二次设备转一次设备：从任务上下文取回下发前记录的一次设备 mrid
		deviceId := bt.resolveDeviceId(ctrlRspData.MRID)

		// 保存临时控制结果到Redis
		tmpResultKey := fmt.Sprintf("%s:%s:%s", config.RedisKeyTmpControlResult, rspInfo.UUID, ctrlRspData.MRID)
		tmpResult := model.TmpControlResult{
			UUID:     rspInfo.UUID,
			Mrid:     ctrlRspData.MRID,
			DeviceId: deviceId,
			Result:   ctrlRspData.Result,
			Reason:   ctrlRspData.Reason,
			FaultId:  rspInfo.FaultId,
			Type:     ctrlRspData.Type,
		}
		if err := bt.RedisUtil.SetObjectWithTTL(tmpResultKey, tmpResult, config.TmpResultExpireTime); err != nil {
			log.Printf("保存临时控制结果到Redis失败: %v", err)
		}

		tmpControlResultList = append(tmpControlResultList, tmpResult)
	}

	/*发送遥控响应到WEB界面*/
	if len(tmpControlResultList) > 0 {
		resultData := model.ResultData{
			Code:    200,
			Msg:     "",
			Data:    tmpControlResultList,
			Success: true,
		}
		resultMsg, err := json.Marshal(resultData)
		if err != nil {
			log.Printf("序列化响应结果失败: %v", err)
			return
		}
		topic := "/UIOT/Yk/Response/" + rspInfo.UUID
		if err := bt.MQTTProducer.Publish(topic, string(resultMsg)); err != nil {
			log.Printf("推送遥控响应到前端失败: %v", err)
		} else {
			log.Printf("\n\n======> 推送前端 \u201c遥控\u201d 消息到topic=%s, payload:%s", topic, string(resultMsg))
		}
	}
}

// handlePWCallRspInfo 处理配网总召响应并推送给前端
// 参照 Java PWCallMQConsumer.handleMsg 实现
func (bt *BaseTask) handlePWCallRspInfo(rspInfo *model.PWCallRspInfo) {
	if rspInfo == nil {
		log.Printf("【配网总召响应】rspInfo 为空，过滤掉！")
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("【配网总召响应】消息中的data为空！过滤掉！ uuid=%s, code=%s", rspInfo.UUID, rspInfo.Code)
		return
	}

	/*将结果存放到内存库中,以便随时获取*/
	tmpResult := model.TmpPWResult{
		UUID:     rspInfo.UUID,
		DeviceId: rspInfo.Data.DeviceId,
		Result:   rspInfo.Data.Result,
		Reason:   rspInfo.Data.Reason,
		Time:     rspInfo.Time,
		Paras:    rspInfo.Data.PWBaseData.Paras,
	}
	tmpResultKey := fmt.Sprintf("%s:%s:%s", config.RedisKeyTmpPWResult, rspInfo.UUID, rspInfo.Data.DeviceId)
	if err := bt.RedisUtil.SetObjectWithTTL(tmpResultKey, tmpResult, config.TmpResultExpireTime); err != nil {
		log.Printf("保存临时配网结果到Redis失败: %v", err)
	}

	/*发送配网总召响应到WEB界面*/
	var resultData model.ResultData
	if config.YKRspResultSuccess == rspInfo.Result {
		resultData = model.ResultData{
			Code:    200,
			Msg:     "",
			Data:    rspInfo,
			Success: true,
		}
	} else {
		resultData = model.ResultData{
			Code:    500,
			Msg:     rspInfo.Reason,
			Data:    rspInfo,
			Success: false,
		}
	}
	resultMsg, err := json.Marshal(resultData)
	if err != nil {
		log.Printf("序列化配网总召响应结果失败: %v", err)
		return
	}
	topic := "/UIOT/PWCall/Response/" + rspInfo.UUID
	if err := bt.MQTTProducer.Publish(topic, string(resultMsg)); err != nil {
		log.Printf("推送配网总召响应到前端失败: %v", err)
	} else {
		log.Printf("\n\n======> 推送前端 \u201c配网总召\u201d 消息到topic=%s, payload:%s", topic, string(resultMsg))
	}
}

// handlePWParamRspInfo 处理配网参数响应并推送给前端
// 参照 Java PWParamMQConsumer.handleMsg 实现
func (bt *BaseTask) handlePWParamRspInfo(rspInfo *model.PWParamRspInfo) {
	if rspInfo == nil {
		log.Printf("【配网参数响应】rspInfo 为空，过滤掉！")
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("【配网参数响应】消息中的data为空！过滤掉！ uuid=%s, code=%s", rspInfo.UUID, rspInfo.Code)
		return
	}

	/*将结果存放到内存库中,以便随时获取*/
	tmpResult := model.TmpPWResult{
		UUID:     rspInfo.UUID,
		DeviceId: rspInfo.Data.DeviceId,
		Result:   rspInfo.Data.Result,
		Reason:   rspInfo.Data.Reason,
		Time:     rspInfo.Time,
		Paras:    rspInfo.Data.PWBaseData.Paras,
	}
	tmpResultKey := fmt.Sprintf("%s:%s:%s", config.RedisKeyTmpPWResult, rspInfo.UUID, rspInfo.Data.DeviceId)
	if err := bt.RedisUtil.SetObjectWithTTL(tmpResultKey, tmpResult, config.TmpResultExpireTime); err != nil {
		log.Printf("保存临时配网参数结果到Redis失败: %v", err)
	}

	/*发送配网参数相关响应到WEB界面*/
	var resultData model.ResultData
	if config.YKRspResultSuccess == rspInfo.Result {
		resultData = model.ResultData{
			Code:    200,
			Msg:     "",
			Data:    rspInfo,
			Success: true,
		}
	} else {
		resultData = model.ResultData{
			Code:    500,
			Msg:     rspInfo.Reason,
			Data:    rspInfo,
			Success: false,
		}
	}
	resultMsg, err := json.Marshal(resultData)
	if err != nil {
		log.Printf("序列化配网参数响应结果失败: %v", err)
		return
	}
	// MQTT 推送给前端（参照 Java mqttGateWay.sendToMqtt("/UIOT/Yt/Response/" + rspInfo.getUuid(), resultMsg)）
	topic := "/UIOT/Yt/Response/" + rspInfo.UUID
	if err := bt.MQTTProducer.Publish(topic, string(resultMsg)); err != nil {
		log.Printf("推送配网参数响应到前端失败: %v", err)
	} else {
		log.Printf("\n\n======> 推送前端 \u201c配网参数\u201d 消息到topic=%s, payload:%s", topic, string(resultMsg))
	}
}

// SendToJoinctrl 通过MQ将联动信息发送给联动服务
func (bt *BaseTask) SendToJoinctrl(ykCfg *model.TScadaYk) {
	if bt.TaskInfo == nil {
		log.Printf("联动信息发送失败！原因：taskInfo is nil!")
		return
	}
}

// CheckTagRights 检查是否挂牌且牌禁止控制操作
func (bt *BaseTask) CheckTagRights(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	if ykCfg == nil {
		reason := "挂牌禁控校验失败！原因：遥控点配置为空,无法判定挂牌禁控状态。"
		log.Printf("[CheckTagRights] ykCfg is nil!")
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return
	}

	equipmentMrid := ykCfg.EquipmentMrid
	if equipmentMrid == "" {
		reason := fmt.Sprintf("挂牌禁控校验失败！原因：遥控点 '%s' 关联设备号为空,无法判定挂牌禁控状态。", ykCfg.Description)
		log.Printf("[CheckTagRights] equipmentMrid is empty! ykCfg=%+v", ykCfg)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return
	}

	// 获取实时设备信息
	dtEquipment, err := bt.RedisUtil.GetTDtEquipment(equipmentMrid)
	if err != nil || dtEquipment == nil {
		reason := fmt.Sprintf("挂牌禁控校验失败！原因：取设备 '%s' 实时数据失败(防误判挂牌状态,采取 fail-closed)。", equipmentMrid)
		log.Printf("[CheckTagRights] dtEquipment is nil! mrid=%s err=%v", equipmentMrid, err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return
	}

	hangFlag := dtEquipment.HangFlag
	if hangFlag == "" {
		// 没挂牌：明确"未挂禁控牌",允许通过(原行为也是通过,语义不变)
		log.Printf("[CheckTagRights] hangFlag is empty,无挂牌。")
		resultReason.YKResult = model.YKRspResultSuccess
		resultReason.Reason = ""
		return
	}

	log.Printf("检查所挂牌的控制权限... 设备=%s hangFlag=%s", equipmentMrid, hangFlag)

	// 解析挂牌信息
	hangMrids := strings.Split(hangFlag, ",")
	for _, hangMrid := range hangMrids {
		// 查询标志牌信息
		tScadaTag, err := bt.RedisUtil.GetTScadaTag(hangMrid)
		if err != nil || tScadaTag == nil {
			// 取不到标签：fail-closed,拒绝放行,避免漏判禁控牌
			reason := fmt.Sprintf("挂牌禁控校验失败！原因：取标志牌 '%s' 数据失败(防误判挂牌禁控,采取 fail-closed)。", hangMrid)
			log.Printf("[CheckTagRights] tScadaTag nil/err! hangMrid=%s err=%v", hangMrid, err)
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return
		}
		if tScadaTag.CtrlForbidFlag == 1 { // FLAG_USE = 1
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "已被挂牌禁止控制！"
			return
		}
	}

	resultReason.YKResult = model.YKRspResultSuccess
	resultReason.Reason = ""
}

// CheckTwoYk 检查遥控点是否为双遥控点
func (bt *BaseTask) CheckTwoYk(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) *model.TScadaYk {
	// 如果是【非采集遥控点】,则判断是否为【双遥控点】
	if ykCfg.SourceType == config.SourceTypeNotCj {
		// 判断遥控点是否为【双遥控点】
		// 如果是双遥控点（该点存在于双遥控配置表中）,则根据界面的控分或控合操作选择,
		// 分别找到双遥控点配置表中的控分遥控点或控合遥控点,并将遥控值设为1,下发到前置采集服务进行遥控。
		twoYk, err := bt.RedisUtil.GetTScadaTwoYk(ykCfg.MRID)
		if err == nil && twoYk != nil {
			// 如果是双遥控点,则需要先对该双遥控点进行： 控1（off）、控0（on）允许操作条件校验
			if !bt.OffOnAllowCheck(ykCfg, resultReason) {
				return ykCfg
			}

			// 更新任务信息中的数据
			bt.TaskInfo.YKData.Name = ykCfg.Name
			// 仅在配置非空时覆盖，避免冲掉下发前记录的一次设备 mrid（响应阶段回填 deviceId 依赖它）
			if ykCfg.EquipmentMrid != "" {
				bt.TaskInfo.YKData.EquipmentMRID = ykCfg.EquipmentMrid
			}

			realYkMrid := "" // 真正下发的遥控点（控分点或控合点）
			operDesc := bt.TaskInfo.YKType.String()

			if int(bt.TaskInfo.YKData.Value) == 1 { // 控1（合）-则从双遥控配置中取出控1（合）的遥控点,下发到前置数采
				realYkMrid = twoYk.OnMRID
			} else if int(bt.TaskInfo.YKData.Value) == 0 { // 控0（分）-则从双遥控配置中取出控0（分）的遥控点,下发到前置数采
				realYkMrid = twoYk.OffMRID
			} else {
				errMsg := fmt.Sprintf("%s 失败！传入的遥控值 '%.0f' 不支持！", operDesc, bt.TaskInfo.YKData.Value)
				log.Printf("%s", errMsg) // (#17) 非常量格式串:errMsg 含 % 时输出错乱
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = errMsg
				return ykCfg
			}

			if realYkMrid != "" {
				// 获取真正的遥控配置
				realYkCfg, err := bt.RedisUtil.GetTScadaYk(realYkMrid)
				if err != nil || realYkCfg == nil {
					errMsg := fmt.Sprintf("%s 失败！从内存库获取【双遥控】下的遥控点配置信息失败！ 【双遥控点:%s】下【遥控点：%s】", operDesc, ykCfg.MRID, realYkMrid)
					log.Printf("%s", errMsg) // (#17) 非常量格式串:errMsg 含 % 时输出错乱
					resultReason.YKResult = model.YKRspResultFailed
					resultReason.Reason = errMsg
					return ykCfg
				}

				// 创建双遥控数据
				twoCtrlReqData := bt.TaskInfo.YKData
				twoCtrlReqData.MRID = realYkMrid
				twoCtrlReqData.Value = 1 // 双遥控下,不管是控分,控合,取出控0（分）/控1（合）遥控点后,下发的控制值都是1
				twoCtrlReqData.AfterValue = 1
				twoCtrlReqData.AssociateMridType = realYkCfg.AssociateMridType
				twoCtrlReqData.AssociateMrid = realYkCfg.AssociateMrid
				twoCtrlReqData.Name = realYkCfg.Name
				// 同理：配置为空时保留原值（双遥控点与真实遥控点同属一台一次设备）
				if realYkCfg.EquipmentMrid != "" {
					twoCtrlReqData.EquipmentMRID = realYkCfg.EquipmentMrid
				}

				bt.TaskInfo.TwoYkData = twoCtrlReqData
				bt.TaskInfo.IsTwoYk = true

				return realYkCfg
			}
		}
	}

	return ykCfg
}

// OffOnAllowCheck 控0、控1允许操作条件校验
func (bt *BaseTask) OffOnAllowCheck(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) bool {
	offAllow := ykCfg.OffAllow // mridType:mrid=value
	onAllow := ykCfg.OnAllow

	if offAllow == "" && onAllow == "" { // 空字符串表示未设置允许条件
		return true
	}

	log.Printf("开始【控0/控1】允许操作条件校验。【控0】允许操作条件:%s, 【控1】允许操作条件:%s", offAllow, onAllow)

	ctrlData := &bt.TaskInfo.YKData

	if int(ctrlData.Value) == 0 { // Off
		if offAllow != "" {
			log.Printf("开始【控0(分)】允许操作条件校验。")
			return bt.oneAllowCheck(true, offAllow, ykCfg, resultReason)
		}
	} else { // On
		if onAllow != "" {
			log.Printf("开始【控1(合)】允许操作条件校验。")
			return bt.oneAllowCheck(false, onAllow, ykCfg, resultReason)
		}
	}

	return true
}

// oneAllowCheck 允许操作条件（on/off）校验
func (bt *BaseTask) oneAllowCheck(isOff bool, allowExp string, ykCfg *model.TScadaYk, resultReason *model.YKResultReason) bool {
	onOffStr := "控1(合)"
	if isOff {
		onOffStr = "控0(分)"
	}

	parts := strings.Split(allowExp, "=")
	if len(parts) != 2 {
		reason := fmt.Sprintf("%s允许操作条件:%s 格式有误！", onOffStr, allowExp)
		log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return false
	}

	mridTypeMridParts := strings.Split(parts[0], ":")
	// 兼容 2 段（type:mrid）和 3 段（type:mrid:subtype）两种格式，与 Java 参考实现对齐
	if len(mridTypeMridParts) != 2 && len(mridTypeMridParts) != 3 {
		reason := fmt.Sprintf("%s允许操作条件:%s 格式有误！", onOffStr, allowExp)
		log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return false
	}

	mridType, err1 := strconv.Atoi(mridTypeMridParts[0])
	var mrid string
	if len(mridTypeMridParts) == 2 {
		mrid = mridTypeMridParts[1]
	} else {
		// 3 段：mridType:mrid:subtype
		mrid = mridTypeMridParts[1] + ":" + mridTypeMridParts[2]
	}
	value, err2 := strconv.Atoi(parts[1])

	if err1 != nil || err2 != nil {
		reason := fmt.Sprintf("%s允许操作条件:%s 格式有误!", onOffStr, allowExp)
		log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return false
	}

	// 遥信点
	if mridType == 1 { // MridType.YX.GetValue() = 1
		dtYx, err := bt.RedisUtil.GetTDtYx(mrid)
		if err != nil || dtYx == nil {
			reason := fmt.Sprintf("%s允许操作条件校验失败! 未找到点'%s'的内存库实时遥信数据！", onOffStr, mrid)
			log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return false
		}

		if int(dtYx.Value) != value {
			scadaYx, _ := bt.RedisUtil.GetTScadaYx(mrid)
			allowDescription := allowExp
			if scadaYx != nil {
				valueDesc := fmt.Sprintf("%d", value)
				// 获取遥信术语配置信息
				yxGlossary, _ := bt.RedisUtil.GetTScadaYxGlossary(int(scadaYx.Type), value)
				if yxGlossary != nil {
					valueDesc = yxGlossary.Term
				}
				allowDescription = fmt.Sprintf("%s=%s", scadaYx.Description, valueDesc)
			}

			reason := fmt.Sprintf("不满足%s允许操作条件：%s ", onOffStr, allowDescription)
			log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return false
		}
	} else if mridType == 3 { // MridType.LOGICAL.GetValue() = 3
		// 逻辑计算点
		dtCalc, err := bt.RedisUtil.GetTDtCalc(mrid)
		if err != nil || dtCalc == nil {
			reason := fmt.Sprintf("%s允许操作条件校验失败! 未找到点'%s'的内存库实时逻辑计算数据！", onOffStr, mrid)
			log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return false
		}

		if dtCalc.Value != nil && int(*dtCalc.Value) != value {
			tCalculation, _ := bt.RedisUtil.GetTCalculation(mrid)
			allowDescription := allowExp
			if tCalculation != nil {
				allowDescription = fmt.Sprintf("%s=%v", tCalculation.Description, value) // (#17) value 为数值,不能用 %s
			}

			reason := fmt.Sprintf("不满足%s允许操作条件：%s ", onOffStr, allowDescription)
			log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return false
		}
	} else {
		reason := fmt.Sprintf("%s允许操作条件:%s 格式有误! 不支持的点类型:%d！", onOffStr, allowExp, mridType)
		log.Printf("%s", reason) // (#17) 非常量格式串:reason 含 % 时输出错乱
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = reason
		return false
	}

	return true
}

// getCurrentTimestamp 获取当前时间戳
func getCurrentTimestamp() int64 {
	return time.Now().UnixNano() / 1000000 // 毫秒级时间戳
}

// joinMapKeys 将 map 的所有 key 用逗号连接（排序后，保证一致性）
func joinMapKeys(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

// joinMapValues 将 map 的所有 value 用逗号连接（按 key 排序后的顺序）
func joinMapValues(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	values := make([]string, 0, len(m))
	for _, k := range keys {
		values = append(values, formatParamValue(m[k]))
	}
	return strings.Join(values, ",")
}

// formatParamValue 把参数值格式化成操作记录里可直接阅读的文本
// 必要性：参数设置/查询的 paras 值是分类型对象 {type,decValue,intValue,floatValue,strValue}，
// 直接用 %v 会写成 "map[decValue:20 floatValue:0 intValue:0 strValue: type:0]"，
// 记录里看不出实际下发的数值；这里按 type 取对应字段，只保留真实值（如 "20"）。
// 非分类型值（总召等场景的普通标量）仍按 %v 输出，保持原行为。
func formatParamValue(v any) string {
	typed, ok := v.(map[string]any)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	rawType, hasType := typed["type"]
	if !hasType {
		return fmt.Sprintf("%v", v)
	}
	valueType, ok := toIntValue(rawType)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	switch valueType {
	case model.PWParamValueTypeInt:
		return fmt.Sprintf("%v", typed["intValue"])
	case model.PWParamValueTypeFloat:
		return fmt.Sprintf("%v", typed["floatValue"])
	case model.PWParamValueTypeStr:
		if s, ok := typed["strValue"].(string); ok {
			return s
		}
		return fmt.Sprintf("%v", typed["strValue"])
	default:
		// PWParamValueTypeDec 及未知类型：按小数取值
		return fmt.Sprintf("%v", typed["decValue"])
	}
}

// toIntValue 宽松整数转换
// 必要性：type 在直连构造时是 int，经 JSON/Redis 反序列化后是 float64，
// 统一成 int 再与枚举比较，避免两条链路取值不一致
func toIntValue(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case float32:
		return int(n), true
	case float64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0, false
		}
		return int(i), true
	}
	return 0, false
}

// generateHistoryOperateID 生成 t_history_operate 表的唯一ID
// 达梦数据库不支持标准自增，需要手动生成唯一ID
// 使用雪花算法保证唯一性
func generateHistoryOperateID() int64 {
	return utils.GenerateSnowflakeID()
}
