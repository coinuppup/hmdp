package model

import (
	"time"
)

// UserInfo 用户详情
type UserInfo struct {
	UserID     int64      `json:"userId" gorm:"primaryKey;column:user_id"`
	City       string     `json:"city" gorm:"column:city"`
	Introduce  string     `json:"introduce" gorm:"column:introduce"`
	Fans       int        `json:"fans" gorm:"column:fans"`
	Followee   int        `json:"followee" gorm:"column:followee"`
	Gender     bool       `json:"gender" gorm:"column:gender"`
	Birthday   *time.Time `json:"birthday,omitempty" gorm:"column:birthday"`
	Credits    int        `json:"credits" gorm:"column:credits"`
	Level      bool       `json:"level" gorm:"column:level"`
	CreateTime time.Time  `json:"-" gorm:"column:create_time"`
	UpdateTime time.Time  `json:"-" gorm:"column:update_time"`
}

// TableName 指定表名
func (UserInfo) TableName() string {
	return "tb_user_info"
}
