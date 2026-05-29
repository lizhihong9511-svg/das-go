package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

// ==================== 消息结构定义 ====================

// 基础告警消息
type BasicAlarmMqReqInfo struct {
	Code   *string         `json:"code"`
	Data   *BasicAlarmData `json:"data"`
	Source *string         `json:"source"`
	Time   *int64          `json:"time"`
}

type BasicAlarmData struct {
	EquipmentMrid *string `json:"equipmentMrid"`
	EquipmentName *string `json:"equipmentName"`
	AlarmLevel    *int    `json:"alarmLevel"`
	AlarmState    *int    `json:"alarmState"`
	AlarmType     *int    `json:"alarmType"`
	OperationType *int    `json:"operationType"`
	StationMrid   *string `json:"stationMrid"`
	FeederMrid    *string `json:"feederMrid"`
	Time          *string `json:"time"`
	Desc          *string `json:"desc"`
}

// 频繁告警消息
type YxChangeInfo struct {
	Code *string   `json:"code"`
	Time *int64    `json:"time"`
	Uuid *string   `json:"uuid"`
	Data []*YxInfo `json:"data"`
}

type YxInfo struct {
	Mrid          *string `json:"mrid"`
	EquipmentMrid *string `json:"equipmentMrid"`
	LastTime      *int64  `json:"lastTime"`
}

// 历史操作消息
type HistoryOperateMqReqInfo struct {
	Code *string               `json:"code"`
	Data []*HistoryOperateData `json:"data"`
}

type HistoryOperateData struct {
	EquipmentMrid *string `json:"equipmentMrid"`
	Type          int     `json:"type"`
	OperatorName  *string `json:"operatorName"`
	OperateTime   *string `json:"operateTime"`
}

// 告警推送消息
type AlarmMessagePushInfo struct {
	Code *string           `json:"code"`
	Time *int64            `json:"time"`
	Data *AlarmMessageData `json:"data"`
}

type AlarmMessageData struct {
	Mrid          string `json:"mrid"`
	StationMrid   string `json:"stationMrid"`
	EquipmentMrid string `json:"equipmentMrid"`
	AlarmValue    int    `json:"alarmValue"`
	Time          int64  `json:"time"`
	RadioAreaMrid string `json:"radioAreaMrid"`
}

// ==================== 测试配置 ====================

type TestCase struct {
	Name        string
	Topic       string
	Description string
	BuildFunc   func() string
}

// ==================== 主函数 ====================

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║        RocketMQ 消费者订阅测试工具                        ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// 创建生产者
	p, err := rocketmq.NewProducer(
		producer.WithNsResolver(primitive.NewPassthroughResolver([]string{"192.168.59.161:19876"})),
		producer.WithRetry(2),
	)
	if err != nil {
		log.Fatalf("❌ 创建生产者失败: %v", err)
	}

	err = p.Start()
	if err != nil {
		log.Fatalf("❌ 启动生产者失败: %v", err)
	}
	defer p.Shutdown()

	fmt.Println("✅ 生产者启动成功")
	fmt.Println("📡 NameServer: 192.168.59.161:19876")
	fmt.Println()

	// 定义所有测试用例
	testCases := []TestCase{
		{
			Name:        "基础告警消费者",
			Topic:       "BASIC_ALARM",
			Description: "测试基础告警消息消费（新告警保存/告警复归）",
			BuildFunc:   buildBasicAlarmMessage,
		},
		{
			Name:        "频繁告警消费者",
			Topic:       "ZNYFK_DTCHG",
			Description: "测试频繁告警消息消费（遥信突变检测）",
			BuildFunc:   buildFrequentAlarmMessage,
		},
		{
			Name:        "历史操作消费者",
			Topic:       "ZNYFK_HISTORY",
			Description: "测试历史操作记录消息消费（操作记录保存）",
			BuildFunc:   buildHistoryOperateMessage,
		},
		{
			Name:        "告警消息消费者",
			Topic:       "ZNYFK_ALARMMESSAGE_REV",
			Description: "测试告警推送消息消费（告警处理/异常数据分析）",
			BuildFunc:   buildAlarmMessage,
		},
	}

	// 执行所有测试
	successCount := 0
	failCount := 0

	for i, tc := range testCases {
		fmt.Printf("═══════════════════════════════════════════════════════\n")
		fmt.Printf("测试 %d: %s\n", i+1, tc.Name)
		fmt.Printf("主题: %s\n", tc.Topic)
		fmt.Printf("说明: %s\n", tc.Description)
		fmt.Printf("═══════════════════════════════════════════════════════\n")

		// 构建消息
		message := tc.BuildFunc()

		// 发送消息
		result, err := p.SendSync(context.Background(), &primitive.Message{
			Topic: tc.Topic,
			Body:  []byte(message),
		})

		if err != nil {
			fmt.Printf("❌ 发送失败: %v\n\n", err)
			failCount++
		} else {
			fmt.Printf("✅ 发送成功\n")
			fmt.Printf("   MsgID: %s\n", result.MsgID)
			fmt.Printf("   Status: %s\n\n", result.Status)
			successCount++
		}

		// 等待一下，让消费者有时间处理
		time.Sleep(1 * time.Second)
	}

	// 打印测试总结
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║                    测试总结                              ║")
	fmt.Println("╠══════════════════════════════════════════════════════════╣")
	fmt.Printf("║  总计: %d  |  成功: %d  |  失败: %d                  ║\n",
		len(testCases), successCount, failCount)
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// 打印检查指南
	fmt.Println("📋 请检查 das-config-server 日志：")
	fmt.Println("   tail -f logs/app.log | grep -E '消费|接收到|收到|TEST_'")
	fmt.Println()
	fmt.Println("📋 预期日志关键字：")
	fmt.Println("   - 基础告警: '消费操作告警请求的消息' 或 '新告警已保存'")
	fmt.Println("   - 频繁告警: '接收到频繁告警RocketMQ'")
	fmt.Println("   - 历史操作: '历史操作请求的MQ消息' 或 '保存历史操作记录成功'")
	fmt.Println("   - 告警消息: '收到MQ消息' 或 '处理告警消息'")
	fmt.Println()
	fmt.Println("📋 检查数据库：")
	fmt.Println("   SELECT * FROM t_basic_alarm WHERE equipment_mrid LIKE 'TEST_ALARM%' ORDER BY alarm_time DESC LIMIT 5;")
	fmt.Println("   SELECT * FROM t_history_operate WHERE equipment_mrid LIKE 'TEST_OPERATE%' ORDER BY create_time DESC LIMIT 5;")
}

