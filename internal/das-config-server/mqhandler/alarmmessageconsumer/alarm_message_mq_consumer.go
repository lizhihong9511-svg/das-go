package alarmmessageconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/error_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// ConsumerGroup 消费者组
	ConsumerGroup = common.ALARM_MESSAGE_REV_CONSUMERGROUP
	// Topic 主题（生产环境）
	Topic = common.ALARM_MESSAGE_REV // 生产主题: ZNYFK_ALARMMESSAGE_REV
	// SysSettingKey 系统配置key前缀
	SysSettingKey = "t_sys_setting:"
	// LabelValue 标签值
	LabelValue = "1"
	// TenantID 租户ID
	TenantID = "hb"
	// PoolName 线程池名称
	PoolName = "alarm-message-pool"
	// PoolMaxThreads 线程池最大线程数
	PoolMaxThreads    = 20
	tBaseSubRegionKey = "t_base_subregion:"
	// timeFormat 告警时间格式（StartTime / EndTime 序列化使用）
	timeFormat = "2006-01-02 15:04:05"
)

// AlarmMessageMQConsumer 告警消息MQ消费者
// 对应Java: AlarmMessageMQConsumer
type AlarmMessageMQConsumer struct {
	srv srv_interface.Service
	// 告警处理线程池
	pool *utils.SimpleConnectionPool
}

// NewAlarmMessageMQConsumer 创建告警消息消费者实例
func NewAlarmMessageMQConsumer(srv srv_interface.Service) *AlarmMessageMQConsumer {
	// 创建线程池
	pool := utils.NewSimpleConnectionPool(PoolName, PoolMaxThreads)
	// 设置拒绝任务处理器（对应Java的SimpleRejectedExecutionHandler）
	pool.SetRejectedHandler(utils.CreateAlarmRejectedHandler())

	return &AlarmMessageMQConsumer{
		srv:  srv,
		pool: pool,
	}
}

// NewBodyHandler creates a transport-independent handler with one shared alarm worker pool.
func NewBodyHandler(srv srv_interface.Service) func(context.Context, []byte) error {
	amc := NewAlarmMessageMQConsumer(srv)
	return func(ctx context.Context, body []byte) error {
		return HandleMessage(ctx, amc.srv, amc.pool, body)
	}
}

// HandleMessage processes an alarm message payload from any message transport.
func HandleMessage(ctx context.Context, srv srv_interface.Service, pool *utils.SimpleConnectionPool, body []byte) error {
	log.Debugf("收到MQ消息: %s", body)

	// 解析告警消息
	var alarmMessagePushInfo alarm_mq.AlarmMessagePushInfo
	if err := json.Unmarshal(body, &alarmMessagePushInfo); err != nil {
		log.Errorf("Failed to parse message! msg=%s, error=%v", body, err)
		return nil
	}

	// 提交告警任务异步处理
	if alarmMessagePushInfo.Data != nil {
		// 使用线程池异步处理（对应Java的SimpleConnectionPool）
		// 创建AlarmTask包装器，便于在拒绝策略中提取告警信息
		alarmTask := utils.NewAlarmTask(&alarmMessagePushInfo, func() {
			// MQ handler 返回后外层 ctx 可能被取消，任务只用独立超时上下文执行一次，
			// 避免重复生成历史告警和重复推送前端。
			bgCtx, bgCancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer bgCancel()
			processAlarmAsync(bgCtx, srv, &alarmMessagePushInfo)
		})

		// 提交任务到线程池
		pool.ExecuteWithInfo(alarmTask, alarmTask.Execute)
	}

	return nil
}

// processAlarmAsync 异步处理告警消息
//
// 注意: panic recover 已由 SimpleConnectionPool.worker 统一处理(含堆栈),
// 这里不再重复 recover,否则外层永远拿不到 panic,属无效死代码。
func processAlarmAsync(ctx context.Context, srv srv_interface.Service, alarmMessagePushInfo *alarm_mq.AlarmMessagePushInfo) {
	// 处理告警消息主流程（对应Java: processMessage先执行）
	processMessage(ctx, srv, alarmMessagePushInfo)

	// 处理异常数据（停电、过压、低压等）（对应Java: processError后执行）
	processError(ctx, srv, alarmMessagePushInfo)
}

