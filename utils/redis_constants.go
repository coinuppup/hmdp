package utils

// Redis常量定义
const (
	// 登录相关
	LoginCodeKey = "login:code:"
	LoginCodeTTL = 2 // 分钟
	LoginUserKey = "login:token:"
	LoginUserTTL = 30 // 分钟

	// 缓存相关
	CacheNullTTL = 2  // 秒
	CacheShopTTL = 30 // 分钟
	CacheShopKey = "cache:shop:"
	LockShopKey  = "lock:shop:"
	LockShopTTL  = 10 // 秒
	CacheTypeKey = "cache:type"

	// 秒杀相关
	SeckillStockKey = "seckill:stock:"

	// 博客相关
	BlogLikedKey = "blog:liked:"
	FeedKey      = "feed:"

	// 商铺GEO
	ShopGeoKey = "shop:geo:"

	// 用户签到
	UserSignKey = "sign:"
)
