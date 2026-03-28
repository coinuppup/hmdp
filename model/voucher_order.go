package model

import (
	"time"
)

// VoucherOrder 优惠券订单
type VoucherOrder struct {
	ID         int64      `json:"id" gorm:"primaryKey;column:id"`
	UserID     int64      `json:"userId" gorm:"column:user_id"`
	VoucherID  int64      `json:"voucherId" gorm:"column:voucher_id"`
	PayType    int        `json:"payType" gorm:"column:pay_type"`
	Status     int        `json:"status" gorm:"column:status"`
	CreateTime time.Time  `json:"createTime" gorm:"column:create_time"`
	PayTime    *time.Time `json:"payTime,omitempty" gorm:"column:pay_time"`
	UseTime    *time.Time `json:"useTime,omitempty" gorm:"column:use_time"`
	RefundTime *time.Time `json:"refundTime,omitempty" gorm:"column:refund_time"`
	UpdateTime time.Time  `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (VoucherOrder) TableName() string {
	return "tb_voucher_order"
}