// processError 处理异常数据（停电、不平衡、过压、低压异常处理）
// 对应Java: processError
func processError(ctx context.Context, srv srv_interface.Service, alarmMessagePushInfo *alarm_mq.AlarmMessagePushInfo) {
	if alarmMessagePushInfo == nil || alarmMessagePushInfo.Data == nil {
		log.Error("processError: 告警消息或 Data 为空")
		return
	}

	alarmData := alarmMessagePushInfo.Data

	// 检测消息合法性
	if alarmData.Mrid == "" || alarmData.StationMrid == "" {
		log.Debugf("The message is not legitimate: %+v", alarmMessagePushInfo)
		return
	}

	// 判断 PTOV_Alm 过压告警 PTUV_Alm 欠压告警 ImbNgA_Alm 电流不平衡 PowerOff_Alm 停电告警
	mridParts := strings.Split(alarmData.Mrid, ":")
	if len(mridParts) < 2 {
		// 至少需要 "前缀:枚举名" 两段,否则视为非法消息。
		return
	}

	lastPart := mridParts[len(mridParts)-1]
	if lastPart == "" {
		// 末尾枚举名为空,无法匹配告警类型。
		return
	}

	errorTypeEnum := error_type_enum.GetEnumByLabel(lastPart)
	if errorTypeEnum != nil {
		log.Debugf("检测到%s%s信号", alarmData.EquipmentMrid, errorTypeEnum.Description)

		isWarn := alarmData.AlarmValue == 1
		log.Debugf("是否告警: %v", isWarn)

		// 时间戳转换（毫秒转time.Time）
		localDateTime := time.UnixMilli(alarmData.Time)

		// 分析台区错误
		analysisZoneAreaError(ctx, srv, TenantID, errorTypeEnum.Label, localDateTime, alarmData.EquipmentMrid, alarmData.RadioAreaMrid, isWarn)
	}
}

