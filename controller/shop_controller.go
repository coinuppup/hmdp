package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ShopController 商铺控制器
type ShopController struct {
	shopService *service.ShopService
}

// NewShopController 创建商铺控制器
func NewShopController(shopService *service.ShopService) *ShopController {
	return &ShopController{
		shopService: shopService,
	}
}

// ShopTypeController 商铺类型控制器
type ShopTypeController struct {
	shopTypeService *service.ShopTypeService
}

// NewShopTypeController 创建商铺类型控制器
func NewShopTypeController(shopTypeService *service.ShopTypeService) *ShopTypeController {
	return &ShopTypeController{
		shopTypeService: shopTypeService,
	}
}

// RegisterRoutes 注册路由
func (c *ShopController) RegisterRoutes(r *gin.Engine) {
	shopGroup := r.Group("/shop")
	{
		// 根据ID获取商铺
		shopGroup.GET("/:id", c.getShopById)
		// 分页查询商铺
		shopGroup.GET("/list", c.queryShopByType)
		// 新增商铺
		shopGroup.POST("", c.createShop)
		// 更新商铺
		shopGroup.PUT("", c.updateShop)
		// 删除商铺
		shopGroup.DELETE("/:id", c.deleteShop)
	}
}

// RegisterRoutes 注册路由
func (c *ShopTypeController) RegisterRoutes(r *gin.Engine) {
	shopTypeGroup := r.Group("/shop-type")
	{
		// 获取所有商铺类型
		shopTypeGroup.GET("/list", c.getTypeList)
		// 新增商铺类型
		shopTypeGroup.POST("", c.createShopType)
		// 更新商铺类型
		shopTypeGroup.PUT("", c.updateShopType)
		// 删除商铺类型
		shopTypeGroup.DELETE("/:id", c.deleteShopType)
	}
}

// getShopById 根据ID获取商铺
func (c *ShopController) getShopById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的商铺ID"})
		return
	}

	shop, err := c.shopService.GetShopByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取商铺失败"})
		return
	}

	if shop == nil {
		ctx.JSON(http.StatusNotFound, model.Result{Code: 404, Message: "商铺不存在"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: shop})
}

// queryShopByType 根据类型查询商铺
func (c *ShopController) queryShopByType(ctx *gin.Context) {
	typeIDStr := ctx.Query("typeId")
	currentStr := ctx.Query("current")
	xStr := ctx.Query("x")
	yStr := ctx.Query("y")

	typeID, err := strconv.ParseInt(typeIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的类型ID"})
		return
	}

	current, err := strconv.Atoi(currentStr)
	if err != nil || current < 1 {
		current = 1
	}

	var x, y float64
	if xStr != "" {
		x, _ = strconv.ParseFloat(xStr, 64)
	}
	if yStr != "" {
		y, _ = strconv.ParseFloat(yStr, 64)
	}

	shops, err := c.shopService.QueryShopByType(typeID, current, x, y)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "查询商铺失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: shops})
}

// createShop 新增商铺
func (c *ShopController) createShop(ctx *gin.Context) {
	// TODO: 实现新增商铺功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// updateShop 更新商铺
func (c *ShopController) updateShop(ctx *gin.Context) {
	var shop model.Shop
	if err := ctx.ShouldBindJSON(&shop); err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "参数错误"})
		return
	}

	err := c.shopService.UpdateShop(&shop)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// deleteShop 删除商铺
func (c *ShopController) deleteShop(ctx *gin.Context) {
	// TODO: 实现删除商铺功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// getTypeList 获取所有商铺类型
func (c *ShopTypeController) getTypeList(ctx *gin.Context) {
	types, err := c.shopTypeService.GetShopTypes()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取商铺类型失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: types})
}

// createShopType 新增商铺类型
func (c *ShopTypeController) createShopType(ctx *gin.Context) {
	// TODO: 实现新增商铺类型功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// updateShopType 更新商铺类型
func (c *ShopTypeController) updateShopType(ctx *gin.Context) {
	// TODO: 实现更新商铺类型功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// deleteShopType 删除商铺类型
func (c *ShopTypeController) deleteShopType(ctx *gin.Context) {
	// TODO: 实现删除商铺类型功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}
