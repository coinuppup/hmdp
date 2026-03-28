package service

import (
	"context"
	"hmdp-go/model"
	"hmdp-go/utils"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// VoucherService 优惠券服务
type VoucherService struct {
	// 后续实现
	rdb *redis.Client
}

// NewVoucherService 创建优惠券服务
func NewVoucherService(rdb *redis.Client) *VoucherService {
	return &VoucherService{
		rdb: rdb,
	}
}

// SeckillVoucherService 秒杀优惠券服务
type SeckillVoucherService struct {
	// 后续实现
}

// NewSeckillVoucherService 创建秒杀优惠券服务
func NewSeckillVoucherService() *SeckillVoucherService {
	return &SeckillVoucherService{}
}

// GetVoucherOfShop 获取店铺的优惠券
func (s *VoucherService) GetVoucherOfShop(shopID int64) ([]model.Voucher, error) {
	// TODO: 实现查询店铺优惠券功能
	// 这里暂时返回空列表，后续需要实现
	return []model.Voucher{}, nil
}

// AddSeckillVoucher 添加秒杀优惠券
func (s *VoucherService) AddSeckillVoucher(voucher *model.Voucher) error {
	// TODO: 实现添加秒杀优惠券功能

	// 保存秒杀库存到Redis
	ctx := context.Background()
	key := utils.SeckillStockKey + strconv.FormatInt(voucher.ID, 10)
	s.rdb.Set(ctx, key, voucher.Stock, 0)

	return nil
}
