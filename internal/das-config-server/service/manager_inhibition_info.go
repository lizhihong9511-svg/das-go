package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
	"time"
)

// ManagerInhibitionInfo 告警抑制信息服务
// 用来处理告警抑制的相关信息
// 对应Java: ManagerInhibitionInfo
type ManagerInhibitionInfo struct {
	redisClient *redis.Redis // DB0 - 基础数据和告警抑制数据
}

// NewManagerInhibitionInfo 创建告警抑制信息服务实例
func NewManagerInhibitionInfo(srv srv_interface.Service) *ManagerInhibitionInfo {
	redisMgr := datasource.GetRedisManager()

	var redisClient *redis.Redis
	var err error

	if redisMgr != nil {
		redisClient, err = redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
		}
	}

	return &ManagerInhibitionInfo{
		redisClient: redisClient,
	}
}

// InsertInhibitionMessage 处理插入的告警抑制信息, 并且返回相关的告警抑制接口
// 对应Java: insertInhibitionMessage
func (s *ManagerInhibitionInfo) InsertInhibitionMessage(c *gin.Context, setAlarmInhibitionInfo *alarm_rpc.SetAlarmInhibitionInfo) *alarm_rpc.RcvAlarmInhibitionInfo {
	// 增加判断如果对象或者对象里面的队列为空则返回空值
	if setAlarmInhibitionInfo == nil || len(setAlarmInhibitionInfo.Data) == 0 {
		return nil
	}

	startTime := time.Now()

	// 用来记录每个告警抑制的操作结果
	listInfo := make([]*alarm_rpc.InhibitionDataItem, 0, len(setAlarmInhibitionInfo.Data))

	// 告警抑制返回实例
	rcvAlarmInhibitionInfo := &alarm_rpc.RcvAlarmInhibitionInfo{}

	// 循环遍历插入数据到redis 并且返回相关的接口
	for _, listData := range setAlarmInhibitionInfo.Data {
		// 返回的告警抑制结构
		inhibitionData := &alarm_rpc.InhibitionDataItem{}

		// 组件告警抑制结构体
		memInhibitionDataInfo := &alarm_rpc.MemInhibitionDataInfo{
			ForbitTime:  listData.ForbitTime,
			TimeStamp:   setAlarmInhibitionInfo.Time,
			Mrid:        listData.Mrid,
			StationMrid: listData.StationMrid,
			MridType:    listData.MridType,
		}

		// 判断告警抑制是否合理,为0 时表示一直抑制
		if memInhibitionDataInfo.ForbitTime != nil && *memInhibitionDataInfo.ForbitTime >= 0 {
			key := s.getInhibitionKey(listData)

			// 将结构体转换为map并写入Redis
			if s.hBizSetByBean(key, memInhibitionDataInfo) {
				result := common.SUCCEED
				inhibitionData.Result = &result
			} else {
				result := common.FAILED
				reason := common.REDIS_INSERT_FAILED
				inhibitionData.Result = &result
				inhibitionData.Reason = &reason
			}
		} else {
			reason := common.INHIBITION_TIME_ERROR
			result := common.FAILED
			inhibitionData.Reason = &reason
			inhibitionData.Result = &result
		}

		inhibitionData.Mrid = listData.Mrid
		inhibitionData.MridType = listData.MridType
		inhibitionData.StationMrid = listData.StationMrid
		listInfo = append(listInfo, inhibitionData)
	}

	rcvAlarmInhibitionInfo.Data = listInfo
	rcvAlarmInhibitionInfo.Operator = setAlarmInhibitionInfo.Operator

	log.Debugf("insertInhibitionMessage used time: %d ms", time.Since(startTime).Milliseconds())
	return rcvAlarmInhibitionInfo
}

// RemoveInhibition 删除告警抑制
// 对应Java: removeInhibition
func (s *ManagerInhibitionInfo) RemoveInhibition(c *gin.Context, setAlarmInhibitionInfo *alarm_rpc.SetAlarmInhibitionInfo) *alarm_rpc.RcvAlarmInhibitionInfo {
	// 增加判断如果对象或者对象里面的队列为空则返回空值
	if setAlarmInhibitionInfo == nil || len(setAlarmInhibitionInfo.Data) == 0 {
		return nil
	}

	startTime := time.Now()

	rcvAlarmInhibitionInfo := &alarm_rpc.RcvAlarmInhibitionInfo{}
	inhibitionDataList := make([]*alarm_rpc.InhibitionDataItem, 0, len(setAlarmInhibitionInfo.Data))

	for _, inhibitionInfo := range setAlarmInhibitionInfo.Data {
		inhibitionData := &alarm_rpc.InhibitionDataItem{}
		key := s.getInhibitionKey(inhibitionInfo)

		bRet := s.delKey(key)

		result := common.FAILED
		if bRet {
			result = common.SUCCEED
		}
		reason := ""

		inhibitionData.Mrid = inhibitionInfo.Mrid
		inhibitionData.Reason = &reason
		inhibitionData.Result = &result
		inhibitionData.StationMrid = inhibitionInfo.StationMrid
		inhibitionData.MridType = inhibitionInfo.MridType
		inhibitionDataList = append(inhibitionDataList, inhibitionData)
	}

	rcvAlarmInhibitionInfo.Data = inhibitionDataList

	log.Infof("removeInhibition use time: %d ms", time.Since(startTime).Milliseconds())
	return rcvAlarmInhibitionInfo
}