// analysisZoneAreaError 异常数据分析
// 对应Java: analysisZoneAreaError
func analysisZoneAreaError(ctx context.Context, srv srv_interface.Service, tenantID string, warnType string, sampleTime time.Time, deviceID string, areaID string, isWarn bool) bool {
	// 获取Redis DB0实例
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		log.Error("Redis管理器未初始化")
		return false
	}

	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis DB0实例失败: %v", err)
		return false
	}

	// 最新数据是否有endTime，有或无新记录则新建一条，无则结束
	oldZoneAreaError := getLatestWarningByDeviceIDAndDesc(ctx, srv, deviceID, warnType, tenantID)
	key := fmt.Sprintf("%s:device_warn:%s-%s", tenantID, deviceID, warnType)

	log.Debugf("查询到上次最新告警记录: %+v", oldZoneAreaError)

	if oldZoneAreaError == nil {
		// 当前设备没有异常，接收到正常的数据，则结束
		if !isWarn {
			return false
		}

		// 新增设备异常
		zoneAreaError := &t_radio_area_error.TRadioAreaError{
			Id:            uuid.New().String(),
			RadioAreaMrid: areaID,
			EquipmentMrid: deviceID,
			StartTime:     sampleTime.Format(timeFormat),
			ErrorType:     warnType,
			SaveFlag:      false,
		}

		log.Debugf("写入缓存: %+v", zoneAreaError)
		res := utils.Set(ctx, redisClient.Client, key, zoneAreaError)
		log.Debugf("写入: %v", res)
		return true
	}

	// 异常持续时间
	// 对应Java: Duration duration = Duration.between(oldZoneAreaError.getStartTime(), LocalDateTime.now());
	var duration time.Duration

	// 使用 sampleTime 作为持续时间右端点,与 StartTime 使用同一条告警时间线,
	// 避免 now() 与 sampleTime 之间因系统时区/时钟漂移产生负数或异常时长。
	// 注意：使用 ParseInLocation 指定本地时区，避免 UTC 与本地时间混用导致负数
	startTime, err := time.ParseInLocation(timeFormat, oldZoneAreaError.StartTime, time.Local)
	if err != nil {
		log.Errorf("解析开始时间失败: %v", err)
		return false
	}

	log.Debugf("计算持续时间: sampleTime=%v, startTime=%v, 时区=%v", sampleTime, startTime, time.Local)
	duration = sampleTime.Sub(startTime)
	log.Debugf("持续时间: %v (%.2f 分钟)", duration, duration.Minutes())

	// 接收到正常的信号，重新计算
	if !isWarn {
		duration = sampleTime.Sub(startTime)
		oldZoneAreaError.EndTime = sampleTime.Format(timeFormat)
		oldZoneAreaError.ErrorValue = int64(duration.Minutes())

		log.Debugf("删除缓存: %+v", oldZoneAreaError)
		res := utils.Del(ctx, redisClient.Client, key)
		log.Debugf("删除: %v", res)
	}

	// 异常持续时间大于1分钟，且还没有存入DEVICE_WARN_LIST，入库
	// 1.恢复正常状态(存入redis然后保存到数据库，结束)
	// 2.故障持续，且未入库(存入redis，等待恢复正常，保存到数据库，结束)
	if int64(duration.Minutes()) >= 1 {
		keyHis := fmt.Sprintf("%s:device_warn_list", tenantID)
		if !isWarn {
			log.Debugf("入库0: %+v", oldZoneAreaError)
			utils.LPush(ctx, redisClient.Client, keyHis, oldZoneAreaError)
			return true
		}

		if !oldZoneAreaError.SaveFlag {
			log.Debugf("入库1: %+v", oldZoneAreaError)
			if !utils.LPush(ctx, redisClient.Client, keyHis, oldZoneAreaError) {
				// 入库失败不更新 SaveFlag,等待下次重试,
				// 避免 LPush 失败但 SaveFlag=true 导致告警状态丢失。
				log.Errorf("LPush 失败,等待下次告警重试入库: deviceID=%s, warnType=%s", deviceID, warnType)
				return false
			}
			oldZoneAreaError.SaveFlag = true
			utils.Set(ctx, redisClient.Client, key, oldZoneAreaError)
			return true
		}
	}

	return true
}

// getLatestWarningByDeviceIDAndDesc 查询最新异常数据
// 对应Java: getLatestWarningByDeviceIdAndDesc
func getLatestWarningByDeviceIDAndDesc(ctx context.Context, srv srv_interface.Service, deviceID string, warnType string, tenantID string) *t_radio_area_error.TRadioAreaError {
	// 获取Redis DB0实例
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		log.Error("Redis管理器未初始化")
		return nil
	}

	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis DB0实例失败: %v", err)
		return nil
	}

	key := fmt.Sprintf("%s:device_warn:%s-%s", tenantID, deviceID, warnType)

	// 从Redis查询
	if utils.HasKey(ctx, redisClient.Client, key) {
		// 从Redis获取缓存的台区错误信息
		cacheZoneAreaErrorStr, err := utils.Get(ctx, redisClient.Client, key)
		if err != nil {
			log.Errorf("从Redis获取台区错误失败: %v", err)
		} else if cacheZoneAreaErrorStr != "" {

			// 反序列化JSON字符串为TRadioAreaError
			cacheZoneAreaError := &t_radio_area_error.TRadioAreaError{}
			if err := json.Unmarshal([]byte(cacheZoneAreaErrorStr), cacheZoneAreaError); err != nil {
				// 反序列化失败说明缓存中是脏数据,清理后回落到 DB 查询路径,
				// 避免每次都先失败再走数据库导致性能浪费。
				log.Errorf("反序列化Redis中的台区错误失败,清理脏数据: %v", err)
				utils.Del(ctx, redisClient.Client, key)
			} else {
				log.Debugf("从Redis缓存获取到台区错误: %+v", cacheZoneAreaError)
				return cacheZoneAreaError
			}
		}
	}

	// 从数据库查询
	return getZoneAreaError(ctx, srv, deviceID, warnType, key, redisClient)
}

