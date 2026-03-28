package model

import (
	"time"
)

// Follow 关注关系
type Follow struct {
	ID           int64     `json:"id" gorm:"primaryKey;column:id"`
	UserID       int64     `json:"userId" gorm:"column:user_id"`
	FollowUserID int64     `json:"followUserId" gorm:"column:follow_user_id"`
	CreateTime   time.Time `json:"createTime" gorm:"column:create_time"`
}

// TableName 指定表名
func (Follow) TableName() string {
	return "tb_follow"
}