// SelectAllInhibitionInfoStatus 响应RPC查找所有的告警抑制的点
// 对应Java: selectAllInhibitionInfoStatus
func (s *ManagerInhibitionInfo) SelectAllInhibitionInfoStatus(c *gin.Context) *alarm_rpc.GetPointInhibitionStatus {
	stringInhibitionDataMap := s.hMatchKeyScanAllToBean(common.INHIBITION_ALL)

	// 如果查询结果为空直接返回空值
	getPointInhibitionStatus := &alarm_rpc.GetPointInhibitionStatus{}

	if len(stringInhibitionDataMap) == 0 {
		// 为查找为空返回一个消息体
		reason := common.REDIS_RESULT_EMPTY
		result := common.SUCCEED
		getPointInhibitionStatus.Reason = &reason
		getPointInhibitionStatus.Result = &result
		getPointInhibitionStatus.Data = make([]*alarm_rpc.InhibitionData, 0)
	} else {
		// 返回消息结构体
		inhibitionDataList := make([]*alarm_rpc.InhibitionData, 0, len(stringInhibitionDataMap))
		for _, memInhibitionDataInfo := range stringInhibitionDataMap {
			inhibitionData := &alarm_rpc.InhibitionData{
				Mrid:        memInhibitionDataInfo.Mrid,
				MridType:    memInhibitionDataInfo.MridType,
				StationMrid: memInhibitionDataInfo.StationMrid,
			}
			inhibitionDataList = append(inhibitionDataList, inhibitionData)
		}
		getPointInhibitionStatus.Data = inhibitionDataList
		result := common.SUCCEED
		now := time.Now().UnixMilli()
		getPointInhibitionStatus.Result = &result
		getPointInhibitionStatus.Time = &now
	}

	return getPointInhibitionStatus
}

// GetAllInhibitionInfo 获取redis内存库中所有的数据, key-value方式获取出来
// 对应Java: getAllInhibitionInfo
func (s *ManagerInhibitionInfo) GetAllInhibitionInfo(c *gin.Context) map[string]*alarm_rpc.MemInhibitionDataInfo {
	return s.hMatchKeyScanAllToBean(common.INHIBITION_ALL)
}

// DeleteOneKey 用来删除一个单独的告警抑制
// 对应Java: deleteOneKey
func (s *ManagerInhibitionInfo) DeleteOneKey(c *gin.Context, mrid string, mridType int) bool {
	if mrid == "" {
		return false
	}

	key := s.buildInhibitionKey(mrid, mridType)
	return s.delKey(key)
}

// HaveInhibition 检查是否存在告警抑制
// 对应Java: haveInhibition
func (s *ManagerInhibitionInfo) HaveInhibition(c *gin.Context, mrid string, mridType int) bool {
	if mrid == "" {
		return false
	}

	key := s.buildInhibitionKey(mrid, mridType)
	return s.hasKey(key)
}

// SelectInhibition 查询告警抑制状态
// 对应Java: selectInhibiton
func (s *ManagerInhibitionInfo) SelectInhibition(c *gin.Context, getPointInhibitionRequest *alarm_rpc.GetPointInhibitionRequest) *alarm_rpc.GetPointInhibitionStatus {
	if getPointInhibitionRequest == nil {
		return nil
	}

	if len(getPointInhibitionRequest.Data) == 0 {
		// 查找所有的接口
		getPointInhibitionStatus := s.SelectAllInhibitionInfoStatus(c)
		if getPointInhibitionStatus != nil {
			getPointInhibitionStatus.Code = getPointInhibitionRequest.Code
		}
		return getPointInhibitionStatus
	}

	getPointInhibitionStatus := &alarm_rpc.GetPointInhibitionStatus{}
	inhibitionDataList := make([]*alarm_rpc.InhibitionData, 0, len(getPointInhibitionRequest.Data))

	ctx := context.Background()
	for _, inhibitionData := range getPointInhibitionRequest.Data {
		// 组装key
		key := common.CombinationInhibitionKey(s.getStringValue(inhibitionData.Mrid), s.getIntValue(inhibitionData.MridType))
		if s.hasKeyWithCtx(ctx, key) {
			inhibitionDataList = append(inhibitionDataList, inhibitionData)
		}
	}

	getPointInhibitionStatus.Data = inhibitionDataList
	result := common.SUCCEED
	now := time.Now().UnixMilli()
	getPointInhibitionStatus.Result = &result
	getPointInhibitionStatus.Code = getPointInhibitionRequest.Code
	getPointInhibitionStatus.Time = &now

	return getPointInhibitionStatus
}