// getZoneAreaError 从数据库查询最新异常数据并同步缓存
// 对应Java: getZoneAreaError
func getZoneAreaError(ctx context.Context, srv srv_interface.Service, deviceID string, warnType string, key string, redisClient *redis.Redis) *t_radio_area_error.TRadioAreaError {
	// 从数据库查询
	repository := srv.Store().RadioAreaErrorRepository()
	if repository == nil {
		log.Error("RadioAreaErrorRepository未初始化")
		return nil
	}

	// 查询条件：equipment_mrid = deviceId AND end_time IS NULL AND error_type = warnType
	// 按start_time降序排序，取第一条
	list, err := repository.GetByDeviceAndType(ctx, deviceID, warnType)
	if err != nil {
		log.Errorf("查询台区错误失败: %v", err)
		return nil
	}

	if len(list) > 0 {
		zoneAreaError := list[0]
		// 同步到Redis缓存
		utils.Set(ctx, redisClient.Client, key, zoneAreaError)
		return zoneAreaError
	}

	return nil
}

// processMessage 处理告警消息主流程
// 对应Java: processMessage
func processMessage(ctx context.Context, srv srv_interface.Service, alarmMessagePushInfo *alarm_mq.AlarmMessagePushInfo) {
	if alarmMessagePushInfo == nil || alarmMessagePushInfo.Data == nil {
		log.Error("processMessage 入参为空,跳过处理")
		return
	}
	alarmData := getAlarmData(ctx, srv, alarmMessagePushInfo)
	if alarmData == nil {
		return
	}

	// 厂站和设备服务使用 gin.Context，保留后台任务的超时上下文。
	ginCtx := &gin.Context{}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "", nil)
	ginCtx.Request = req

	if alarmData.EquipmentMrid == "" {
		// 逻辑点可以没有设备；只补全缺失的子区域，不查询空父设备。
		if alarmData.SubregionMrid == "" {
			if stationService := srv.StationService(); stationService != nil {
				station, found := stationService.GetById(ginCtx, alarmData.StationMrid)
				if found && station != nil {
					alarmData.SubregionMrid = station.SubregionMrid
				} else {
					log.Warnf("根据厂站补全告警子区域失败: stationMrid=%s, alarmMrid=%s", alarmData.StationMrid, alarmData.Mrid)
				}
			}
		}
	} else if equipmentService := srv.EquipmentService(); equipmentService != nil {
		// 二次转一次，同时保留原二次设备标识。
		equipmentList, err := equipmentService.GetChildren(ginCtx, alarmData.StationMrid, alarmData.EquipmentMrid)
		if err == nil && len(equipmentList) > 0 {
			convertSecondaryEquipmentToPrimary(alarmData, equipmentList[0].Mrid, equipmentList[0].Name)
		}
	}

	// 读取缓存配置，判断是否推送前端
	redisMgr := datasource.GetRedisManager()

	if redisMgr != nil && alarmData.SubregionMrid != "" {
		redisClient, err := redisMgr.GetClient("DB0")
		if err == nil {
			baseRegionKey := tBaseSubRegionKey + alarmData.SubregionMrid
			if regionMrid, getErr := redisClient.Client.HGet(ctx, baseRegionKey, "region_mrid").Result(); getErr == nil {
				alarmData.RegionMrid = regionMrid
			}
		}
	}

	// 是否存到历史库
	if alarmData.AlarmSaveFlag == 1 {
		// 发送保存历史告警消息
		historyAlarmService := srv.HistoryAlarmService()
		if historyAlarmService != nil {
			historyAlarmService.SendSaveHistoryAlarm(alarmData)
			log.Debug("告警已发送到历史库")
		}
	}

	if redisMgr != nil {
		redisClient, err := redisMgr.GetClient("DB0")
		if err == nil {
			settingKey := SysSettingKey + "alarm_mqtt_push"
			settingValue, getErr := redisClient.Client.HGet(ctx, settingKey, "value").Result()
			if getErr != nil || settingValue == "" {
				log.Debug("告警配置alarm_mqtt_push不存在")
				return
			}

			if LabelValue == settingValue {
				log.Debug("告警消息推送前端")

				// 使用异步方式推送MQTT消息，避免阻塞主处理流程。
				// 使用上游 ctx 携带 trace / deadline 信息,
				// MQTT 客户端内部应自行处理 ctx 取消(若不支持可在此包一层 timeout)。
				mqtthandler.PublishAsync(ctx, "/UIOT/Alarm/Push", 1, alarmMessagePushInfo, func(err error) {
					if err != nil {
						log.Errorf("发送MQTT消息失败: %v", err)
					} else {
						log.Debug("MQTT消息推送成功")
					}
				})
			}
		}
	}
}

