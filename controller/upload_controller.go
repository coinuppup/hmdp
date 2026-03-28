package controller

import (
	"hmdp-go/model"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// UploadController 上传控制器
type UploadController struct {
	// 后续可以添加配置
}

// NewUploadController 创建上传控制器
func NewUploadController() *UploadController {
	return &UploadController{}
}

// RegisterRoutes 注册路由
func (c *UploadController) RegisterRoutes(r *gin.Engine) {
	uploadGroup := r.Group("/upload")
	{
		// 上传文件
		uploadGroup.POST("/", c.upload)
	}
}

// upload 上传文件
func (c *UploadController) upload(ctx *gin.Context) {
	// 获取上传的文件
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.Result{Code: 400, Message: "文件上传失败"})
		return
	}

	// 确保上传目录存在
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "创建上传目录失败"})
		return
	}

	// 生成文件路径
	filename := filepath.Join(uploadDir, file.Filename)

	// 保存文件
	if err := ctx.SaveUploadedFile(file, filename); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.Result{Code: 500, Message: "保存文件失败"})
		return
	}

	// 返回文件URL
	fileURL := "/uploads/" + file.Filename
	ctx.JSON(http.StatusOK, model.Result{Code: 200, Message: "OK", Data: fileURL})
}
