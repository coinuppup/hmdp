package model

// Result 统一响应结构
type Result struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Message string      `json:"errorMsg,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ResultCode 响应码
const (
	CodeSuccess      = 200
	CodeFail         = 400
	CodeError        = 500
	CodeUnauthorized = 401
)

// Success 成功响应
func Success(data interface{}) Result {
	return Result{
		Success: true,
		Code:    CodeSuccess,
		Data:    data,
	}
}

// Fail 失败响应
func Fail(msg string) Result {
	return Result{
		Success: false,
		Code:    CodeFail,
		Message: msg,
	}
}

// Error 错误响应
func Error(msg string) Result {
	return Result{
		Success: false,
		Code:    CodeError,
		Message: msg,
	}
}

// Unauthorized 未授权响应
func Unauthorized() Result {
	return Result{
		Success: false,
		Code:    CodeUnauthorized,
		Message: "请先登录",
	}
}