// convertSecondaryEquipmentToPrimary 将告警设备替换为一次设备，同时保留原二次设备标识。
func convertSecondaryEquipmentToPrimary(alarmData *alarm_mq.AlarmData, primaryEquipmentMrid, primaryEquipmentName string) {
	if alarmData == nil {
		return
	}

	if alarmData.SecondEquipmentMrid == "" {
		alarmData.SecondEquipmentMrid = alarmData.EquipmentMrid
	}
	alarmData.EquipmentMrid = primaryEquipmentMrid
	alarmData.EquipmentName = primaryEquipmentName

	// 替换告警描述中设备名称
	if alarmData.Desc == "" || alarmData.EquipmentName == "" {
		return
	}

	originalDesc := alarmData.Desc
	// 查找最后一个下划线的位置
	lastUnderscoreIndex := strings.LastIndex(originalDesc, "_")
	if lastUnderscoreIndex == -1 {
		return
	}

	// 获取前缀部分（厂站:线路:台区:设备名称）
	prefix := originalDesc[:lastUnderscoreIndex]
	// 移除设备名称中的时间戳部分
	lastColonIndex := strings.LastIndex(prefix, ":")
	if lastColonIndex == -1 {
		return
	}

	pathPrefix := prefix[:lastColonIndex+1] // 厂站:线路:台区:
	alarmData.Desc = pathPrefix + alarmData.EquipmentName + "_" + originalDesc[lastUnderscoreIndex+1:]
}

// getAlarmData 获取并处理告警数据
// 对应Java: getAlarmData
func getAlarmData(ctx context.Context, srv srv_interface.Service, alarmMessagePushInfo *alarm_mq.AlarmMessagePushInfo) *alarm_mq.AlarmData {
	alarmData := alarmMessagePushInfo.Data

	if alarmMessagePushInfo == nil || alarmData == nil {
		log.Error("getAlarmData: 告警消息或 Data 为空")
		return nil
	}

	// 从Redis获取设备信息
	redisMgr := datasource.GetRedisManager()
	if redisMgr != nil && alarmData.EquipmentMrid != "" {
		redisClient, err := redisMgr.GetClient("DB0")
		if err == nil {
			deviceKey := fmt.Sprintf("t_base_equipment:%s", alarmData.EquipmentMrid)
			deviceMap := utils.HMGetAll(ctx, redisClient.Client, deviceKey)
			if deviceMap != nil {
				if name, ok := deviceMap["name"]; ok {
					alarmData.EquipmentName = fmt.Sprintf("%v", name)
				}
				if alarmData.FeederMrid == "" {
					if feederMrid, ok := deviceMap["feeder_mrid"]; ok {
						alarmData.FeederMrid = fmt.Sprintf("%v", feederMrid)
					}
				}
				if alarmData.RadioAreaMrid == "" {
					if radioAreaMrid, ok := deviceMap["radio_area_mrid"]; ok {
						alarmData.RadioAreaMrid = fmt.Sprintf("%v", radioAreaMrid)
					}
				}
				if equipmentType, ok := deviceMap["equipment_type"]; ok {
					if v, err := strconv.Atoi(fmt.Sprintf("%v", equipmentType)); err == nil {
						alarmData.EquipmentType = v
					}
				}
				if equipmentSmallType, ok := deviceMap["equipment_small_type"]; ok {
					if v, err := strconv.Atoi(fmt.Sprintf("%v", equipmentSmallType)); err == nil && v != 0 {
						alarmData.EquipmentSmalltype = v
					}
				}
			}
		}
	}

	// 检测消息合法性
	if alarmData.Mrid == "" || alarmData.StationMrid == "" {
		log.Debugf("The message is not legitimate: %+v", alarmMessagePushInfo)
		return nil
	}

	// 匹配出相应的告警类别（根据告警类别表：t_base_alarm_category）
	if alarmData.PublishFlag == 1 {
		alarmCategory := matchAlarmCategory(srv, alarmData)
		alarmData.AlarmCategory = alarmCategory
		log.Debugf("The matched alarm category is: %s", alarmCategory)
	}

	// 合成告警内容
	if !(alarmData.AlarmType == 6 && alarmData.MridType == 1) {
		getAlarmDesc(srv, alarmData)
	} else {
		// SOE告警描述中去除时间
		alarmData.Desc = extractDescription(alarmData.Desc)
	}

	return alarmData
}

