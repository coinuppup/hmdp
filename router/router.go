package router

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"hmdp-go/controller"
	"hmdp-go/repository"
	"hmdp-go/service"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 注册用户相关路由
	registerUserRoutes(r, db, rdb)

	// 注册商铺相关路由
	registerShopRoutes(r, db, rdb)

	// 注册商铺类型相关路由
	registerShopTypeRoutes(r, db, rdb)

	// 注册博客相关路由
	registerBlogRoutes(r, db, rdb)

	// 注册博客评论相关路由
	registerBlogCommentsRoutes(r, db, rdb)

	// 注册优惠券相关路由
	registerVoucherRoutes(r, db, rdb)

	// 注册订单相关路由
	registerVoucherOrderRoutes(r, db, rdb)

	// 注册关注相关路由
	registerFollowRoutes(r, db, rdb)

	// 注册上传相关路由
	registerUploadRoutes(r, db, rdb)
}

// 注册用户相关路由
func registerUserRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	userInfoRepo := repository.NewUserInfoRepository(db)

	// 初始化服务
	userService := service.NewUserService(userRepo, userInfoRepo, rdb)
	userInfoService := service.NewUserInfoService(userInfoRepo)

	// 初始化控制器
	userController := controller.NewUserController(userService, userInfoService)

	// 注册路由
	userController.RegisterRoutes(r)
}

// 注册商铺相关路由
func registerShopRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化仓库
	shopRepo := repository.NewShopRepository(db)
	shopTypeRepo := repository.NewShopTypeRepository(db)

	// 初始化服务
	shopService := service.NewShopService(shopRepo, shopTypeRepo, rdb)

	// 初始化控制器
	shopController := controller.NewShopController(shopService)

	// 注册路由
	shopController.RegisterRoutes(r)
}

// 注册商铺类型相关路由
func registerShopTypeRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化仓库
	shopTypeRepo := repository.NewShopTypeRepository(db)

	// 初始化服务
	shopTypeService := service.NewShopTypeService(shopTypeRepo, rdb)

	// 初始化控制器
	shopTypeController := controller.NewShopTypeController(shopTypeService)

	// 注册路由
	shopTypeController.RegisterRoutes(r)
}

// 注册博客相关路由
func registerBlogRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化仓库
	blogRepo := repository.NewBlogRepository(db)
	userRepo := repository.NewUserRepository(db)
	followRepo := repository.NewFollowRepository(db)

	// 初始化服务
	blogService := service.NewBlogService(blogRepo, userRepo, followRepo, rdb)

	// 初始化控制器
	blogController := controller.NewBlogController(blogService)

	// 注册路由
	blogController.RegisterRoutes(r)
}

// 注册博客评论相关路由
func registerBlogCommentsRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化服务
	blogCommentsService := service.NewBlogCommentsService()

	// 初始化控制器
	blogCommentsController := controller.NewBlogCommentsController(blogCommentsService)

	// 注册路由
	blogCommentsController.RegisterRoutes(r)
}

// 注册优惠券相关路由
func registerVoucherRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化服务
	voucherService := service.NewVoucherService(rdb)

	// 初始化控制器
	voucherController := controller.NewVoucherController(voucherService)

	// 注册路由
	voucherController.RegisterRoutes(r)
}

// 注册订单相关路由
func registerVoucherOrderRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化服务
	voucherOrderService := service.NewVoucherOrderService(rdb)

	// 初始化控制器
	voucherOrderController := controller.NewVoucherOrderController(voucherOrderService)

	// 注册路由
	voucherOrderController.RegisterRoutes(r)
}

// 注册关注相关路由
func registerFollowRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化仓库
	followRepo := repository.NewFollowRepository(db)
	userRepo := repository.NewUserRepository(db)

	// 初始化服务
	followService := service.NewFollowService(followRepo, userRepo, rdb)

	// 初始化控制器
	followController := controller.NewFollowController(followService)

	// 注册路由
	followController.RegisterRoutes(r)
}

// 注册上传相关路由
func registerUploadRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化控制器
	uploadController := controller.NewUploadController()

	// 注册路由
	uploadController.RegisterRoutes(r)

	// 静态文件服务
	r.Static("/uploads", "./uploads")
}
