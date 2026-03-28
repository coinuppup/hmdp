package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	userService     *service.UserService
	userInfoService *service.UserInfoService
}

// NewUserController 创建用户控制器
func NewUserController(userService *service.UserService, userInfoService *service.UserInfoService) *UserController {
	return &UserController{
		userService:     userService,
		userInfoService: userInfoService,
	}
}

// RegisterRoutes 注册路由
func (c *UserController) RegisterRoutes(r *gin.Engine) {
	userGroup := r.Group("/user")
	{
		// 发送验证码
		userGroup.POST("/code", c.sendCode)
		// 登录
		userGroup.POST("/login", c.login)
		// 登出
		userGroup.POST("/logout", c.logout)
		// 获取当前用户信息
		userGroup.GET("/me", c.me)
		// 获取用户详情
		userGroup.GET("/info/:id", c.info)
		// 根据ID查询用户
		userGroup.GET("/:id", c.queryUserById)
		// 签到
		userGroup.POST("/sign", c.sign)
		// 获取连续签到次数
		userGroup.GET("/sign/count", c.signCount)
	}
}

// sendCode 发送手机验证码
func (c *UserController) sendCode(ctx *gin.Context) {
	phone := ctx.Query("phone")
	if phone == "" {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "手机号不能为空"})
		return
	}

	err := c.userService.SendCode(phone)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// login 登录
func (c *UserController) login(ctx *gin.Context) {
	var loginForm service.LoginFormDTO
	if err := ctx.ShouldBindJSON(&loginForm); err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "参数错误"})
		return
	}

	token, err := c.userService.Login(loginForm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: token})
}

// logout 登出
func (c *UserController) logout(ctx *gin.Context) {
	// TODO: 实现登出功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// me 获取当前登录的用户
func (c *UserController) me(ctx *gin.Context) {
	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	user, err := c.userService.GetUserByID(userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取用户信息失败"})
		return
	}

	if user == nil {
		ctx.JSON(http.StatusNotFound, model.Result{Code: 404, Message: "用户不存在"})
		return
	}

	// 转换为UserDTO
	userDTO := service.UserDTO{
		ID:       user.ID,
		Phone:    user.Phone,
		NickName: user.NickName,
		Icon:     user.Icon,
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: userDTO})
}

// info 获取用户详情
func (c *UserController) info(ctx *gin.Context) {
	idStr := ctx.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	info, err := c.userInfoService.GetByUserID(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取用户详情失败"})
		return
	}

	if info == nil {
		ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
		return
	}

	// 清除时间字段（在Go中time.Time是值类型，不能为nil）
	// 这里我们可以设置为零值
	info.CreateTime = time.Time{}
	info.UpdateTime = time.Time{}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: info})
}

// queryUserById 根据ID查询用户
func (c *UserController) queryUserById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取用户信息失败"})
		return
	}

	if user == nil {
		ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
		return
	}

	// 转换为UserDTO
	userDTO := service.UserDTO{
		ID:       user.ID,
		Phone:    user.Phone,
		NickName: user.NickName,
		Icon:     user.Icon,
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: userDTO})
}

// sign 签到
func (c *UserController) sign(ctx *gin.Context) {
	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	err := c.userService.Sign(userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "签到失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// signCount 获取连续签到次数
func (c *UserController) signCount(ctx *gin.Context) {
	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	count, err := c.userService.SignCount(userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取签到次数失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: count})
}
