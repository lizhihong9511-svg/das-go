package mqtthandler

import (
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

const (
	// mqttHealthCheckInterval 连接状态巡检间隔
	mqttHealthCheckInterval = 30 * time.Second
	// mqttHealthUnhealthyThreshold 连接连续不可用多久后判定为异常并打印告警日志
	mqttHealthUnhealthyThreshold = 60 * time.Second
	// mqttHealthStatusHealthy 连接正常
	mqttHealthStatusHealthy = "healthy"
	// mqttHealthStatusDegraded 连接断开/重连中
	mqttHealthStatusDegraded = "degraded"
)

// MQTTHealth MQTT 连接健康状态快照
type MQTTHealth struct {
	// Initialized 客户端是否已初始化
	Initialized bool `json:"initialized"`
	// Connected 连接是否真正可用（IsConnectionOpen 为 true）
	Connected bool `json:"connected"`
	// Reconnecting 是否处于自动重连中
	Reconnecting bool `json:"reconnecting"`
	// LastConnectedAt 最近一次连接成功时间（RFC3339）
	LastConnectedAt string `json:"lastConnectedAt"`
	// LastDisconnectedAt 最近一次断开时间（RFC3339）
	LastDisconnectedAt string `json:"lastDisconnectedAt"`
	// DisconnectedSince 本次断开开始时间（RFC3339），当前已连接时为空
	DisconnectedSince string `json:"disconnectedSince"`
	// DisconnectedSeconds 已断开时长（秒），当前已连接时为 0
	DisconnectedSeconds int64 `json:"disconnectedSeconds"`
	// DisconnectCount 累计断开次数
	DisconnectCount int64 `json:"disconnectCount"`
	// LastError 最近一次断线错误
	LastError string `json:"lastError"`
	// CheckedAt 状态采集时间（RFC3339）
	CheckedAt string `json:"checkedAt"`
	// Status 健康状态：healthy / degraded
	Status string `json:"status"`
}

// mqttConnectionState 连接状态查询接口
//
// 只依赖 paho Client 的两个状态查询方法，便于单测替身；
// mt.Client 天然满足该接口。
type mqttConnectionState interface {
	// IsConnected 断线重连过程中同样返回 true
	IsConnected() bool
	// IsConnectionOpen 只有真正建连成功才返回 true
	IsConnectionOpen() bool
}

// mqttHealthMonitor MQTT 连接健康状态监控器
//
// 职责：
//  1. 记录连接状态变迁（连接成功/断开），由 paho 的 OnConnect / OnConnectionLost 回调驱动；
//  2. 周期巡检连接状态，发现"连接不可用持续超过阈值"时打印带断线时长的告警日志，
//     恢复时打印恢复日志——解决原来"断线只有一行 error 日志、无法回答断了多久/断了几次"的问题；
//  3. 对外提供健康状态快照，供 /health/mqtt 端点采集。
//
// 说明（基于 paho.mqtt.golang v1.5.0 的实际行为）：
//   - IsConnected() 在 reconnecting（重连中）状态同样返回 true，
//     所以判断"连接是否真正可用"必须用 IsConnectionOpen()；
//   - 重连中的 Publish(qos=0) 会返回成功但消息实际不发送（假成功），
//     详见 utils/mqtt_send_utils.go 的说明。
type mqttHealthMonitor struct {
	mu       sync.RWMutex
	client   mqttConnectionState
	stopCh   chan struct{}
	stopOnce sync.Once
	started  bool

	// lastConnectedAt 最近一次连接成功时间
	lastConnectedAt time.Time
	// lastDisconnectedAt 最近一次断开时间
	lastDisconnectedAt time.Time
	// disconnectCount 累计断开次数
	disconnectCount int64
	// lastError 最近一次断线错误
	lastError string
	// unhealthySince 首次检测到连接不可用的时间（为零值表示当前连接正常）
	unhealthySince time.Time
	// unhealthyLogged 本次异常是否已打印过告警日志（避免刷屏）
	unhealthyLogged bool
}

var healthMonitor = &mqttHealthMonitor{stopCh: make(chan struct{})}

// StartHealthMonitor 启动 MQTT 连接健康监控
func StartHealthMonitor(client mt.Client) {
	healthMonitor.start(client)
}

// StopHealthMonitor 停止 MQTT 连接健康监控
func StopHealthMonitor() {
	healthMonitor.stop()
}

// GetMQTTHealth 获取当前 MQTT 连接健康状态快照
func GetMQTTHealth() MQTTHealth {
	return healthMonitor.snapshot()
}

func (m *mqttHealthMonitor) start(client mt.Client) {
	m.startWithState(client)
}

// startWithState 启动监控（内部版本，client 可为窄接口，便于单测）
func (m *mqttHealthMonitor) startWithState(client mqttConnectionState) {
	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return
	}
	m.started = true
	m.client = client
	m.mu.Unlock()

	log.Info("启动MQTT连接健康监控")
	go m.loop()
}

