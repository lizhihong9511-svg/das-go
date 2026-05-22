package datasource

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	redispkg "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// RedisManager Redis多实例管理器
type RedisManager struct {
	mu      sync.RWMutex
	clients map[string]*redispkg.Redis // name -> Redis client
}

var (
	redisManagerInstance *RedisManager
	redisManagerOnce     sync.Once
)

// GetRedisManager 获取Redis管理器单例
func GetRedisManager() *RedisManager {
	redisManagerOnce.Do(func() {
		redisManagerInstance = &RedisManager{
			clients: make(map[string]*redispkg.Redis),
		}
	})
	return redisManagerInstance
}

// InitFromViper 通过Viper读取Redis配置并初始化Redis管理器
func (m *RedisManager) InitFromViper() error {
	// 使用 viper 读取 redis 配置数组
	var redisInstances []*options.RedisOptions
	if err := viper.UnmarshalKey("redis", &redisInstances); err != nil {
		return err
	}

	// 如果没有配置实例，记录警告并返回
	if len(redisInstances) == 0 {
		log.Warn("未配置Redis实例")
		return nil
	}

	log.Infof("检测到 %d 个Redis实例配置", len(redisInstances))

	// 获取Redis管理器并初始化
	manager := GetRedisManager()
	if err := manager.initRedisClients(redisInstances); err != nil {
		return err
	}

	log.Infof("Redis多实例初始化完成，共初始化 %d 个实例: %v", len(manager.ListClients()), manager.ListClients())
	return nil
}

// initRedisClients 初始化多个Redis实例
func (m *RedisManager) initRedisClients(instances []*options.RedisOptions) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, instance := range instances {
		if !instance.Enable {
			log.Infof("Redis实例 [%s] 未启用，跳过", instance.Name)
			continue
		}

		if _, exists := m.clients[instance.Name]; exists {
			log.Warnf("Redis实例 [%s] 已存在，跳过初始化", instance.Name)
			continue
		}

		log.Infof("初始化Redis实例 [%s] (%s:%d)...", instance.Name, instance.Host, instance.Port)
		redCli := redis.NewClient(&redis.Options{
			Addr:       instance.Host + ":" + strconv.Itoa(instance.Port), // redis地址
			Password:   instance.Password,                                 // redis密码，没有则留空
			DB:         instance.Database,                                 // 默认数据库，默认是0
			MaxRetries: 3,
		})
		client := &redispkg.Redis{
			Client: redCli,
		}
		// 测试连接
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := client.Client.Ping(ctx).Err(); err != nil {
			cancel()
			return fmt.Errorf("Redis实例 [%s] 连接测试失败: %w", instance.Name, err)
		}
		cancel()

		m.clients[instance.Name] = client
		log.Infof("Redis实例 [%s] 初始化成功", instance.Name)
	}

	return nil
}

// GetClient 根据名称获取Redis客户端
func (m *RedisManager) GetClient(name string) (*redispkg.Redis, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	client, exists := m.clients[name]
	if !exists {
		return nil, fmt.Errorf("redis实例 [%s] 不存在", name)
	}

	return client, nil
}

// GetDefaultClient 获取默认Redis客户端
func (m *RedisManager) GetDefaultClient() (*redispkg.Redis, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 优先返回名为 "default" 的实例
	if client, exists := m.clients["default"]; exists {
		return client, nil
	}

	// 否则返回第一个可用的实例
	for name, client := range m.clients {
		log.Debugf("使用Redis实例: %s", name)
		return client, nil
	}

	return nil, fmt.Errorf("没有可用的Redis实例")
}

// CloseAll 关闭所有Redis连接
func (m *RedisManager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for name, client := range m.clients {
		if err := client.Client.Close(); err != nil {
			log.Errorf("关闭Redis实例 [%s] 失败: %v", name, err)
			lastErr = err
		} else {
			log.Infof("Redis实例 [%s] 已关闭", name)
		}
		delete(m.clients, name)
	}

	return lastErr
}

// ListClients 列出所有已初始化的Redis实例名称
func (m *RedisManager) ListClients() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.clients))
	for name := range m.clients {
		names = append(names, name)
	}
	return names
}
