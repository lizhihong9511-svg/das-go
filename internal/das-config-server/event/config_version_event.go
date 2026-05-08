package event

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"sync"
)

// ConfigVersionEvent 配置版本信息事件
// 对应Java: ConfigVersionEvent
// 在Go中使用channel和订阅者模式来实现事件机制
type ConfigVersionEvent struct {
	// 配置版本实体映射 map[表名]配置版本实体
	ConfigVersionEntityMap map[string]*api.ConfigVersionEntity
}

// NewConfigVersionEvent 创建配置版本事件实例
func NewConfigVersionEvent(configVersionEntityMap map[string]*api.ConfigVersionEntity) *ConfigVersionEvent {
	return &ConfigVersionEvent{
		ConfigVersionEntityMap: configVersionEntityMap,
	}
}

// ConfigVersionEventHandler 配置版本事件处理器函数类型
type ConfigVersionEventHandler func(event *ConfigVersionEvent)

// ConfigVersionEventPublisher 配置版本事件发布器
type ConfigVersionEventPublisher struct {
	// 存储所有的事件处理器
	handlers []ConfigVersionEventHandler
	// 读写锁，保证并发安全
	mu sync.RWMutex
}

// NewConfigVersionEventPublisher 创建事件发布器
func NewConfigVersionEventPublisher() *ConfigVersionEventPublisher {
	return &ConfigVersionEventPublisher{
		handlers: make([]ConfigVersionEventHandler, 0),
	}
}

// Subscribe 订阅配置版本事件
func (p *ConfigVersionEventPublisher) Subscribe(handler ConfigVersionEventHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers = append(p.handlers, handler)
}

// Publish 发布配置版本事件
func (p *ConfigVersionEventPublisher) Publish(event *ConfigVersionEvent) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, handler := range p.handlers {
		go handler(event) // 异步执行处理器
	}
}

// Unsubscribe 取消订阅（可选）
func (p *ConfigVersionEventPublisher) Unsubscribe(handler ConfigVersionEventHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, h := range p.handlers {
		// 比较函数指针（注意：这种方式在Go中有限制）
		if &h == &handler {
			p.handlers = append(p.handlers[:i], p.handlers[i+1:]...)
			break
		}
	}
}