func (m *mqttHealthMonitor) stop() {
	m.stopOnce.Do(func() {
		close(m.stopCh)
	})
}

func (m *mqttHealthMonitor) loop() {
	ticker := time.NewTicker(mqttHealthCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			log.Info("MQTT连接健康监控已停止")
			return
		case <-ticker.C:
			m.check()
		}
	}
}

// check 巡检一次连接状态
//
// 告警策略：连接不可用持续超过 mqttHealthUnhealthyThreshold 才判定为异常并打一条 error 日志，
// 同一轮异常期间不重复打印（unhealthyLogged 标记），恢复时打印一条恢复日志。
func (m *mqttHealthMonitor) check() {
	// 先读实时状态（内部用读锁），再取写锁更新状态，避免读写锁自死锁
	connected, reconnecting := m.liveState()

	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if connected {
		// 恢复正常：清掉异常标记
		m.unhealthySince = time.Time{}
		m.unhealthyLogged = false
		return
	}

	if m.unhealthySince.IsZero() {
		m.unhealthySince = now
	}
	if !m.unhealthyLogged && now.Sub(m.unhealthySince) >= mqttHealthUnhealthyThreshold {
		m.unhealthyLogged = true
		state := "已断开"
		if reconnecting {
			state = "重连中"
		}
		log.Errorf("MQTT连接异常(%s), 已持续%v, 累计断开次数: %d, 最近错误: %s",
			state, now.Sub(m.unhealthySince).Truncate(time.Second), m.disconnectCount, m.lastError)
	}
}

// liveState 读取客户端实时连接状态
//   - connected: IsConnectionOpen，只有真正建连成功才为 true
//   - reconnecting: IsConnected 且未 open，即 paho 处于自动重连中
func (m *mqttHealthMonitor) liveState() (connected bool, reconnecting bool) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()

	if client == nil {
		return false, false
	}
	open := client.IsConnectionOpen()
	alive := client.IsConnected()
	return open, alive && !open
}

// recordConnected 记录一次连接成功（由 paho OnConnect 回调触发）
func (m *mqttHealthMonitor) recordConnected() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if !m.unhealthySince.IsZero() {
		log.Infof("MQTT连接已恢复, 本次断开时长: %v, 累计断开次数: %d",
			now.Sub(m.unhealthySince).Truncate(time.Second), m.disconnectCount)
	}
	m.lastConnectedAt = now
	m.lastError = ""
	m.unhealthySince = time.Time{}
	m.unhealthyLogged = false
}

// recordDisconnected 记录一次连接断开（由 paho OnConnectionLost 回调触发）
func (m *mqttHealthMonitor) recordDisconnected(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	m.lastDisconnectedAt = now
	m.disconnectCount++
	if err != nil {
		m.lastError = err.Error()
	}
	if m.unhealthySince.IsZero() {
		m.unhealthySince = now
	}
}

// snapshot 生成健康状态快照
func (m *mqttHealthMonitor) snapshot() MQTTHealth {
	connected, reconnecting := m.liveState()

	m.mu.RLock()
	defer m.mu.RUnlock()

	now := time.Now()
	health := MQTTHealth{
		Initialized:     m.client != nil,
		Connected:       connected,
		Reconnecting:    reconnecting,
		DisconnectCount: m.disconnectCount,
		LastError:       m.lastError,
		CheckedAt:       now.Format(time.RFC3339),
		Status:          mqttHealthStatusHealthy,
	}
	if !m.lastConnectedAt.IsZero() {
		health.LastConnectedAt = m.lastConnectedAt.Format(time.RFC3339)
	}
	if !m.lastDisconnectedAt.IsZero() {
		health.LastDisconnectedAt = m.lastDisconnectedAt.Format(time.RFC3339)
	}
	if !m.unhealthySince.IsZero() {
		health.DisconnectedSince = m.unhealthySince.Format(time.RFC3339)
		health.DisconnectedSeconds = int64(now.Sub(m.unhealthySince).Seconds())
	}
	if !connected {
		health.Status = mqttHealthStatusDegraded
	}
	return health
}
