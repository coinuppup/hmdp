package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// FollowController 关注控制器
type FollowController struct {
	followService *service.FollowService
}

// NewFollowController 创建关注控制器
func NewFollowController(followService *service.FollowService) *FollowController {
	return &FollowController{
		followService: followService,
	}
}

// RegisterRoutes 注册路由
func (c *FollowController) RegisterRoutes(r *gin.Engine) {
	followGroup := r.Group("/follow")
	{
		// 关注用户
		followGroup.POST("/", c.follow)
		// 取消关注
		followGroup.DELETE("/:id", c.unfollow)
		// 获取粉丝列表
		followGroup.GET("/followers/:id", c.getFollowers)
		// 获取关注列表
		followGroup.GET("/followings/:id", c.getFollowings)
		// 判断是否已关注
		followGroup.GET("/is-follow/:id", c.isFollow)
		// 获取共同关注
		followGroup.GET("/commons/:id", c.getFollowCommons)
	}
}

// follow 关注用户
func (c *FollowController) follow(ctx *gin.Context) {
	var req struct {
		FollowUserID int64 `json:"followUserId" binding:"required"`
		IsFollow     bool  `json:"isFollow" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "参数错误"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	err := c.followService.Follow(userID.(int64), req.FollowUserID, req.IsFollow)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "操作失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// unfollow 取消关注
func (c *FollowController) unfollow(ctx *gin.Context) {
	idStr := ctx.Param("id")
	followUserID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	err = c.followService.Follow(userID.(int64), followUserID, false)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "操作失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// getFollowers 获取粉丝列表
func (c *FollowController) getFollowers(ctx *gin.Context) {
	idStr := ctx.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	followers, err := c.followService.GetFansList(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取粉丝列表失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: followers})
}

// getFollowings 获取关注列表
func (c *FollowController) getFollowings(ctx *gin.Context) {
	idStr := ctx.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	followings, err := c.followService.GetFollowList(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取关注列表失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: followings})
}

// isFollow 判断是否已关注
func (c *FollowController) isFollow(ctx *gin.Context) {
	idStr := ctx.Param("id")
	followUserID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	isFollow, err := c.followService.IsFollow(userID.(int64), followUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "查询失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: isFollow})
}

// getFollowCommons 获取共同关注
func (c *FollowController) getFollowCommons(ctx *gin.Context) {
	idStr := ctx.Param("id")
	targetID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的用户ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	commons, err := c.followService.GetFollowCommons(userID.(int64), targetID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "获取共同关注失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: commons})
}
