package model

import (
	"time"
)

// Blog 博客/探店笔记
type Blog struct {
	ID         int64     `json:"id" gorm:"primaryKey;column:id"`
	ShopID     int64     `json:"shopId" gorm:"column:shop_id"`
	UserID     int64     `json:"userId" gorm:"column:user_id"`
	Title      string    `json:"title" gorm:"column:title"`
	Images     string    `json:"images" gorm:"column:images"`
	Content    string    `json:"content" gorm:"column:content"`
	Liked      int       `json:"liked" gorm:"column:liked"`
	Comments   int       `json:"comments" gorm:"column:comments"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`

	// 非数据库字段
	Icon   string `json:"icon,omitempty" gorm:"-"`
	Name   string `json:"name,omitempty" gorm:"-"`
	IsLike bool   `json:"isLike,omitempty" gorm:"-"`
}

// TableName 指定表名
func (Blog) TableName() string {
	return "tb_blog"
}
