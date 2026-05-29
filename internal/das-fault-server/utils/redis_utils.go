package utils

import (
	"fmt"

	"git.utapp.cn/das-go/internal/pkg/datasource"
	"github.com/redis/go-redis/v9"
)

/**
 * @author wangshuo1
 * @time 2026/5/25 10:11
 * @desc
 * @version 1.0
 */

func RedisDB(dbName string) (*redis.Client, error) {
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		logger.Error("Redis管理器实例为空")
		return nil, fmt.Errorf("redis管理器实例为空")
	}

	redisDatabase, err := redisMgr.GetClient(dbName)
	if err != nil {
		return nil, err
	}

	return redisDatabase.Client, nil
}
