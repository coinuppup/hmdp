package utils

import (
	"sync"
	"time"
)

// LocalCache 本地缓存
type LocalCache struct {
	cache     sync.Map
	expiryMap sync.Map
}

// LocalCacheItem 本地缓存项
type LocalCacheItem struct {
	Value      interface{}
	ExpireTime time.Time
}

var (
	localCache     *LocalCache
	localCacheOnce sync.Once
)

// InitLocalCache 初始化本地缓存
func InitLocalCache() {
	localCacheOnce.Do(func() {
		localCache = &LocalCache{}
		// 启动定时清理过期缓存的 goroutine
		go localCache.cleanExpired()
	})
}

// GetLocalCache 获取本地缓存实例
func GetLocalCache() *LocalCache {
	return localCache
}

// Set 设置本地缓存
func (c *LocalCache) Set(key string, value interface{}, ttl time.Duration) {
	expireTime := time.Now().Add(ttl)
	c.cache.Store(key, LocalCacheItem{
		Value:      value,
		ExpireTime: expireTime,
	})
	c.expiryMap.Store(key, expireTime)
}

// Get 获取本地缓存
func (c *LocalCache) Get(key string) (interface{}, bool) {
	item, ok := c.cache.Load(key)
	if !ok {
		return nil, false
	}

	cacheItem := item.(LocalCacheItem)
	if cacheItem.ExpireTime.Before(time.Now()) {
		// 缓存已过期
		c.cache.Delete(key)
		c.expiryMap.Delete(key)
		return nil, false
	}

	return cacheItem.Value, true
}

// Delete 删除本地缓存
func (c *LocalCache) Delete(key string) {
	c.cache.Delete(key)
	c.expiryMap.Delete(key)
}

// cleanExpired 清理过期缓存
func (c *LocalCache) cleanExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C
		now := time.Now()
		c.expiryMap.Range(func(key, value interface{}) bool {
			expireTime := value.(time.Time)
			if expireTime.Before(now) {
				c.cache.Delete(key)
				c.expiryMap.Delete(key)
			}
			return true
		})
	}
}
