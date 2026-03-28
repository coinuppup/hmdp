package utils

import (
	"context"
	"hmdp-go/model"
)

// contextKey 用于context的key类型
type contextKey string

const userContextKey contextKey = "user"

// SetUserToContext 将用户信息设置到context
func SetUserToContext(ctx context.Context, user *model.UserDTO) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// GetUserFromContext 从context获取用户信息
func GetUserFromContext(ctx context.Context) *model.UserDTO {
	if user, ok := ctx.Value(userContextKey).(*model.UserDTO); ok {
		return user
	}
	return nil
}

// GetUserID 获取当前用户ID
func GetUserID(ctx context.Context) int64 {
	user := GetUserFromContext(ctx)
	if user != nil {
		return user.ID
	}
	return 0
}

// IsLogin 判断用户是否登录
func IsLogin(ctx context.Context) bool {
	return GetUserFromContext(ctx) != nil
}
