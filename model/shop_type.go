package model

import (
	"time"
)

// ShopType 商铺类型
type ShopType struct {
	ID         int64     `json:"id" gorm:"primaryKey;column:id"`
	Name       string    `json:"name" gorm:"column:name"`
	Icon       string    `json:"icon" gorm:"column:icon"`
	Sort       int       `json:"sort" gorm:"column:sort"`
	CreateTime time.Time `json:"-" gorm:"column:create_time"`
	UpdateTime time.Time `json:"-" gorm:"column:update_time"`
}

// TableName 指定表名
func (ShopType) TableName() string {
	return "tb_shop_type"
}