// matchAlarmCategory 匹配出相应的告警类别
// 对应Java: matchAlarmCategory
func matchAlarmCategory(srv srv_interface.Service, alarmData *alarm_mq.AlarmData) string {
	if alarmData == nil {
		return ""
	}

	// 点类型
	mridType := fmt.Sprintf("%d", alarmData.MridType)
	// 告警类型
	alarmType := fmt.Sprintf("%d", alarmData.AlarmType)
	// 量测类型
	measureType := fmt.Sprintf("%d", alarmData.MeasureType)

	categoryIDs := make([]string, 0)

	// 从缓存中获取到告警类别信息,进行匹配
	cacheService := srv.CacheService()
	if cacheService != nil {
		alarmCategoryList := cacheService.QueryDataByKey("t_base_alarm_category:")
		if len(alarmCategoryList) > 0 {
			for _, tmpData := range alarmCategoryList {
				tmpID := ""
				if val, ok := tmpData[common.TABLE_COLUMN_ID]; ok {
					tmpID = fmt.Sprintf("%v", val)
				}

				if tmpID == "" {
					continue
				}

				if category, ok := tmpData[common.TABLE_COLUMN_CATEGORY]; ok {
					/* 告警类别, 格式:
					mrid_type+"_"+alarm_type+"_"+measure_type
					其中mrid_type和alarm_type分别为t_base_alarm_type表中的mrid_typ和ealarm_type,
					measure_type为遥信t_scada_yx_typeb（mrid_type为1时）或遥测点类型t_scada_yc_type（mrid_type为2时）表中的id
					例如：1_3_*,2_*_*
					*/
					tmpCategory := fmt.Sprintf("%v", category)
					tmpCategoryArr := strings.Split(tmpCategory, ",")
					isAllMatched := false

					for _, tmpOneCategory := range tmpCategoryArr {
						tmpOneCategoryArr := strings.Split(tmpOneCategory, "_")
						if len(tmpOneCategoryArr) == 3 {
							if tmpOneCategoryArr[0] != common.SYMBOL_STAR && tmpOneCategoryArr[0] != mridType {
								continue
							}
							if tmpOneCategoryArr[1] != common.SYMBOL_STAR && tmpOneCategoryArr[1] != alarmType {
								continue
							}
							if tmpOneCategoryArr[2] != common.SYMBOL_STAR && tmpOneCategoryArr[2] != measureType {
								continue
							}
							isAllMatched = true
							break
						}
					}

					if isAllMatched {
						categoryIDs = append(categoryIDs, tmpID)
					}
				}
			}
		}
	}

	return strings.Join(categoryIDs, ",")
}

// getAlarmDesc 合成告警内容
// 对应Java: getAlarmDesc
func getAlarmDesc(srv srv_interface.Service, alarmData *alarm_mq.AlarmData) {
	desc := getSubstring(alarmData.Desc)

	// 告警内容组合
	cacheService := srv.CacheService()
	if cacheService != nil {
		// 从缓存中获取台区、馈线、厂站的名称
		if alarmData.RadioAreaMrid != "" {
			name := getNameFromCache(cacheService, common.TBaseRadioArea, alarmData.RadioAreaMrid)
			if name != "" {
				desc = name + desc
			}
		}
		if alarmData.FeederMrid != "" {
			name := getNameFromCache(cacheService, common.TBaseFeeder, alarmData.FeederMrid)
			if name != "" {
				desc = name + desc
			}
		}
		if alarmData.StationMrid != "" {
			name := getNameFromCache(cacheService, common.TBaseStation, alarmData.StationMrid)
			if name != "" {
				desc = name + desc
			}
		}
	}

	desc = strings.ReplaceAll(desc, "间隔单元-", "")
	desc = strings.ReplaceAll(desc, "-终端", "")
	alarmData.Desc = desc
}

