package mqtt

import (
	"encoding/json"
	"fmt"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"time"

	"github.com/eclipse/paho.mqtt.golang"
)

// mqttPublishTimeout MQTT Publish/Subscribe token.Wait() 的超时上限。
const mqttPublishTimeout = 5 * time.Second

// Client MQTT客户端
type Client struct {
	client          mqtt.Client
	opts            *mqtt.ClientOptions
	messageHandlers map[string]mqtt.MessageHandler
}

// NewClient 创建新的MQTT客户端
func NewClient(brokerURL string, clientID string) (*Client, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)
	opts.SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(mqttPublishTimeout) {
		return nil, fmt.Errorf("MQTT 连接超时(>%v),broker 不可达", mqttPublishTimeout)
	}
	if token.Error() != nil {
		return nil, token.Error()
	}

	return &Client{
		client:          client,
		opts:            opts,
		messageHandlers: make(map[string]mqtt.MessageHandler),
	}, nil
}

// NewClientWithExisting 使用已有的MQTT客户端创建包装实例
func NewClientWithExisting(existingClient mqtt.Client) *Client {
	return &Client{
		client:          existingClient,
		messageHandlers: make(map[string]mqtt.MessageHandler),
	}
}

// Publish 发布消息
func (c *Client) Publish(topic string, payload interface{}) error {
	var message string
	switch v := payload.(type) {
	case string:
		message = v
	case []byte:
		message = string(v)
	default:
		bytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
		message = string(bytes)
	}

	token := c.client.Publish(topic, 1, false, message)
	if !token.WaitTimeout(mqttPublishTimeout) {
		return fmt.Errorf("MQTT 发布超时(>%v),topic=%s", mqttPublishTimeout, topic)
	}

	return token.Error()
}

// Subscribe 订阅主题
func (c *Client) Subscribe(topic string, callback mqtt.MessageHandler) error {
	token := c.client.Subscribe(topic, 1, callback)
	if !token.WaitTimeout(mqttPublishTimeout) {
		return fmt.Errorf("MQTT 订阅超时(>%v),topic=%s", mqttPublishTimeout, topic)
	}

	return token.Error()
}

// Disconnect 断开连接
func (c *Client) Disconnect() {
	c.client.Disconnect(250)
}

// SendYKRequest 发送遥控请求到采集服务
func (c *Client) SendYKRequest(reqInfo *model.AcqCtrlReqInfo) error {
	log.Printf("Sending YK request via MQTT: %+v", reqInfo)

	topic := conf.MqttTopicZNYFKAcqYkReq
	return c.Publish(topic, reqInfo)
}

// SendPWCallRequest 发送总召请求到采集服务
func (c *Client) SendPWCallRequest(taskInfo *model.YKTaskInfo, reqData *model.AcqPWCallReqData) (*model.AcqPWCallReqInfo, error) {
	reqInfo := &model.AcqPWCallReqInfo{
		Code:   taskInfo.Code,
		Time:   taskInfo.Time,
		TaskID: taskInfo.TaskID,
		Data:   *reqData,
	}
	log.Printf("Sending PWCall request via MQTT: %+v", reqInfo)

	topic := conf.MqttTopicZNYFKAcqCallReq
	err := c.Publish(topic, reqInfo)
	if err != nil {
		return nil, err
	}
	return reqInfo, nil
}

// SendPWParamRequest 发送参数请求到采集服务
func (c *Client) SendPWParamRequest(taskInfo *model.YKTaskInfo, reqData *model.AcqPWParamReqData) (*model.AcqPWParamReqInfo, error) {
	reqInfo := &model.AcqPWParamReqInfo{
		Code:   taskInfo.Code,
		Time:   taskInfo.Time,
		TaskID: taskInfo.TaskID,
		Data:   *reqData,
	}
	log.Printf("Sending PWParam request via MQTT: %+v", reqInfo)

	topic := conf.MqttTopicZNYFKAcqYkReq
	err := c.Publish(topic, reqInfo)
	if err != nil {
		return nil, err
	}
	return reqInfo, nil
}

// SendSetpointRequest 发送设点请求到采集服务
// reqDataList 支持多元素：同 BatchGroupID 的多个 mrid 合并为 1 条 MQTT 同时下发到数采（满足 ≤20ms 间隔）
func (c *Client) SendSetpointRequest(taskInfo *model.YKTaskInfo, reqDataList []model.AcqSetpointReqData) (*model.AcqSetpointReqInfo, error) {
	reqInfo := &model.AcqSetpointReqInfo{
		Code:   taskInfo.Code,
		Time:   taskInfo.Time,
		TaskID: taskInfo.TaskID,
		Data:   reqDataList,
	}
	log.Printf("Sending Setpoint request via MQTT: mrids=%d, %+v", len(reqDataList), reqInfo)

	topic := conf.MqttTopicZNYFKAcqYkReq
	err := c.Publish(topic, reqInfo)
	if err != nil {
		return nil, err
	}
	return reqInfo, nil
}

// HandleAcqResponse 处理采集服务响应
func (c *Client) HandleAcqResponse(topic string, message mqtt.Message) {
	log.Printf("Received message on topic %s: %s", topic, string(message.Payload()))

	// 解析响应消息
	var rspInfo model.AcqCtrlRspInfo
	err := json.Unmarshal(message.Payload(), &rspInfo)
	if err != nil {
		log.Printf("Failed to unmarshal response: %v", err)
		return
	}

	log.Printf("Parsed response: %+v", rspInfo)

	// 处理响应数据
	for _, data := range rspInfo.Data {
		result := &model.AcqCtrlRspResult{
			Code:   rspInfo.Code,
			MRID:   data.MRID,
			Result: data.Result,
			Reason: data.Reason,
			TaskID: rspInfo.TaskID,
		}

		// TODO: 这里可以将结果存储到Redis或其他地方
		log.Printf("Processing result for MRID %s: %+v", data.MRID, result)
	}
}
