package service

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"sort"
	"strings"
	"time"
)

// ManagerRealAlarmInfo 实时告警管理服务
// 用来处理实时告警的数据
// 对应Java: ManagerRealAlarmInfo
type ManagerRealAlarmInfo struct {
	srv         srv_interface.Service
	redisClient *redis.Redis // DB0 - 实时告警数据
}

// NewManagerRealAlarmInfo 创建实时告警管理服务实例
func NewManagerRealAlarmInfo(srv srv_interface.Service) *ManagerRealAlarmInfo {
	redisMgr := datasource.GetRedisManager()

	var redisClient *redis.Redis
	var err error

	if redisMgr != nil {
		redisClient, err = redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
		}
	}

	return &ManagerRealAlarmInfo{
		srv:         srv,
		redisClient: redisClient,
	}
}

// InsertRealAlarm 插入实时告警
// 对应Java: insertRealAlarm
func (s *ManagerRealAlarmInfo) InsertRealAlarm(c *gin.Context, alarmData *alarm_mq.AlarmData) bool {
	if s.redisClient == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	// 获取插入的关键字
	key := common.CombinationRealAlarm(alarmData.Mrid, alarmData.Time, alarmData.MridType)

	ctx := context.Background()

	// 将AlarmData转换为JSON字符串
	jsonData, err := json.Marshal(alarmData)
	if err != nil {
		log.Errorf("序列化告警数据失败: %v", err)
		return false
	}

	// 写入Redis
	if err := s.redisClient.Client.Set(ctx, key, string(jsonData), 0).Err(); err != nil {
		log.Errorf("插入实时告警失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// GetAllRealAlarm 获取所有实时告警值
// 对应Java: getAllRealAlarm
func (s *ManagerRealAlarmInfo) GetAllRealAlarm(c *gin.Context) []string {
	if s.redisClient == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	ctx := context.Background()

	// 使用SCAN命令匹配所有实时告警key
	keys, err := utils.ScanKeys(ctx, s.redisClient.Client, common.REAL_ALARM_ALL)
	if err != nil {
		log.Errorf("扫描实时告警key失败: %v", err)
		return nil
	}

	if len(keys) == 0 {
		return []string{}
	}

	// 批量获取数据
	resultList := make([]string, 0, len(keys))
	for _, key := range keys {
		value, err := s.redisClient.Client.Get(ctx, key).Result()
		if err != nil {
			log.Errorf("获取实时告警数据失败: key=%s, error=%v", key, err)
			continue
		}
		resultList = append(resultList, value)
	}

	return resultList
}

// ConfirmRealAlarm 确认实时告警（删除）
// 对应Java: comfirmRealAlarm
func (s *ManagerRealAlarmInfo) ConfirmRealAlarm(c *gin.Context, alarmDataList []*alarm_mq.AlarmData) []*alarm_mq.OperatorData {
	if s.redisClient == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	if len(alarmDataList) == 0 {
		return []*alarm_mq.OperatorData{}
	}

	startTime := time.Now()
	ctx := context.Background()
	operatorDataList := make([]*alarm_mq.OperatorData, 0)

	// 独立删除某个告警
	for _, data := range alarmDataList {
		key := data.Mrid
		if !strings.Contains(key, common.REAL_ALARM_HEADER) {
			key = common.CombinationRealAlarm(data.Mrid, data.Time, data.MridType)
		}

		// 检查key是否存在
		exists, err := s.redisClient.Client.Exists(ctx, key).Result()
		if err != nil || exists == 0 {
			log.Errorf("确认实时告警失败！原因：内存库中未找到该实时告警！ key: %s", key)
			continue
		}

		// 删除key
		if err := s.redisClient.Client.Del(ctx, key).Err(); err != nil {
			log.Errorf("确认实时告警失败！原因：从内存库中删除该实时告警失败！ key: %s", key)
			continue
		}

		// 添加操作数据
		operatorData := &alarm_mq.OperatorData{
			Mrid:        data.Mrid,
			MridType:    data.MridType,
			StationMrid: data.StationMrid,
			Time:        data.Time,
		}
		operatorDataList = append(operatorDataList, operatorData)
	}

	log.Debugf("ConfirmRealAlarm 耗时: %d ms", time.Since(startTime).Milliseconds())
	return operatorDataList
}

// SelectRealAlarm 查询实时告警
// 对应Java: selectRealAlarm
func (s *ManagerRealAlarmInfo) SelectRealAlarm(c *gin.Context, getRealAlarmInfo *alarm_rpc.GetRealAlarmInfo) *alarm_rpc.RcvRealAlarmInfo {
	if getRealAlarmInfo == nil {
		return nil
	}

	// 查找data筛选的告警
	dataList := s.getRealAlarmByPoint(c, getRealAlarmInfo)

	// 按时间倒序排序
	sort.Slice(dataList, func(i, j int) bool {
		if dataList[i].Time == nil || dataList[j].Time == nil {
			return false
		}
		return *dataList[i].Time > *dataList[j].Time
	})

	result := common.SUCCEED
	reason := ""

	return &alarm_rpc.RcvRealAlarmInfo{
		Code:   getRealAlarmInfo.Code,
		Data:   dataList,
		Result: &result,
		Reason: &reason,
	}
}

// getRealAlarmByPoint 通过点获取实时告警
// 对应Java: getRealAlarmByPoint
func (s *ManagerRealAlarmInfo) getRealAlarmByPoint(c *gin.Context, getRealAlarmInfo *alarm_rpc.GetRealAlarmInfo) []*api.AlarmData {
	startTime := time.Now()

	// 获取所有实时告警
	allRealAlarm := s.GetAllRealAlarm(c)

	list := make([]*api.AlarmData, 0)

	// 全部转换成bean
	for _, s := range allRealAlarm {
		var alarmData api.AlarmData
		if err := json.Unmarshal([]byte(s), &alarmData); err != nil {
			log.Errorf("解析告警数据失败: %v", err)
			continue
		}
		list = append(list, &alarmData)
	}

	dataList := make([]*api.AlarmData, 0)

	for _, curData := range list {
		bRet := true

		// 筛选厂站
		if len(getRealAlarmInfo.StationMrid) > 0 {
			stationMrids := make([]string, 0, len(getRealAlarmInfo.StationMrid))
			for _, m := range getRealAlarmInfo.StationMrid {
				if m != nil {
					stationMrids = append(stationMrids, *m)
				}
			}
			if len(stationMrids) > 0 && curData.StationMrid != nil && !containsString(stationMrids, *curData.StationMrid) {
				bRet = false
			}
		}

		// 筛选设备
		if len(getRealAlarmInfo.EquipmentMridList) > 0 {
			equipmentMrids := make([]string, 0, len(getRealAlarmInfo.EquipmentMridList))
			for _, m := range getRealAlarmInfo.EquipmentMridList {
				if m != nil {
					equipmentMrids = append(equipmentMrids, *m)
				}
			}
			if len(equipmentMrids) > 0 && curData.EquipmentMrid != nil && !containsString(equipmentMrids, *curData.EquipmentMrid) {
				bRet = false
			}
		}

		// 筛选业务类型
		if len(getRealAlarmInfo.ProfessionTypeList) > 0 {
			professionTypes := make([]int, 0, len(getRealAlarmInfo.ProfessionTypeList))
			for _, p := range getRealAlarmInfo.ProfessionTypeList {
				if p != nil {
					professionTypes = append(professionTypes, *p)
				}
			}
			if len(professionTypes) > 0 && curData.ProfessionType != nil && !containsInt(professionTypes, *curData.ProfessionType) {
				bRet = false
			}
		}

		// 筛选指定的点
		if len(getRealAlarmInfo.Data) > 0 {
			bRet = false
			for _, value := range getRealAlarmInfo.Data {
				if value.Mrid != nil && value.MridType != nil && curData.Mrid != nil && curData.MridType != nil {
					if *curData.Mrid == *value.Mrid && *curData.MridType == *value.MridType {
						bRet = true
						break
					}
				}
			}
		}

		// 筛选告警分类
		if getRealAlarmInfo.AlarmCategoryId != nil && *getRealAlarmInfo.AlarmCategoryId != "" {
			inputAlarmCategoryIdArr := strings.Split(*getRealAlarmInfo.AlarmCategoryId, ",")
			bRet = false

			if curData.AlarmCategory != nil && *curData.AlarmCategory != "" {
				alarmCategoryArr := strings.Split(*curData.AlarmCategory, ",")
				for _, inputAlarmCategoryId := range inputAlarmCategoryIdArr {
					for _, alarmCategory := range alarmCategoryArr {
						if alarmCategory == inputAlarmCategoryId {
							bRet = true
							break
						}
					}
					if bRet {
						break
					}
				}
			} else {
				// 当实时告警数据的告警分类为空时,则默认告警分类为：实时告警
				for _, inputAlarmCategoryId := range inputAlarmCategoryIdArr {
					if inputAlarmCategoryId == common.ALARM_CATEGORY_ID_REALALARM {
						bRet = true
						break
					}
				}
			}
		}

		if bRet {
			dataList = append(dataList, curData)
		}
	}

	log.Debugf("getRealAlarmByPoint 耗时: %d ms", time.Since(startTime).Milliseconds())
	return dataList
}

// containsString 检查字符串切片是否包含指定值
func containsString(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

// containsInt 检查整型切片是否包含指定值
func containsInt(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

// RpcComfirmRealAlarm RPC确认实时告警
// 对应Java: rpcComfirmRealAlarm
func (s *ManagerRealAlarmInfo) RpcComfirmRealAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo, alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo {
	if alarmRpcOperaotorInfo == nil || len(alarmRpcOperaotorInfo.Data) == 0 {
		return nil
	}

	startTime := time.Now()
	rcvAlarmRpcOperatorInfo := &alarm_rpc.RcvAlarmRpcOperatorInfo{}
	operatorDataList := make([]*alarm_rpc.OperatorData, 0)
	mqList := make([]*alarm_mq.OperatorData, 0)

	// 转换为AlarmData列表
	alarmDataList := make([]*alarm_mq.AlarmData, 0)
	for _, data := range alarmRpcOperaotorInfo.Data {
		alarmData := &alarm_mq.AlarmData{}
		if data.Mrid != nil {
			alarmData.Mrid = *data.Mrid
		}
		if data.MridType != nil {
			alarmData.MridType = *data.MridType
		}
		if data.StationMrid != nil {
			alarmData.StationMrid = *data.StationMrid
		}
		if data.Time != nil {
			alarmData.Time = *data.Time
		}
		if data.AlarmLevel != nil {
			alarmData.AlarmLevel = *data.AlarmLevel
		}
		alarmDataList = append(alarmDataList, alarmData)
	}

	// 确认告警（删除）
	_ = s.ConfirmRealAlarm(c, alarmDataList)

	// 构建返回数据
	for _, data := range alarmRpcOperaotorInfo.Data {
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
	if alarmRpcOperaotorInfo.Operator != nil {
		rcvAlarmRpcOperatorInfo.AckUser = alarmRpcOperaotorInfo.Operator
	}
	rcvAlarmRpcOperatorInfo.Code = nil // Code类型不匹配，需要根据实际情况设置

	// 构建MQ消息
	now := time.Now().UnixMilli()
	alarmMessageOperatorInfo.Time = now
	operatorInfo := &alarm_mq.OperatorInfo{
		OperatorList: mqList,
		Time:         now,
	}
	if alarmRpcOperaotorInfo.Operator != nil {
		operatorInfo.Operator = *alarmRpcOperaotorInfo.Operator
	}
	alarmMessageOperatorInfo.Data = operatorInfo

	log.Debugf("RpcComfirmRealAlarm 耗时: %d ms", time.Since(startTime).Milliseconds())
	return rcvAlarmRpcOperatorInfo
}

// ConfirmAllAlarm 确认所有告警
// 对应Java: confirmAllAlarm
func (s *ManagerRealAlarmInfo) ConfirmAllAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo, alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo {
	if alarmRpcOperaotorInfo == nil {
		return nil
	}

	startTime := time.Now()
	rcvAlarmRpcOperatorInfo := &alarm_rpc.RcvAlarmRpcOperatorInfo{}
	operatorDataList := make([]*alarm_rpc.OperatorData, 0)
	mqList := make([]*alarm_mq.OperatorData, 0)

	// 获取所有实时告警
	allRealAlarm := s.GetAllRealAlarm(c)

	// 解析并删除所有告警
	ctx := context.Background()
	for _, alarmStr := range allRealAlarm {
		var alarmData alarm_mq.AlarmData
		if err := json.Unmarshal([]byte(alarmStr), &alarmData); err != nil {
			log.Errorf("解析告警数据失败: %v", err)
			continue
		}

		// 构建key并删除
		key := alarmData.Mrid
		if !strings.Contains(key, common.REAL_ALARM_HEADER) {
			key = common.CombinationRealAlarm(alarmData.Mrid, alarmData.Time, alarmData.MridType)
		}

		if err := s.redisClient.Client.Del(ctx, key).Err(); err != nil {
			log.Errorf("删除告警失败: key=%s, error=%v", key, err)
			continue
		}

		// 添加到返回列表
		operatorData := &alarm_rpc.OperatorData{}
		operatorData.Mrid = &alarmData.Mrid
		operatorData.MridType = &alarmData.MridType
		operatorData.StationMrid = &alarmData.StationMrid
		operatorData.Time = &alarmData.Time
		operatorData.AlarmLevel = &alarmData.AlarmLevel
		result := common.SUCCEED
		operatorData.Result = &result
		operatorDataList = append(operatorDataList, operatorData)

		mqInfo := &alarm_mq.OperatorData{
			Mrid:        alarmData.Mrid,
			MridType:    alarmData.MridType,
			StationMrid: alarmData.StationMrid,
			Time:        alarmData.Time,
			AlarmLevel:  alarmData.AlarmLevel,
		}
		mqList = append(mqList, mqInfo)
	}

	// 构建返回消息
	rcvAlarmRpcOperatorInfo.Data = operatorDataList
	rcvAlarmRpcOperatorInfo.Time = alarmRpcOperaotorInfo.Time
	if alarmRpcOperaotorInfo.Operator != nil {
		rcvAlarmRpcOperatorInfo.AckUser = alarmRpcOperaotorInfo.Operator
	}
	rcvAlarmRpcOperatorInfo.Code = nil // Code类型不匹配，需要根据实际情况设置

	// 构建MQ消息
	now := time.Now().UnixMilli()
	alarmMessageOperatorInfo.Time = now
	operatorInfo := &alarm_mq.OperatorInfo{
		OperatorList: mqList,
		Time:         now,
	}
	if alarmRpcOperaotorInfo.Operator != nil {
		operatorInfo.Operator = *alarmRpcOperaotorInfo.Operator
	}
	alarmMessageOperatorInfo.Data = operatorInfo

	log.Debugf("ConfirmAllAlarm 耗时: %d ms, 删除告警数量: %d", time.Since(startTime).Milliseconds(), len(operatorDataList))
	return rcvAlarmRpcOperatorInfo
}

// ProcessDeleteAlarm 处理删除告警
// 对应Java: processDeleteAlarm
func (s *ManagerRealAlarmInfo) ProcessDeleteAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo) {
	if alarmRpcOperaotorInfo == nil || len(alarmRpcOperaotorInfo.Data) == 0 {
		return
	}

	startTime := time.Now()
	ctx := context.Background()

	for _, data := range alarmRpcOperaotorInfo.Data {
		if data.Mrid == nil || data.MridType == nil || data.Time == nil {
			continue
		}

		// 构建key
		key := common.CombinationRealAlarm(*data.Mrid, *data.Time, *data.MridType)

		// 删除key
		if err := s.redisClient.Client.Del(ctx, key).Err(); err != nil {
			log.Errorf("删除告警失败: key=%s, error=%v", key, err)
		}
	}

	log.Debugf("ProcessDeleteAlarm 耗时: %d ms", time.Since(startTime).Milliseconds())
}
