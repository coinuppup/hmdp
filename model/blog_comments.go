package model

import (
	"time"
)

// BlogComments 博客评论
type BlogComments struct {
	ID         int64     `json:"id" gorm:"primaryKey;column:id"`
	UserID     int64     `json:"userId" gorm:"column:user_id"`
	BlogID     int64     `json:"blogId" gorm:"column:blog_id"`
	ParentID   int64     `json:"parentId" gorm:"column:parent_id"`
	AnswerID   int64     `json:"answerId" gorm:"column:answer_id"`
	Content    string    `json:"content" gorm:"column:content"`
	Liked      int       `json:"liked" gorm:"column:liked"`
	Status     bool      `json:"status" gorm:"column:status"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (BlogComments) TableName() string {
	return "tb_blog_comments"
}
