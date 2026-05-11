package service

import (
	"encoding/json"
	"errors"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
)

// AlarmService 告警服务RPC接口实现
// 对应Java: AlarmServiceImpl
type AlarmService struct {
	srv                   srv_interface.Service
	redisClient           *redis.Redis // DB0 - 实时告警数据
	managerRealAlarmInfo  *ManagerRealAlarmInfo
	managerInhibitionInfo *ManagerInhibitionInfo
	sendMQUtil            *utils.SendMQUtil
	historyAlarmService   srv_interface.HistoryAlarmService
	basicAlarmService     srv_interface.BasicAlarmService
}

// NewAlarmService 创建告警服务RPC实现实例
func NewAlarmService(srv srv_interface.Service) *AlarmService {
	// 获取Redis DB0实例
	redisMgr := datasource.GetRedisManager()
	var redisClient *redis.Redis

	if redisMgr != nil {
		var err error
		redisClient, err = redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
		}
	}

	return &AlarmService{
		srv:                   srv,
		redisClient:           redisClient,
		managerRealAlarmInfo:  NewManagerRealAlarmInfo(srv),
		managerInhibitionInfo: NewManagerInhibitionInfo(srv),
		sendMQUtil:            utils.NewSendMQUtil(),
		historyAlarmService:   srv.HistoryAlarmService(),
		basicAlarmService:     NewBasicAlarmService(srv),
	}
}

