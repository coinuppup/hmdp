package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// VoucherOrderController 订单控制器
type VoucherOrderController struct {
	voucherOrderService *service.VoucherOrderService
}

// NewVoucherOrderController 创建订单控制器
func NewVoucherOrderController(voucherOrderService *service.VoucherOrderService) *VoucherOrderController {
	return &VoucherOrderController{
		voucherOrderService: voucherOrderService,
	}
}

// RegisterRoutes 注册路由
func (c *VoucherOrderController) RegisterRoutes(r *gin.Engine) {
	orderGroup := r.Group("/voucher-order")
	{
		// 秒杀下单
		orderGroup.POST("/seckill/:id", c.seckillVoucher)
		// 获取用户订单列表
		orderGroup.GET("/list", c.getUserOrders)
	}
}

// seckillVoucher 秒杀下单
func (c *VoucherOrderController) seckillVoucher(ctx *gin.Context) {
	idStr := ctx.Param("id")
	voucherID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的优惠券ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	orderID, err := c.voucherOrderService.SeckillVoucher(voucherID, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "秒杀失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: orderID})
}

// getUserOrders 获取用户订单列表
func (c *VoucherOrderController) getUserOrders(ctx *gin.Context) {
	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	orders, err := c.voucherOrderService.GetUserOrders(userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取订单列表失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: orders})
}
