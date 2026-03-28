package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	cacheClient     *CacheClient
	cacheClientOnce sync.Once
)

// CacheClient Redis缓存客户端
type CacheClient struct {
	rdb *redis.Client
}

// RedisData 带逻辑过期时间的数据
type RedisData struct {
	Data       interface{} `json:"data"`
	ExpireTime time.Time   `json:"expireTime"`
}

// InitCacheClient 初始化缓存客户端
func InitCacheClient(rdb *redis.Client) {
	cacheClientOnce.Do(func() {
		cacheClient = &CacheClient{rdb: rdb}
	})
}

// GetCacheClient 获取缓存客户端实例
func GetCacheClient() *CacheClient {
	return cacheClient
}

// Set 设置缓存
func (c *CacheClient) Set(key string, value interface{}, ttl time.Duration) error {
	jsonStr, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.rdb.Set(context.Background(), key, jsonStr, ttl).Err()
}

// SetWithLogicalExpire 设置逻辑过期时间的缓存
func (c *CacheClient) SetWithLogicalExpire(key string, value interface{}, ttl time.Duration) error {
	data := RedisData{
		Data:       value,
		ExpireTime: time.Now().Add(ttl),
	}
	jsonStr, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.rdb.Set(context.Background(), key, jsonStr, 0).Err()
}

// Get 获取缓存
func (c *CacheClient) Get(key string) (string, error) {
	return c.rdb.Get(context.Background(), key).Result()
}

// QueryWithPassThrough 缓存穿透解决方案
func QueryWithPassThrough[T any](
	keyPrefix string,
	id interface{},
	typeName string,
	dbFallback func(interface{}) (*T, error),
	ttl time.Duration,
) (*T, error) {
	key := fmt.Sprintf("%s%v", keyPrefix, id)

	// 先从本地缓存查询
	if localCache != nil {
		if value, ok := localCache.Get(key); ok {
			if data, ok := value.(*T); ok {
				return data, nil
			}
		}
	}

	// 从Redis查询
	jsonStr, err := cacheClient.rdb.Get(context.Background(), key).Result()

	if err == redis.Nil {
		// Redis不存在，查询数据库
		data, err := dbFallback(id)
		if err != nil {
			return nil, err
		}
		if data == nil {
			// 数据库不存在，写入空值，防止缓存穿透
			cacheClient.rdb.Set(context.Background(), key, "", time.Duration(CacheNullTTL)*time.Second)
			return nil, nil
		}
		// 数据库存在，写入Redis和本地缓存
		cacheClient.Set(key, data, ttl)
		if localCache != nil {
			localCache.Set(key, data, ttl)
		}
		return data, nil
	}

	if err != nil {
		return nil, err
	}

	// 判断是否为空值
	if jsonStr == "" {
		return nil, nil
	}

	// 存在，反序列化
	var result T
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}

	// 写入本地缓存
	if localCache != nil {
		localCache.Set(key, &result, ttl)
	}

	return &result, nil
}

// QueryWithLogicalExpire 缓存击穿解决方案（逻辑过期）
func QueryWithLogicalExpire[T any](
	keyPrefix string,
	id interface{},
	dbFallback func(interface{}) (*T, error),
	ttl time.Duration,
) (*T, error) {
	key := fmt.Sprintf("%s%v", keyPrefix, id)
	lockKey := LockShopKey + fmt.Sprintf("%v", id)

	// 先从本地缓存查询
	if localCache != nil {
		if value, ok := localCache.Get(key); ok {
			if data, ok := value.(*T); ok {
				return data, nil
			}
		}
	}

	// 从Redis查询
	jsonStr, err := cacheClient.rdb.Get(context.Background(), key).Result()

	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 命中，反序列化
	var redisData RedisData
	if err := json.Unmarshal([]byte(jsonStr), &redisData); err != nil {
		return nil, err
	}

	// 转换为具体类型
	jsonBytes, _ := json.Marshal(redisData.Data)
	var data T
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		return nil, err
	}

	// 判断是否过期
	if redisData.ExpireTime.After(time.Now()) {
		// 未过期，写入本地缓存并返回
		if localCache != nil {
			localCache.Set(key, &data, redisData.ExpireTime.Sub(time.Now()))
		}
		return &data, nil
	}

	// 已过期，尝试获取锁
	locked, _ := TryLock(lockKey, LockShopTTL)
	if locked {
		// 获取锁成功，异步重建缓存
		go func() {
			defer Unlock(lockKey)
			newData, err := dbFallback(id)
			if err != nil || newData == nil {
				return
			}
			cacheClient.SetWithLogicalExpire(key, newData, ttl)
			// 同时更新本地缓存
			if localCache != nil {
				localCache.Set(key, newData, ttl)
			}
		}()
	}

	// 返回过期数据（异步重建）
	return &data, nil
}

// Del 删除缓存
func (c *CacheClient) Del(key string) error {
	// 删除本地缓存
	if localCache != nil {
		localCache.Delete(key)
	}
	// 删除Redis缓存
	return c.rdb.Del(context.Background(), key).Err()
}
