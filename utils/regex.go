package utils

import "regexp"

// 常用正则表达式
const (
	// PhoneRegex 手机号正则
	PhoneRegex = `^1[3-9]\d{9}$`
	// PasswordRegex 密码正则（6-20位）
	PasswordRegex = `^.{6,20}$`
)

// IsPhoneValid 验证手机号格式
func IsPhoneValid(phone string) bool {
	matched, _ := regexp.MatchString(PhoneRegex, phone)
	return matched
}

// IsPasswordValid 验证密码格式
func IsPasswordValid(password string) bool {
	matched, _ := regexp.MatchString(PasswordRegex, password)
	return matched
}
