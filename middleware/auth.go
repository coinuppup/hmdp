package middleware

import (
	"hmdp-go/model"
	"hmdp-go/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// 不需要登录的路径
var noAuthPaths = map[string]bool{
	"/user/code":  true,
	"/user/login": true,
	"/blog/hot":   true,
	"/shop/":      true,
	"/shop-type/": true,
	"/upload/":    true,
	"/voucher/":   true,
}

// Auth 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否是免登录路径
		path := c.Request.URL.Path
		for prefix := range noAuthPaths {
			if strings.HasPrefix(path, prefix) {
				c.Next()
				return
			}
		}

		// 从请求头获取token
		token := c.GetHeader("authorization")
		if token == "" {
			c.JSON(200, model.Unauthorized())
			c.Abort()
			return
		}

		// 解析token
		claims, err := utils.ParseToken(token)
		if err != nil {
			c.JSON(200, model.Unauthorized())
			c.Abort()
			return
		}

		// 将用户信息存入context
		userDTO := &model.UserDTO{
			ID:       claims.UserID,
			NickName: claims.NickName,
			Icon:     claims.Icon,
		}
		c.Set("user", userDTO)

		// 刷新token TTL（通过设置新的过期时间）
		// 这里简化处理，实际可以通过Redis存储token

		c.Next()
	}
}

// RefreshToken 刷新token中间件（所有请求都执行）
func RefreshToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取token
		token := c.GetHeader("authorization")
		if token != "" {
			// 解析并验证token
			claims, err := utils.ParseToken(token)
			if err == nil {
				// token有效，刷新过期时间
				newToken, _ := utils.GenerateToken(claims.UserID, claims.NickName, claims.Icon)
				c.Header("authorization", newToken)

				// 将用户信息存入context
				userDTO := &model.UserDTO{
					ID:       claims.UserID,
					NickName: claims.NickName,
					Icon:     claims.Icon,
				}
				c.Set("user", userDTO)
			}
		}

		c.Next()
	}
}

// GetUser 获取当前登录用户
func GetUser(c *gin.Context) *model.UserDTO {
	if user, ok := c.Get("user"); ok {
		return user.(*model.UserDTO)
	}
	return nil
}

// GetUserID 获取当前用户ID
func GetUserID(c *gin.Context) int64 {
	user := GetUser(c)
	if user != nil {
		return user.ID
	}
	return 0
}