// ==================== 私有辅助方法 ====================

// getInhibitionKey 获取告警抑制Key
func (s *ManagerInhibitionInfo) getInhibitionKey(inhibitionInfo *alarm_rpc.InhibitionInfo) string {
	mrid := s.getStringValue(inhibitionInfo.Mrid)
	mridType := s.getIntValue(inhibitionInfo.MridType)
	return s.buildInhibitionKey(mrid, mridType)
}

// buildInhibitionKey 构建告警抑制Key
func (s *ManagerInhibitionInfo) buildInhibitionKey(mrid string, mridType int) string {
	if strings.HasPrefix(mrid, common.INHIBITION_HEADER) {
		return mrid
	}
	return common.CombinationInhibitionKey(mrid, mridType)
}

// hBizSetByBean 将bean写入Redis Hash
func (s *ManagerInhibitionInfo) hBizSetByBean(key string, data *alarm_rpc.MemInhibitionDataInfo) bool {
	if s.redisClient == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	ctx := context.Background()

	// 将结构体转换为map[string]interface{}
	dataMap := make(map[string]interface{})
	if data.ForbitTime != nil {
		dataMap["forbitTime"] = *data.ForbitTime
	}
	if data.TimeStamp != nil {
		dataMap["timeStamp"] = *data.TimeStamp
	}
	if data.StationMrid != nil {
		dataMap["stationMrid"] = *data.StationMrid
	}
	if data.Mrid != nil {
		dataMap["mrid"] = *data.Mrid
	}
	if data.MridType != nil {
		dataMap["mridType"] = *data.MridType
	}

	// 使用工具方法写入Redis
	return utils.HSetData(ctx, s.redisClient.Client, key, dataMap)
}

// hMatchKeyScanAllToBean 扫描匹配的Key并转换为bean
func (s *ManagerInhibitionInfo) hMatchKeyScanAllToBean(pattern string) map[string]*alarm_rpc.MemInhibitionDataInfo {
	if s.redisClient == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	ctx := context.Background()
	resultMap := make(map[string]*alarm_rpc.MemInhibitionDataInfo)

	// 使用SCAN命令匹配所有key
	keys, err := utils.ScanKeys(ctx, s.redisClient.Client, pattern)
	if err != nil {
		log.Errorf("扫描Redis key失败: pattern=%s, error=%v", pattern, err)
		return resultMap
	}

	if len(keys) == 0 {
		return resultMap
	}

	// 批量获取数据
	for _, key := range keys {
		dataMap, err := utils.HGetAllData(ctx, s.redisClient.Client, key)
		if err != nil {
			log.Errorf("获取Redis数据失败: key=%s, error=%v", key, err)
			continue
		}

		if len(dataMap) > 0 {
			resultMap[key] = s.convertToMemInhibitionDataInfo(dataMap)
		}
	}

	return resultMap
}

// convertToMemInhibitionDataInfo 将map转换为MemInhibitionDataInfo
func (s *ManagerInhibitionInfo) convertToMemInhibitionDataInfo(dataMap map[string]string) *alarm_rpc.MemInhibitionDataInfo {
	memInfo := &alarm_rpc.MemInhibitionDataInfo{}

	if val, ok := dataMap["forbitTime"]; ok && val != "" {
		if v, err := strconv.Atoi(val); err == nil {
			memInfo.ForbitTime = &v
		}
	}

	if val, ok := dataMap["timeStamp"]; ok && val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			memInfo.TimeStamp = &v
		}
	}

	if val, ok := dataMap["stationMrid"]; ok {
		memInfo.StationMrid = &val
	}

	if val, ok := dataMap["mrid"]; ok {
		memInfo.Mrid = &val
	}

	if val, ok := dataMap["mridType"]; ok && val != "" {
		if v, err := strconv.Atoi(val); err == nil {
			memInfo.MridType = &v
		}
	}

	return memInfo
}

// delKey 删除Redis key
func (s *ManagerInhibitionInfo) delKey(key string) bool {
	ctx := context.Background()
	return utils.DelKey(ctx, s.redisClient.Client, key)
}

// hasKey 检查Redis key是否存在
func (s *ManagerInhibitionInfo) hasKey(key string) bool {
	ctx := context.Background()
	return utils.HasKey(ctx, s.redisClient.Client, key)
}

// hasKeyWithCtx 检查Redis key是否存在（使用传入的context）
func (s *ManagerInhibitionInfo) hasKeyWithCtx(ctx context.Context, key string) bool {
	return utils.HasKey(ctx, s.redisClient.Client, key)
}

// getStringValue 安全获取字符串值
func (s *ManagerInhibitionInfo) getStringValue(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

// getIntValue 安全获取int值
func (s *ManagerInhibitionInfo) getIntValue(ptr *int) int {
	if ptr == nil {
		return 0
	}
	return *ptr
}
