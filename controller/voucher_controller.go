package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// VoucherController 优惠券控制器
type VoucherController struct {
	voucherService *service.VoucherService
}

// NewVoucherController 创建优惠券控制器
func NewVoucherController(voucherService *service.VoucherService) *VoucherController {
	return &VoucherController{
		voucherService: voucherService,
	}
}

// RegisterRoutes 注册路由
func (c *VoucherController) RegisterRoutes(r *gin.Engine) {
	voucherGroup := r.Group("/voucher")
	{
		// 获取店铺优惠券
		voucherGroup.GET("/list", c.queryVoucherOfShop)
		// 新增优惠券
		voucherGroup.POST("", c.addVoucher)
		// 新增秒杀优惠券
		voucherGroup.POST("/seckill", c.addSeckillVoucher)
	}
}

// queryVoucherOfShop 获取店铺优惠券
func (c *VoucherController) queryVoucherOfShop(ctx *gin.Context) {
	shopIDStr := ctx.Query("shopId")
	shopID, err := strconv.ParseInt(shopIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的店铺ID"})
		return
	}

	vouchers, err := c.voucherService.GetVoucherOfShop(shopID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取优惠券失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: vouchers})
}

// addVoucher 新增优惠券
func (c *VoucherController) addVoucher(ctx *gin.Context) {
	// TODO: 实现新增优惠券功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// addSeckillVoucher 新增秒杀优惠券
func (c *VoucherController) addSeckillVoucher(ctx *gin.Context) {
	var voucher model.Voucher
	if err := ctx.ShouldBindJSON(&voucher); err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "参数错误"})
		return
	}

	err := c.voucherService.AddSeckillVoucher(&voucher)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "添加秒杀优惠券失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}
