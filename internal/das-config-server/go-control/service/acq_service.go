package service

import (
	"encoding/json"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"log"
	"time"
)

// AcqService 数采服务，负责与数采系统的交互
type AcqService struct {
	redisUtil  *redis.Client
	mqttClient *myMqtt.Client
}

// NewAcqService 创建新的数采服务实例
func NewAcqService(redisUtil *redis.Client, mqttClient *myMqtt.Client) *AcqService {
	return &AcqService{
		redisUtil:  redisUtil,
		mqttClient: mqttClient,
	}
}

// SubscribeAcqResponses 订阅数采响应消息
func (as *AcqService) SubscribeAcqResponses() error {
	// 订阅数采响应主题
	handler := func(c mqtt.Client, message mqtt.Message) {
		as.HandleAcqResponse(message)
	}

	err := as.mqttClient.Subscribe(conf.MqttTopicZNYFKAcqYkRsp, handler)
	if err != nil {
		log.Printf("Failed to subscribe to acquisition response topic: %v", err)
		return err
	}

	log.Println("Successfully subscribed to acquisition response topic")
	return nil
}

// HandleAcqResponse 处理数采响应消息（公开方法）
func (as *AcqService) HandleAcqResponse(message mqtt.Message) {
	log.Printf("Received acquisition response: %s", string(message.Payload()))

	// 先解析出 code 字段，判断响应类型
	var baseRsp struct {
		Code   string `json:"code"`
		TaskID string `json:"taskId"`
	}
	if err := json.Unmarshal(message.Payload(), &baseRsp); err != nil {
		log.Printf("Failed to unmarshal base response: %v", err)
		return
	}

	// 根据 code 判断响应类型
	switch baseRsp.Code {
	case conf.YkCodePwCallYxRsp, conf.YkCodePwCallYcRsp:
		// 总召响应
		as.handlePWCallResponse(message, baseRsp)
	case conf.YkCodePwParamGetRsp, conf.YkCodePwParamSetRsp, conf.YkCodePwParamActivateRsp, conf.YkCodePwParamCancelRsp:
		// 参数响应
		as.handlePWParamResponse(message, baseRsp)
	default:
		// 遥控响应（默认）
		as.handleYKResponse(message, baseRsp)
	}
}

// handleYKResponse 处理遥控响应
func (as *AcqService) handleYKResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqCtrlRspInfo
	err := json.Unmarshal(message.Payload(), &rspInfo)
	if err != nil {
		log.Printf("Failed to unmarshal YK response: %v", err)
		return
	}

	log.Printf("Parsed YK response: %+v", rspInfo)

	// 处理响应数据并存储到Redis
	for _, data := range rspInfo.Data {
		result := &model.AcqCtrlRspResult{
			Code:   rspInfo.Code,
			MRID:   data.MRID,
			Result: data.Result,
			Reason: data.Reason,
			TaskID: rspInfo.TaskID,
		}

		// 存储到Redis
		err := as.redisUtil.SetYKAcqRspResult(result)
		if err != nil {
			log.Printf("Failed to store YK response result in Redis: %v", err)
		} else {
			log.Printf("Stored YK response result for MRID %s in Redis", data.MRID)
		}
	}
}

// handlePWCallResponse 处理总召响应
func (as *AcqService) handlePWCallResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqPWCallRspInfo
	if err := json.Unmarshal(message.Payload(), &rspInfo); err != nil {
		log.Printf("Failed to unmarshal PWCall response: %v", err)
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("Invalid PWCall response: deviceId is empty")
		return
	}

	// 转换成 AcqPWUpRspResult 并存储到Redis
	acqPWUpRspResult := &model.AcqPWUpRspResult{
		Code:   rspInfo.Code,
		MRID:   rspInfo.Data.DeviceId,
		Result: rspInfo.Data.Result,
		Reason: rspInfo.Data.Reason,
		TaskID: rspInfo.TaskID,
	}

	// 将 Data 序列化成 JSON 字符串
	if dataBytes, err := json.Marshal(rspInfo.Data); err != nil {
		log.Printf("Failed to marshal PWCall response data: %v", err)
		return
	} else {
		acqPWUpRspResult.Data = string(dataBytes)
	}

	if err := as.redisUtil.SetPWUpAcqRspResult(conf.RedisKeyPwcallAcqRspResult, rspInfo.TaskID, acqPWUpRspResult); err != nil {
		log.Printf("Failed to store PWCall response result in Redis: %v", err)
	} else {
		log.Printf("Stored PWCall response result for taskId %s in Redis", rspInfo.TaskID)
	}
}

