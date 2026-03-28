package main

import (
	"log"

	"hmdp-go/config"
	"hmdp-go/middleware"
	"hmdp-go/router"
	"hmdp-go/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	cfg := config.Load()

	// 初始化数据库
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 初始化Redis
	rdb := config.InitRedis(cfg)

	// 初始化Redis ID Worker
	utils.InitRedisIDWorker(rdb)

	// 初始化CacheClient
	utils.InitCacheClient(rdb)

	// 初始化Kafka
	utils.InitKafka()

	// 初始化本地缓存
	utils.InitLocalCache()

	// 初始化Gin
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// 注册路由
	router.RegisterRoutes(r, db, rdb)

	// 启动服务器
	log.Printf("Server starting on :%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
