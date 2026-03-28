package utils

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// SimpleRedisLock 简单Redis分布式锁
type SimpleRedisLock struct {
	rdb        *redis.Client
	name       string
	identifier string
	ttl        int64
	cancel     context.CancelFunc
	mu         sync.Mutex
}

// NewSimpleRedisLock 创建分布式锁
func NewSimpleRedisLock(rdb *redis.Client, name string) *SimpleRedisLock {
	return &SimpleRedisLock{
		rdb:        rdb,
		name:       "lock:" + name,
		identifier: uuid.New().String(),
	}
}

// TryLock 尝试获取锁
func (l *SimpleRedisLock) TryLock(ttl int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	ok, err := l.rdb.SetNX(context.Background(), l.name, l.identifier, time.Duration(ttl)*time.Second).Result()
	if err != nil || !ok {
		return false
	}

	// 记录TTL并启动自动续期
	l.ttl = ttl
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	go l.renewLock(ctx)

	return true
}

// Unlock 释放锁（使用Lua脚本保证原子性）
func (l *SimpleRedisLock) Unlock() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// 取消自动续期
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}

	script := `
		if redis.call('get', KEYS[1]) == ARGV[1] then
			return redis.call('del', KEYS[1])
		else
			return 0
		end
	`
	_, err := l.rdb.Eval(context.Background(), script, []string{l.name}, l.identifier).Result()
	return err
}

// renewLock 自动续期锁
func (l *SimpleRedisLock) renewLock(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(l.ttl/3) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 续期锁
			script := `
				if redis.call('get', KEYS[1]) == ARGV[1] then
					return redis.call('expire', KEYS[1], ARGV[2])
				else
					return 0
				end
			`
			l.rdb.Eval(context.Background(), script, []string{l.name}, l.identifier, l.ttl)
		}
	}
}

// TryLock 尝试获取锁（全局函数）
func TryLock(key string, ttl int64) (bool, error) {
	ok, err := cacheClient.rdb.SetNX(context.Background(), key, "1", time.Duration(ttl)*time.Second).Result()
	return ok, err
}

// Unlock 释放锁（全局函数）
func Unlock(key string) error {
	return cacheClient.rdb.Del(context.Background(), key).Err()
}

// TryLockWithUUID 使用UUID获取锁
func TryLockWithUUID(key string, ttl int64) (string, bool) {
	identifier := uuid.New().String()
	ok, _ := cacheClient.rdb.SetNX(context.Background(), key, identifier, time.Duration(ttl)*time.Second).Result()
	if ok {
		return identifier, true
	}
	return "", false
}

// UnlockWithUUID 使用UUID释放锁
func UnlockWithUUID(key string, identifier string) error {
	script := `
		if redis.call('get', KEYS[1]) == ARGV[1] then
			return redis.call('del', KEYS[1])
		else
			return 0
		end
	`
	_, err := cacheClient.rdb.Eval(context.Background(), script, []string{key}, identifier).Result()
	return err
}

// AcquireLock 获取锁，支持重试
func AcquireLock(key string, ttl int64, retry int, delay time.Duration) bool {
	for i := 0; i < retry; i++ {
		ok, _ := TryLock(key, ttl)
		if ok {
			return true
		}
		time.Sleep(delay)
	}
	return false
}

// AcquireHotKeyLock 获取热点数据锁，使用指数退避策略
func AcquireHotKeyLock(key string, ttl int64) bool {
	// 热点数据使用更长的锁时间和更短的重试间隔
	return AcquireLock(key, ttl*2, 5, time.Millisecond*10)
}
