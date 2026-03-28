package model

import (
	"time"
)

// Voucher 优惠券
type Voucher struct {
	ID          int64     `json:"id" gorm:"primaryKey;column:id"`
	ShopID      int64     `json:"shopId" gorm:"column:shop_id"`
	Title       string    `json:"title" gorm:"column:title"`
	SubTitle    string    `json:"subTitle" gorm:"column:sub_title"`
	Rules       string    `json:"rules" gorm:"column:rules"`
	PayValue    int64     `json:"payValue" gorm:"column:pay_value"`
	ActualValue int64     `json:"actualValue" gorm:"column:actual_value"`
	Type        int       `json:"type" gorm:"column:type"`
	Status      int       `json:"status" gorm:"column:status"`
	CreateTime  time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:update_time"`

	// 非数据库字段（秒杀券信息）
	Stock     int        `json:"stock,omitempty" gorm:"-"`
	BeginTime *time.Time `json:"beginTime,omitempty" gorm:"-"`
	EndTime   *time.Time `json:"endTime,omitempty" gorm:"-"`
}

// TableName 指定表名
func (Voucher) TableName() string {
	return "tb_voucher"
}