// getNameFromCache 从缓存中获取名称
// 对应Java: getName
func getNameFromCache(cacheService srv_interface.CacheService, tableKey, mrid string) string {
	if cacheService == nil {
		return ""
	}

	// 构建完整的缓存key
	fullKey := tableKey + ":" + mrid

	// 从缓存中查询数据
	dataList := cacheService.QueryDataByKey(fullKey)
	if len(dataList) > 0 {
		// 获取第一个匹配的数据
		if dataMap := dataList[0]; dataMap != nil {
			if name, exists := dataMap["name"]; exists {
				return fmt.Sprintf("%v:", name)
			}
		}
	}

	return ""
}

// extractDescription 从符合格式的SOE字符串中提取描述内容
// 格式要求: SOE:描述内容:SOE时间:yyyy-MM-dd HH:mm:ss.SSS
// 对应Java: extractDescription
func extractDescription(soeString string) string {
	// 验证输入不为空
	if soeString == "" {
		return ""
	}

	// 验证字符串以"SOE:"开头
	if !strings.HasPrefix(soeString, "SOE:") {
		return soeString
	}

	// 查找"SOE时间:"的位置，以此作为分割点
	timeMarker := "SOE时间:"
	timeMarkerIndex := strings.Index(soeString, timeMarker)

	// 验证是否包含有效的时间标记
	if timeMarkerIndex == -1 {
		return soeString
	}

	// 提取描述（包含可能的末尾冒号）
	description := soeString[4:timeMarkerIndex]

	// 去除末尾可能存在的冒号
	if strings.HasSuffix(description, ":") {
		description = description[:len(description)-1]
	}

	return description
}

// getSubstring 截取字符串
// 对应Java: getSubstring
func getSubstring(input string) string {
	lastColonIndex := strings.LastIndex(input, ":")
	if lastColonIndex == -1 {
		// 如果字符串中不存在冒号，直接返回原字符串
		return input
	}

	secondLastColonIndex := strings.LastIndex(input[:lastColonIndex], ":")
	if secondLastColonIndex == -1 {
		// 如果只存在一个冒号，直接返回原字符串
		return input
	}

	// 返回倒数第二个冒号之后的部分
	return input[secondLastColonIndex+1:]
}

// Consume 注册消费者
// 对应Java: @RocketMQMessageListener注解的配置
func Consume(ctx context.Context, c *rocketmqclient.Client, srv srv_interface.Service) error {
	log.Infof("监听主题: %s, 消费者组: %s（由配置前缀自动生成）", Topic, ConsumerGroup)

	// 复用 NewAlarmMessageMQConsumer 创建的线程池与拒绝处理器,
	// 避免重复创建导致资源浪费与拒绝重试逻辑分散。
	amc := NewAlarmMessageMQConsumer(srv)
	h := handler(amc.srv, amc.pool)

	// 使用 rocketmqx.WithConsumerGroupName 指定消费者组
	// 使用 rocketmqx.WithTagExpression 指定标签表达式（* 表示消费所有标签）
	err := c.Consumer(ctx, Topic, h,
		rocketmqx.WithConsumerGroupName(ConsumerGroup),
		rocketmqx.WithTagExpression("*"),
	)
	return err
}

// handler 创建消息处理器
func handler(srv srv_interface.Service, pool *utils.SimpleConnectionPool) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
	return func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range msgs {
			if err := HandleMessage(ctx, srv, pool, msg.Body); err != nil {
				log.Errorf("处理告警消息失败，跳过: %v, MsgId: %s", err, msg.MsgId)
				// 跳过失败消息，继续处理下一条
				continue
			}
		}
		// 所有消息都确认（包括失败的）
		return consumer.ConsumeSuccess, nil
	}
}