// SetAlarmInhibition 设置告警抑制
func (s *AlarmService) SetAlarmInhibition(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAlarmInhibition message: %s", jsonStr)

	if jsonStr == "" {
		log.Errorf("setAlarmInhibition param is error: %s", jsonStr)
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析告警抑制信息
	var setAlarmInhibitionInfo alarm_rpc.SetAlarmInhibitionInfo
	if err := json.Unmarshal([]byte(jsonStr), &setAlarmInhibitionInfo); err != nil {
		log.Errorf("setAlarmInhibition JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 执行告警抑制设置
	rcvAlarmInhibitionInfo := s.managerInhibitionInfo.InsertInhibitionMessage(c, &setAlarmInhibitionInfo)
	if rcvAlarmInhibitionInfo == nil {
		log.Errorf("setAlarmInhibition error: %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	now := utils.GetMillisecond()
	rcvAlarmInhibitionInfo.Time = &now

	// 如果结果不是FAILED,则设置为SUCCEED
	if rcvAlarmInhibitionInfo.Result == nil || *rcvAlarmInhibitionInfo.Result != common.FAILED {
		result := common.SUCCEED
		rcvAlarmInhibitionInfo.Result = &result
	}

	rcvAlarmInhibitionInfo.Operator = setAlarmInhibitionInfo.Operator

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmInhibitionInfo)
	if err != nil {
		log.Errorf("setAlarmInhibition 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	// 广播告警抑制
	s.sendMQUtil.SendInhibitionOperator(rcvAlarmInhibitionInfo, alarm_info_code.ALARM_INHIBITION_DELETE.Code)

	log.Infof("setAlarmInhibition to client message: %s", string(toClient))
	return string(toClient), nil
}

// SetAlarmInhibitionCancel 取消告警抑制
func (s *AlarmService) SetAlarmInhibitionCancel(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAlarmInhibitionCancel message: %s", jsonStr)

	if jsonStr == "" {
		log.Errorf("setAlarmInhibitionCancel param is error: %s", jsonStr)
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var setAlarmInhibitionInfo alarm_rpc.SetAlarmInhibitionInfo
	if err := json.Unmarshal([]byte(jsonStr), &setAlarmInhibitionInfo); err != nil {
		log.Errorf("setAlarmInhibitionCancel JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 执行告警抑制取消
	rcvAlarmInhibitionInfo := s.managerInhibitionInfo.RemoveInhibition(c, &setAlarmInhibitionInfo)
	if rcvAlarmInhibitionInfo == nil {
		log.Errorf("setAlarmInhibitionCancel error: %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	now := utils.GetMillisecond()
	rcvAlarmInhibitionInfo.Time = &now

	// 如果结果不是FAILED,则设置为SUCCEED
	if rcvAlarmInhibitionInfo.Result == nil || *rcvAlarmInhibitionInfo.Result != common.FAILED {
		result := common.SUCCEED
		rcvAlarmInhibitionInfo.Result = &result
	}

	rcvAlarmInhibitionInfo.Operator = setAlarmInhibitionInfo.Operator

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmInhibitionInfo)
	if err != nil {
		log.Errorf("setAlarmInhibitionCancel 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	// 广播告警抑制
	s.sendMQUtil.SendInhibitionOperator(rcvAlarmInhibitionInfo, alarm_info_code.ALARM_INHIBITION_DELETE.Code)

	log.Infof("to client setAlarmInhibitionCancel message: %s", string(toClient))
	return string(toClient), nil
}

// SetAlarmAck 设置告警确认
// 对应Java: setAlarmAck
func (s *AlarmService) SetAlarmAck(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAlarmAck message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("setAlarmAck param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var alarmRpcOperaotorInfo alarm_rpc.AlarmRpcOperaotorInfo
	if err := json.Unmarshal([]byte(jsonStr), &alarmRpcOperaotorInfo); err != nil {
		log.Errorf("setAlarmAck JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	alarmMessageOperatorInfo := &alarm_mq.AlarmMessageOperatorInfo{}

	// 确认实时告警
	rcvAlarmRpcOperatorInfo := s.managerRealAlarmInfo.RpcComfirmRealAlarm(c, &alarmRpcOperaotorInfo, alarmMessageOperatorInfo)
	if rcvAlarmRpcOperatorInfo == nil || alarmMessageOperatorInfo.Data == nil {
		log.Errorf("setAlarmAck param error %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmRpcOperatorInfo)
	if err != nil {
		log.Errorf("setAlarmAck 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	// 如果有操作列表,发送MQ消息
	if alarmMessageOperatorInfo.Data != nil && len(alarmMessageOperatorInfo.Data.OperatorList) > 0 {
		s.sendMQUtil.SendOperatorAlarm(alarmMessageOperatorInfo)
		s.historyAlarmService.SendUpdateHistoryAlarmMqReqInfo(alarmMessageOperatorInfo)
	}

	log.Infof("to client setAlarmAck message: %s", string(toClient))
	return string(toClient), nil
}

// SetAllAlarmAck 设置全部告警确认
// 对应Java: setAllAlarmAck
func (s *AlarmService) SetAllAlarmAck(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAllAlarmAck message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("setSllAlarmAck param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var alarmRpcOperaotorInfo alarm_rpc.AlarmRpcOperaotorInfo
	if err := json.Unmarshal([]byte(jsonStr), &alarmRpcOperaotorInfo); err != nil {
		log.Errorf("setAllAlarmAck JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	alarmMessageOperatorInfo := &alarm_mq.AlarmMessageOperatorInfo{}

	// 确认所有告警
	rcvAlarmRpcOperatorInfo := s.managerRealAlarmInfo.ConfirmAllAlarm(c, &alarmRpcOperaotorInfo, alarmMessageOperatorInfo)
	if rcvAlarmRpcOperatorInfo == nil || alarmMessageOperatorInfo.Data == nil {
		log.Errorf("setAllAlarmAck param error %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmRpcOperatorInfo)
	if err != nil {
		log.Errorf("setAllAlarmAck 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	// 如果有操作列表,发送MQ消息
	if alarmMessageOperatorInfo.Data != nil && len(alarmMessageOperatorInfo.Data.OperatorList) > 0 {
		s.sendMQUtil.SendOperatorAlarm(alarmMessageOperatorInfo)
		s.historyAlarmService.SendUpdateHistoryAlarmMqReqInfo(alarmMessageOperatorInfo)
	}

	log.Infof("to client setAllAlarmAck message: %s", string(toClient))
	return string(toClient), nil
}

// SetAlarmDelete 设置告警删除
// 对应Java: setAlarmDelete
func (s *AlarmService) SetAlarmDelete(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAlarmDelete message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("setAlarmDelete param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var alarmRpcOperaotorInfo alarm_rpc.AlarmRpcOperaotorInfo
	if err := json.Unmarshal([]byte(jsonStr), &alarmRpcOperaotorInfo); err != nil {
		log.Errorf("setAlarmDelete JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 处理删除实时告警
	rcvAlarmRpcOperatorInfo := s.processDeleteRealAlarm(c, &alarmRpcOperaotorInfo)
	if rcvAlarmRpcOperatorInfo == nil {
		log.Errorf("setAlarmDelete error: %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmRpcOperatorInfo)
	if err != nil {
		log.Errorf("setAlarmDelete 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Debugf("to client setAlarmDelete message: %s", string(toClient))
	return string(toClient), nil
}

// SetAllAlarmDelete 设置全部告警删除
// 对应Java: setAllAlarmDelete
func (s *AlarmService) SetAllAlarmDelete(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got setAllAlarmDelete message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("setAllAlarmDelete param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var alarmRpcOperaotorInfo alarm_rpc.AlarmRpcOperaotorInfo
	if err := json.Unmarshal([]byte(jsonStr), &alarmRpcOperaotorInfo); err != nil {
		log.Errorf("setAllAlarmDelete JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 删除所有告警
	rcvAlarmRpcOperatorInfo := s.deleteAllAlarm(c, &alarmRpcOperaotorInfo)
	if rcvAlarmRpcOperatorInfo == nil {
		log.Errorf("setAllAlarmDelete error: %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvAlarmRpcOperatorInfo)
	if err != nil {
		log.Errorf("setAllAlarmDelete 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Debugf("to client setAllAlarmDelete message: %s", string(toClient))
	return string(toClient), nil
}

// GetInhibitionStatus 获取抑制状态
// 对应Java: getInhibitionStatus
func (s *AlarmService) GetInhibitionStatus(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("got getInhibitionStatus message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getInhibitionStatus param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var getPointInhibitionRequest alarm_rpc.GetPointInhibitionRequest
	if err := json.Unmarshal([]byte(jsonStr), &getPointInhibitionRequest); err != nil {
		log.Errorf("getInhibitionStatus JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 查询抑制状态
	getPointInhibitionStatus := s.managerInhibitionInfo.SelectInhibition(c, &getPointInhibitionRequest)
	if getPointInhibitionStatus == nil {
		log.Errorf("getInhibitionStatus error: %s", jsonStr)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(getPointInhibitionStatus)
	if err != nil {
		log.Errorf("getInhibitionStatus 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Debugf("to client getInhibitionStatus message: %s", string(toClient))
	return string(toClient), nil
}

// GetRealAlarm 获取实时告警
// 对应Java: getRealAlarm
func (s *AlarmService) GetRealAlarm(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("获取实时告警(方法getRealAlarm)入参: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getRealAlarm param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var getRealAlarmInfo alarm_rpc.GetRealAlarmInfo
	if err := json.Unmarshal([]byte(jsonStr), &getRealAlarmInfo); err != nil {
		log.Errorf("getRealAlarm JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 查询实时告警
	rcvRealAlarmInfo := s.managerRealAlarmInfo.SelectRealAlarm(c, &getRealAlarmInfo)
	if rcvRealAlarmInfo != nil {
		log.Infof("发送到客户端的告警消息数量: %d", len(rcvRealAlarmInfo.Data))
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvRealAlarmInfo)
	if err != nil {
		log.Errorf("getRealAlarm 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Debugf("to client getRealAlarm message: %s", string(toClient))
	return string(toClient), nil
}

// GetHisAlarm 获取历史告警
// 对应Java: getHisAlarm
func (s *AlarmService) GetHisAlarm(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("getHisAlarm message: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getHisAlarm param is null")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 解析JSON
	var getHistoryAlarmInfo api.GetHistoryAlarmInfo
	if err := json.Unmarshal([]byte(jsonStr), &getHistoryAlarmInfo); err != nil {
		log.Errorf("getHisAlarm JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 查询历史告警
	rcvHistoryAlarmInfo := s.historyAlarmService.GetHistoryAlarm(c, &getHistoryAlarmInfo)
	if rcvHistoryAlarmInfo == nil {
		log.Errorf("getHisAlarm error: %+v", rcvHistoryAlarmInfo)
		return "", errors.New(common.PARAM_ERROR)
	}

	size := 0
	if rcvHistoryAlarmInfo.Data != nil && rcvHistoryAlarmInfo.Data.Value != nil {
		size = len(rcvHistoryAlarmInfo.Data.Value)
	}

	// 序列化为JSON
	toClient, err := json.Marshal(rcvHistoryAlarmInfo)
	if err != nil {
		log.Errorf("getHisAlarm 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Debugf("to client getHisAlarm message: %s", string(toClient))
	log.Infof("getHisAlarmByCondition发送到客户端的消息数量为: %d", size)
	return string(toClient), nil
}

// GetHisAlarmByCondition 根据条件获取历史告警
// 对应Java: getHisAlarmByCondition
func (s *AlarmService) GetHisAlarmByCondition(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("getHisAlarmByCondition入参: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getHisAlarmByCondition参数为空")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 检查是否为JSON格式
	if !utils.IsJSONStr(jsonStr) {
		log.Error("getHisAlarmByCondition参数不为json格式")
		return "", errors.New(common.PARAM_IS_NOT_JSON)
	}

	// 解析JSON
	var historyAlarmCondition api.HistoryAlarmCondition
	if err := json.Unmarshal([]byte(jsonStr), &historyAlarmCondition); err != nil {
		log.Errorf("getHisAlarmByCondition JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 查询历史告警
	historyAlarms, total, err := s.historyAlarmService.GetHistoryAlarmByCondition(c, &historyAlarmCondition)
	if err != nil {
		log.Errorf("getHisAlarmByCondition查询失败: %v", err)
		return "", err
	}

	if len(historyAlarms) == 0 {
		log.Warn("getHisAlarmByCondition方法中获取数据为空")
		return "", nil
	}

	// 构建返回结果
	result := map[string]interface{}{
		"records": historyAlarms,
		"total":   total,
		"size":    len(historyAlarms),
	}

	// 序列化为JSON
	toClient, err := json.Marshal(result)
	if err != nil {
		log.Errorf("getHisAlarmByCondition 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	log.Infof("getHisAlarmByCondition发送到客户端的消息数量为: %d", len(historyAlarms))
	log.Debugf("to client getHisAlarmByCondition message: %s", string(toClient))
	return string(toClient), nil
}

// GetHisAlarmByMrids 根据mrid列表获取历史告警
// 对应Java: getHisAlarmByMrids
func (s *AlarmService) GetHisAlarmByMrids(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("getHisAlarmByMrid: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getHisAlarmByMrid参数为空")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 检查是否为JSON格式
	if !utils.IsJSONStr(jsonStr) {
		log.Error("getHisAlarmByMrids参数不为json格式")
		return "", errors.New(common.PARAM_IS_NOT_JSON)
	}

	// 解析JSON
	var historyAlarmMridsCondition alarm_rpc.HistoryAlarmMridsCondition
	if err := json.Unmarshal([]byte(jsonStr), &historyAlarmMridsCondition); err != nil {
		log.Errorf("getHisAlarmByMrids JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	data := historyAlarmMridsCondition.Data
	if data != nil && (len(data.YxMrids) > 0 || len(data.YcMrids) > 0 ||
		len(data.YkMrids) > 0 || len(data.CalcMrids) > 0) {

		// 解引用指针
		page := 0
		pageItem := 0
		if historyAlarmMridsCondition.Page != nil {
			page = *historyAlarmMridsCondition.Page
		}
		if historyAlarmMridsCondition.PageItem != nil {
			pageItem = *historyAlarmMridsCondition.PageItem
		}

		// 查询历史告警
		historyAlarms, total, err := s.historyAlarmService.GetHistoryAlarmByMrids(
			c, data, page, pageItem)
		if err != nil {
			log.Errorf("getHisAlarmByMrids查询失败: %v", err)
			return "", err
		}

		if len(historyAlarms) == 0 {
			log.Warn("getHisAlarmByMrid方法中获取数据为空")
			return "", nil
		}

		// 构建返回结果
		result := map[string]interface{}{
			"records": historyAlarms,
			"total":   total,
			"size":    len(historyAlarms),
		}

		// 序列化为JSON
		toClient, err := json.Marshal(result)
		if err != nil {
			log.Errorf("getHisAlarmByMrids 序列化失败: %v", err)
			return "", errors.New("序列化失败")
		}

		log.Infof("getHisAlarmByMrid发送到客户端的消息数量为: %d", len(historyAlarms))
		return string(toClient), nil
	}

	return "", nil
}

// GetHisAlarmByIds 根据id列表获取历史告警
// 对应Java: getHisAlarmByIds
func (s *AlarmService) GetHisAlarmByIds(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("getHisAlarmByIds: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getHisAlarmByIds参数为空")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 检查是否为JSON格式
	if !utils.IsJSONStr(jsonStr) {
		log.Error("getHisAlarmByIds参数不为json格式")
		return "", errors.New(common.PARAM_IS_NOT_JSON)
	}

	// 解析JSON
	var historyAlarmIdsCondition alarm_rpc.HistoryAlarmIdsCondition
	if err := json.Unmarshal([]byte(jsonStr), &historyAlarmIdsCondition); err != nil {
		log.Errorf("getHisAlarmByIds JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	data := historyAlarmIdsCondition.Data
	if len(data) > 0 {
		// 将map的key提取为字符串数组
		ids := make([]string, 0, len(data))
		for key := range data {
			ids = append(ids, key)
		}

		// 解引用指针
		page := 0
		pageItem := 0
		if historyAlarmIdsCondition.Page != nil {
			page = *historyAlarmIdsCondition.Page
		}
		if historyAlarmIdsCondition.PageItem != nil {
			pageItem = *historyAlarmIdsCondition.PageItem
		}

		// 查询历史告警
		historyAlarms, total, err := s.historyAlarmService.GetHistoryAlarmByIds(
			c, ids, page, pageItem)
		if err != nil {
			log.Errorf("getHisAlarmByIds查询失败: %v", err)
			return "", err
		}

		if len(historyAlarms) == 0 {
			log.Warn("getHisAlarmByIds方法中获取数据为空")
			return "", nil
		}

		// 构建返回结果
		result := map[string]interface{}{
			"records": historyAlarms,
			"total":   total,
			"size":    len(historyAlarms),
		}

		// 序列化为JSON
		toClient, err := json.Marshal(result)
		if err != nil {
			log.Errorf("getHisAlarmByIds 序列化失败: %v", err)
			return "", errors.New("序列化失败")
		}

		log.Infof("getHisAlarmByIds发送到客户端的消息数量为: %d", len(historyAlarms))
		return string(toClient), nil
	}

	return "", nil
}

// GetStatistics 获取统计数据
// 对应Java: getStatistics
func (s *AlarmService) GetStatistics(c *gin.Context, jsonStr string) (string, error) {
	log.Infof("getStatistics: %s", jsonStr)

	if jsonStr == "" {
		log.Error("getStatistics参数为空")
		return "", errors.New(common.PARAM_IS_NULL)
	}

	// 检查是否为JSON格式
	if !utils.IsJSONStr(jsonStr) {
		log.Error("getStatistics参数不为json格式")
		return "", errors.New(common.PARAM_IS_NOT_JSON)
	}

	// 解析JSON
	var statisticsDetailCondition alarm_rpc.StatisticsDetailCondition
	if err := json.Unmarshal([]byte(jsonStr), &statisticsDetailCondition); err != nil {
		log.Errorf("getStatistics JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	data := statisticsDetailCondition.Data
	if data != nil && *data != "" && utils.IsJSONStr(*data) {
		// 解析内部JSON
		var statisticsDetailDto api.StatisticsDetailDto
		if err := json.Unmarshal([]byte(*data), &statisticsDetailDto); err != nil {
			log.Errorf("getStatistics 内部JSON解析失败: %v", err)
			return "", errors.New(common.PARAM_ERROR)
		}

		// 获取统计明细数据
		historyAlarms, total, err := s.historyAlarmService.GetStatistisc(c, &statisticsDetailDto)
		if err != nil {
			log.Errorf("getStatistics查询失败: %v", err)
			return "", err
		}

		if len(historyAlarms) == 0 {
			log.Warn("getStatistisc方法中获取数据为空")
			return "", nil
		}

		// 构建返回结果
		result := map[string]interface{}{
			"records": historyAlarms,
			"total":   total,
			"size":    len(historyAlarms),
		}

		// 序列化为JSON
		toClient, err := json.Marshal(result)
		if err != nil {
			log.Errorf("getStatistics 序列化失败: %v", err)
			return "", errors.New("序列化失败")
		}

		log.Infof("getStatistics发送到客户端的消息数量为: %d", len(historyAlarms))
		return string(toClient), nil
	}

	return "", nil
}

// GetPageBasicAlarm 分页查询基础告警
// 对应Java: getPageBasicAlarm
func (s *AlarmService) GetPageBasicAlarm(c *gin.Context, jsonStr string) (string, error) {
	if jsonStr == "" {
		log.Error("getPageBasicAlarm's paramJson is null")
		return "参数paramJson为空", nil
	}

	// 解析JSON
	var basicAlarmQueryDTO api.TBasicAlarmQueryDTO
	if err := json.Unmarshal([]byte(jsonStr), &basicAlarmQueryDTO); err != nil {
		log.Errorf("getPageBasicAlarm JSON解析失败: %v", err)
		return "", errors.New(common.PARAM_ERROR)
	}

	// 提取查询参数
	// 解引用指针
	page := 0
	rows := 0
	if basicAlarmQueryDTO.Page != nil {
		page = *basicAlarmQueryDTO.Page
	}
	if basicAlarmQueryDTO.Rows != nil {
		rows = *basicAlarmQueryDTO.Rows
	}
	stationMrid := basicAlarmQueryDTO.StationMrid
	feederMrid := basicAlarmQueryDTO.FeederMrid
	radioAreaMrid := basicAlarmQueryDTO.RadioAreaMrid
	subregionMrid := basicAlarmQueryDTO.SubregionMrid
	operationType := basicAlarmQueryDTO.OperationType
	alarmState := basicAlarmQueryDTO.AlarmState
	keyword := basicAlarmQueryDTO.Keyword

	// 查询分页数据
	basicAlarms, total, err := s.basicAlarmService.Page(
		c, page, rows, stationMrid, subregionMrid, radioAreaMrid, feederMrid,
		operationType, alarmState, keyword)
	if err != nil {
		log.Errorf("getPageBasicAlarm查询失败: %v", err)
		return "", err
	}

	// 统计数据
	tBasicAlarmDTO, err := s.basicAlarmService.CountType(
		c, stationMrid, subregionMrid, radioAreaMrid, feederMrid,
		operationType, alarmState, keyword)
	if err != nil {
		log.Errorf("getPageBasicAlarm统计失败: %v", err)
		return "", err
	}

	tBasicAlarmDTO.BasicAlarmList = basicAlarms
	// ListTotal是指针类型，需要取地址
	listTotal := int(total)
	tBasicAlarmDTO.ListTotal = &listTotal

	// 序列化为JSON
	toClient, err := json.Marshal(tBasicAlarmDTO)
	if err != nil {
		log.Errorf("getPageBasicAlarm 序列化失败: %v", err)
		return "", errors.New("序列化失败")
	}

	return string(toClient), nil
}

// ==================== 私有辅助方法 ====================

// processDeleteRealAlarm 处理实时告警删除
// 对应Java: processDeleteRealAlarm
func (s *AlarmService) processDeleteRealAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo {
	if alarmRpcOperaotorInfo == nil {
		return nil
	}

	rcvAlarmRpcOperatorInfo := &alarm_rpc.RcvAlarmRpcOperatorInfo{}
	operatorDataList := make([]*alarm_rpc.OperatorData, 0)

	if len(alarmRpcOperaotorInfo.Data) == 0 {
		failed := common.FAILED
		reason := common.PARAM_IS_NULL
		rcvAlarmRpcOperatorInfo.Result = &failed
		rcvAlarmRpcOperatorInfo.Reason = &reason
		// Code类型不匹配，alarmRpcOperaotorInfo.Code是*string，rcvAlarmRpcOperatorInfo.Code是*alarm_info_code.AlarmInfoCode
		// 这里暂时不赋值，保持nil
		rcvAlarmRpcOperatorInfo.Data = operatorDataList
	} else {
		alarmMessageOperatorInfo := &alarm_mq.AlarmMessageOperatorInfo{}
		mqList := make([]*alarm_mq.OperatorData, 0)

		// 删除告警
		s.managerRealAlarmInfo.ProcessDeleteAlarm(c, alarmRpcOperaotorInfo)

		for _, data := range alarmRpcOperaotorInfo.Data {
			// alarm_rpc.OperatorData的字段是指针类型
			operatorData := &alarm_rpc.OperatorData{
				Mrid:        data.Mrid,
				MridType:    data.MridType,
				StationMrid: data.StationMrid,
				Time:        data.Time,
				AlarmLevel:  data.AlarmLevel,
			}
			result := common.SUCCEED
			operatorData.Result = &result
			operatorDataList = append(operatorDataList, operatorData)

			// alarm_mq.OperatorData的字段是值类型，需要解引用
			mqInfo := &alarm_mq.OperatorData{}
			if data.Mrid != nil {
				mqInfo.Mrid = *data.Mrid
			}
			if data.MridType != nil {
				mqInfo.MridType = *data.MridType
			}
			if data.StationMrid != nil {
				mqInfo.StationMrid = *data.StationMrid
			}
			if data.Time != nil {
				mqInfo.Time = *data.Time
			}
			if data.AlarmLevel != nil {
				mqInfo.AlarmLevel = *data.AlarmLevel
			}
			mqList = append(mqList, mqInfo)
		}

		// 构建返回消息
		rcvAlarmRpcOperatorInfo.Data = operatorDataList
		rcvAlarmRpcOperatorInfo.Time = alarmRpcOperaotorInfo.Time
		rcvAlarmRpcOperatorInfo.AckUser = alarmRpcOperaotorInfo.Operator
		// alarmMessageOperatorInfo.Code是string类型，需要赋值字符串
		alarmMessageOperatorInfo.Code = alarm_info_code.ALARM_OPERATOR_DELETE.Code

		// 发送MQ消息
		now := utils.GetMillisecond()
		alarmMessageOperatorInfo.Time = now

		operatorInfo := &alarm_mq.OperatorInfo{
			Operator:     "",
			OperatorList: mqList,
			Time:         now,
		}
		if alarmRpcOperaotorInfo.Operator != nil {
			operatorInfo.Operator = *alarmRpcOperaotorInfo.Operator
		}
		alarmMessageOperatorInfo.Data = operatorInfo

		s.sendMQUtil.SendDeleteAlarm(alarmMessageOperatorInfo)
	}

	return rcvAlarmRpcOperatorInfo
}

// deleteAllAlarm 删除所有告警
// 对应Java: deleteAllAlarm
func (s *AlarmService) deleteAllAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo {
	if alarmRpcOperaotorInfo == nil {
		return nil
	}

	rcvAlarmRpcOperatorInfo := &alarm_rpc.RcvAlarmRpcOperatorInfo{}
	operatorDataList := make([]*alarm_rpc.OperatorData, 0)
	alarmMessageOperatorInfo := &alarm_mq.AlarmMessageOperatorInfo{}
	mqList := make([]*alarm_mq.OperatorData, 0)

	// 扫描所有实时告警key
	ctx := c.Request.Context()
	keys, err := utils.ScanKeys(ctx, s.redisClient.Client, common.REAL_ALARM_ALL)
	if err != nil {
		log.Errorf("删除所有已确认告警失败: %v", err)
		return nil
	}

	// 获取所有key的值
	newMap := make(map[string]*alarm_mq.AlarmData)
	for _, key := range keys {
		valueString, err := utils.HGetAllData(ctx, s.redisClient.Client, key)
		if err != nil || len(valueString) == 0 {
			continue
		}

		// 将map转换为JSON字符串
		jsonBytes, err := json.Marshal(valueString)
		if err != nil {
			log.Errorf("删除所有已确认告警失败: %v", err)
			continue
		}

		var alarmData alarm_mq.AlarmData
		if err := json.Unmarshal(jsonBytes, &alarmData); err != nil {
			log.Errorf("删除所有已确认告警失败: %v", err)
			continue
		}
		newMap[key] = &alarmData
	}

	// 删除所有key
	for key := range newMap {
		utils.DelKey(ctx, s.redisClient.Client, key)
	}

	// 构建返回数据
	for _, data := range newMap {
		// alarm_rpc.OperatorData的字段是指针类型，需要取地址
		operatorData := &alarm_rpc.OperatorData{
			Mrid:        &data.Mrid,
			MridType:    &data.MridType,
			StationMrid: &data.StationMrid,
			Time:        &data.Time,
			AlarmLevel:  &data.AlarmLevel,
		}
		result := common.SUCCEED
		operatorData.Result = &result
		operatorDataList = append(operatorDataList, operatorData)

		// alarm_mq.OperatorData的字段是值类型，直接赋值
		mqInfo := &alarm_mq.OperatorData{
			Mrid:          data.Mrid,
			MridType:      data.MridType,
			StationMrid:   data.StationMrid,
			Time:          data.Time,
			AlarmLevel:    data.AlarmLevel,
			RegionMrid:    data.RegionMrid,
			SubregionMrid: data.SubregionMrid,
		}
		mqList = append(mqList, mqInfo)
	}

	// 构建返回消息
	rcvAlarmRpcOperatorInfo.Data = operatorDataList
	rcvAlarmRpcOperatorInfo.Time = alarmRpcOperaotorInfo.Time
	rcvAlarmRpcOperatorInfo.AckUser = alarmRpcOperaotorInfo.Operator
	// Code类型不匹配，不赋值

	// 发送MQ消息
	now := utils.GetMillisecond()
	alarmMessageOperatorInfo.Time = now
	alarmMessageOperatorInfo.Code = alarm_info_code.ALARM_OPERATOR_DELETE.Code

	operatorInfo := &alarm_mq.OperatorInfo{
		Operator:     "",
		OperatorList: mqList,
		Time:         now,
	}
	if alarmRpcOperaotorInfo.Operator != nil {
		operatorInfo.Operator = *alarmRpcOperaotorInfo.Operator
	}
	alarmMessageOperatorInfo.Data = operatorInfo

	s.sendMQUtil.SendDeleteAlarm(alarmMessageOperatorInfo)

	return rcvAlarmRpcOperatorInfo
}
