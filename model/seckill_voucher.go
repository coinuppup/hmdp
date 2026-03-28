package model

import (
	"time"
)

// SeckillVoucher 秒杀优惠券
type SeckillVoucher struct {
	VoucherID  int64     `json:"voucherId" gorm:"primaryKey;column:voucher_id"`
	Stock      int       `json:"stock" gorm:"column:stock"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`
	BeginTime  time.Time `json:"beginTime" gorm:"column:begin_time"`
	EndTime    time.Time `json:"endTime" gorm:"column:end_time"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (SeckillVoucher) TableName() string {
	return "tb_seckill_voucher"
}