// ==================== 消息构建函数 ====================

// buildBasicAlarmMessage 构建基础告警测试消息
func buildBasicAlarmMessage() string {
	code := "OPERATION"
	source := "test-producer"
	timestamp := time.Now().UnixMilli()

	equipmentMrid := "TEST_ALARM_EQ_001"
	equipmentName := "测试告警设备001"
	alarmLevel := 1
	alarmState := 1
	operationType := 1
	stationMrid := "TEST_STATION_001"
	feederMrid := "TEST_FEEDER_001"
	alarmTime := time.Now().Format("2006-01-02 15:04:05")
	desc := "基础告警测试消息"

	message := BasicAlarmMqReqInfo{
		Code:   &code,
		Source: &source,
		Time:   &timestamp,
		Data: &BasicAlarmData{
			EquipmentMrid: &equipmentMrid,
			EquipmentName: &equipmentName,
			AlarmLevel:    &alarmLevel,
			AlarmState:    &alarmState,
			OperationType: &operationType,
			StationMrid:   &stationMrid,
			FeederMrid:    &feederMrid,
			Time:          &alarmTime,
			Desc:          &desc,
		},
	}

	jsonBytes, _ := json.Marshal(message)
	return string(jsonBytes)
}

// buildFrequentAlarmMessage 构建频繁告警测试消息
func buildFrequentAlarmMessage() string {
	code := "YXCHG"
	timestamp := time.Now().UnixMilli()
	uuid := fmt.Sprintf("test-yx-uuid-%d", timestamp)

	equipmentMrid := "TEST_FREQ_EQ_001"
	mrid := "TEST_YX_001"
	lastTime := timestamp - 5000 // 5秒前

	yxInfo := YxInfo{
		Mrid:          &mrid,
		EquipmentMrid: &equipmentMrid,
		LastTime:      &lastTime,
	}

	message := YxChangeInfo{
		Code: &code,
		Time: &timestamp,
		Uuid: &uuid,
		Data: []*YxInfo{&yxInfo},
	}

	jsonBytes, _ := json.Marshal(message)
	return string(jsonBytes)
}

// buildHistoryOperateMessage 构建历史操作测试消息
func buildHistoryOperateMessage() string {
	code := "ADD_HISTORY_OPERATE"

	equipmentMrid := "TEST_OPERATE_EQ_001"
	operatorName := "测试操作员"
	operateTime := time.Now().Format("2006-01-02 15:04:05")

	operateData := HistoryOperateData{
		EquipmentMrid: &equipmentMrid,
		Type:          1, // 操作类型
		OperatorName:  &operatorName,
		OperateTime:   &operateTime,
	}

	message := HistoryOperateMqReqInfo{
		Code: &code,
		Data: []*HistoryOperateData{&operateData},
	}

	jsonBytes, _ := json.Marshal(message)
	return string(jsonBytes)
}

// buildAlarmMessage 构建告警推送测试消息
func buildAlarmMessage() string {
	code := "PUSH_ALARM"
	timestamp := time.Now().UnixMilli()

	message := AlarmMessagePushInfo{
		Code: &code,
		Time: &timestamp,
		Data: &AlarmMessageData{
			Mrid:          "Vs0UdcF0gJE", // 过压告警
			StationMrid:   "PD_2027589069609996288",
			EquipmentMrid: "Vs0UdcF0gJE",
			AlarmValue:    1,
			Time:          timestamp,
			RadioAreaMrid: "2027621788607942656",
		},
	}

	jsonBytes, _ := json.Marshal(message)
	return string(jsonBytes)
}