// handlePWParamResponse 处理参数响应
func (as *AcqService) handlePWParamResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqPWParamRspInfo
	if err := json.Unmarshal(message.Payload(), &rspInfo); err != nil {
		log.Printf("Failed to unmarshal PWParam response: %v", err)
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("Invalid PWParam response: deviceId is empty")
		return
	}

	// 转换成 AcqPWUpRspResult 并存储到Redis
	acqPWUpRspResult := &model.AcqPWUpRspResult{
		Code:   rspInfo.Code,
		MRID:   rspInfo.Data.DeviceId,
		Result: rspInfo.Data.Result,
		Reason: rspInfo.Data.Reason,
		TaskID: rspInfo.TaskID,
	}

	// 将 Data 序列化成 JSON 字符串
	if dataBytes, err := json.Marshal(rspInfo.Data); err != nil {
		log.Printf("Failed to marshal PWParam response data: %v", err)
		return
	} else {
		acqPWUpRspResult.Data = string(dataBytes)
	}

	if err := as.redisUtil.SetPWUpAcqRspResult(conf.RedisKeyPwparamAcqRspResult, rspInfo.TaskID, acqPWUpRspResult); err != nil {
		log.Printf("Failed to store PWParam response result in Redis: %v", err)
	} else {
		log.Printf("Stored PWParam response result for taskId %s in Redis", rspInfo.TaskID)
	}
}

// WaitForAcqResponse 等待数采响应
func (as *AcqService) WaitForAcqResponse(mrid string, timeoutSec int) (*model.AcqCtrlRspResult, error) {
	// 计算超时时间
	timeout := time.After(time.Duration(timeoutSec) * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, &model.YKResultReason{
				Reason:   "等待数采响应超时",
				YKResult: model.YKRspResultTimeout,
			}
		case <-ticker.C:
			// 尝试从Redis获取结果
			result, err := as.redisUtil.GetYKAcqRspResult(mrid)
			if err != nil {
				log.Printf("Error getting acquisition response from Redis: %v", err)
				continue
			}

			if result != nil {
				return result, nil
			}
		}
	}
}

// SendCtrlRequestToAcq 发送遥控请求到数采
func (as *AcqService) SendCtrlRequestToAcq(reqInfo *model.AcqCtrlReqInfo) error {
	log.Printf("Sending control request to acquisition: %+v", reqInfo)

	// 清空内存库中数采响应的遥控结果，以便后续存放数采响应的遥控结果
	if len(reqInfo.Data) > 0 {
		mrid := reqInfo.Data[0].MRID
		key := conf.RedisKeyYkAcqRspResult + ":" + mrid
		// 检查key是否存在，存在则删除
		oldResult, _ := as.redisUtil.GetYKAcqRspResult(mrid)
		if oldResult != nil {
			// key存在，删除它
			if err := as.redisUtil.Del(key); err != nil {
				log.Printf("删除旧的数采遥控结果失败, key: %s, error: %v", key, err)
			} else {
				log.Printf("已清空旧的数采遥控结果, key: %s", key)
			}
		}
	}

	// 通过MQTT发送请求
	err := as.mqttClient.Publish(conf.MqttTopicZNYFKAcqYkReq, reqInfo)
	if err != nil {
		log.Printf("Failed to send control request to acquisition: %v", err)
		return err
	}

	log.Printf("Control request sent to acquisition via MQTT")
	return nil
}
