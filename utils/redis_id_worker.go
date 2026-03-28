package utils

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	idWorker     *RedisIDWorker
	idWorkerOnce sync.Once
)

// RedisIDWorker Redis分布式ID生成器
type RedisIDWorker struct {
	rdb            *redis.Client
	beginTimestamp int64
	countBits      uint8
}

// InitRedisIDWorker 初始化ID生成器
func InitRedisIDWorker(rdb *redis.Client) {
	idWorkerOnce.Do(func() {
		idWorker = &RedisIDWorker{
			rdb:            rdb,
			beginTimestamp: 1640995200, // 2022-01-01 00:00:00 UTC
			countBits:      32,
		}
	})
}

// GetIDWorker 获取ID生成器实例
func GetIDWorker() *RedisIDWorker {
	return idWorker
}

// NextID 生成下一个ID
func (w *RedisIDWorker) NextID(keyPrefix string) (int64, error) {
	now := time.Now()
	nowSecond := now.Unix()
	timestamp := nowSecond - w.beginTimestamp

	// 生成当前日期，精确到天
	today := now.Format("20060102")
	key := fmt.Sprintf("icr:%s:%s", keyPrefix, today)

	// 自增长
	count, err := w.rdb.Incr(context.Background(), key).Result()
	if err != nil {
		return 0, err
	}

	// 拼接并返回：时间戳左移32位 + 序列号
	return timestamp<<w.countBits | count, nil
}

// GenerateOrderID 生成订单ID
func GenerateOrderID() (int64, error) {
	return GetIDWorker().NextID("order")
}

// NextID 生成下一个ID（全局函数）
func NextID(keyPrefix string) int64 {
	id, err := GetIDWorker().NextID(keyPrefix)
	if err != nil {
		// 出错时返回当前时间戳
		return time.Now().UnixNano() / 1000000
	}
	return id
}
