package model

import (
	"time"
)

// User 用户实体
type User struct {
	ID         int64     `json:"id" gorm:"primaryKey;column:id"`
	Phone      string    `json:"phone" gorm:"column:phone"`
	Password   string    `json:"-" gorm:"column:password"` // 加密存储，不返回给前端
	NickName   string    `json:"nickName" gorm:"column:nick_name"`
	Icon       string    `json:"icon" gorm:"column:icon;default:''"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (User) TableName() string {
	return "tb_user"
}

// UserDTO 用户信息DTO（非敏感信息）
type UserDTO struct {
	ID       int64  `json:"id"`
	NickName string `json:"nickName"`
	Icon     string `json:"icon"`
}

// ToDTO 转换为DTO
func (u *User) ToDTO() *UserDTO {
	return &UserDTO{
		ID:       u.ID,
		NickName: u.NickName,
		Icon:     u.Icon,
	}
}
