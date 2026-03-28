package controller

import (
	"hmdp-go/model"
	"hmdp-go/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// BlogController 博客控制器
type BlogController struct {
	blogService *service.BlogService
}

// NewBlogController 创建博客控制器
func NewBlogController(blogService *service.BlogService) *BlogController {
	return &BlogController{
		blogService: blogService,
	}
}

// BlogCommentsController 博客评论控制器
type BlogCommentsController struct {
	blogCommentsService *service.BlogCommentsService
}

// NewBlogCommentsController 创建博客评论控制器
func NewBlogCommentsController(blogCommentsService *service.BlogCommentsService) *BlogCommentsController {
	return &BlogCommentsController{
		blogCommentsService: blogCommentsService,
	}
}

// RegisterRoutes 注册路由
func (c *BlogController) RegisterRoutes(r *gin.Engine) {
	blogGroup := r.Group("/blog")
	{
		// 根据ID获取博客
		blogGroup.GET("/:id", c.getBlogById)
		// 分页查询博客
		blogGroup.GET("/list", c.queryHotBlog)
		// 根据用户ID查询博客
		blogGroup.GET("/of/user", c.queryBlogOfUser)
		// 点赞
		blogGroup.POST("/like/:id", c.likeBlog)
		// 取消点赞
		blogGroup.DELETE("/like/:id", c.unlikeBlog)
		// 新增博客
		blogGroup.POST("", c.saveBlog)
		// 更新博客
		blogGroup.PUT("", c.updateBlog)
		// 删除博客
		blogGroup.DELETE("/:id", c.deleteBlog)
		// 获取关注的博客
		blogGroup.GET("/of/follow", c.queryBlogOfFollow)
	}
}

// RegisterRoutes 注册路由
func (c *BlogCommentsController) RegisterRoutes(r *gin.Engine) {
	commentGroup := r.Group("/blog-comments")
	{
		// 根据博客ID查询评论
		commentGroup.GET("/of/blog", c.queryCommentsByBlogId)
		// 新增评论
		commentGroup.POST("", c.saveComment)
		// 删除评论
		commentGroup.DELETE("/:id", c.deleteComment)
	}
}

// getBlogById 根据ID获取博客
func (c *BlogController) getBlogById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的博客ID"})
		return
	}

	blog, err := c.blogService.GetBlogByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: blog})
}

// queryHotBlog 分页查询热门博客
func (c *BlogController) queryHotBlog(ctx *gin.Context) {
	currentStr := ctx.Query("current")
	current, err := strconv.Atoi(currentStr)
	if err != nil || current < 1 {
		current = 1
	}

	blogs, err := c.blogService.GetHotBlogs(current)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "查询博客失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: blogs})
}

// queryBlogOfUser 根据用户ID查询博客
func (c *BlogController) queryBlogOfUser(ctx *gin.Context) {
	// TODO: 实现根据用户ID查询博客功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// likeBlog 点赞
func (c *BlogController) likeBlog(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的博客ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	err = c.blogService.LikeBlog(id, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "点赞失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// unlikeBlog 取消点赞
func (c *BlogController) unlikeBlog(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "无效的博客ID"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	err = c.blogService.LikeBlog(id, userID.(int64)) // 复用LikeBlog方法，会自动切换点赞/取消点赞
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "取消点赞失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// saveBlog 新增博客
func (c *BlogController) saveBlog(ctx *gin.Context) {
	var blog model.Blog
	if err := ctx.ShouldBindJSON(&blog); err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "参数错误"})
		return
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	id, err := c.blogService.SaveBlog(&blog, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "保存博客失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: id})
}

// updateBlog 更新博客
func (c *BlogController) updateBlog(ctx *gin.Context) {
	// TODO: 实现更新博客功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// deleteBlog 删除博客
func (c *BlogController) deleteBlog(ctx *gin.Context) {
	// TODO: 实现删除博客功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// queryBlogOfFollow 获取关注的博客
func (c *BlogController) queryBlogOfFollow(ctx *gin.Context) {
	maxStr := ctx.Query("max")
	offsetStr := ctx.Query("offset")

	max, err := strconv.ParseInt(maxStr, 10, 64)
	if err != nil {
		max = time.Now().Unix()
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	// 从上下文中获取用户信息
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, model.Result{Code: 401, Message: "未登录"})
		return
	}

	result, err := c.blogService.GetBlogOfFollow(userID.(int64), max, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "查询关注博客失败"})
		return
	}

	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: result})
}

// queryCommentsByBlogId 根据博客ID查询评论
func (c *BlogCommentsController) queryCommentsByBlogId(ctx *gin.Context) {
	// TODO: 实现根据博客ID查询评论功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// saveComment 新增评论
func (c *BlogCommentsController) saveComment(ctx *gin.Context) {
	// TODO: 实现新增评论功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}

// deleteComment 删除评论
func (c *BlogCommentsController) deleteComment(ctx *gin.Context) {
	// TODO: 实现删除评论功能
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK"})
}
