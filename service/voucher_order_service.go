package service

import (
	"context"
	"encoding/json"
	"fmt"
	"hmdp-go/model"
	"hmdp-go/utils"
	"os"
	"path/filepath"
	"time"

	"github.com/redis/go-redis/v9"
)

// VoucherOrderService 订单服务
type VoucherOrderService struct {
	rdb           *redis.Client
	seckillScript string
}

// NewVoucherOrderService 创建订单服务
func NewVoucherOrderService(rdb *redis.Client) *VoucherOrderService {
	// 加载秒杀脚本
	scriptPath := filepath.Join("lua", "seckill.lua")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		panic(fmt.Sprintf("Failed to load seckill script: %v", err))
	}

	return &VoucherOrderService{
		rdb:           rdb,
		seckillScript: string(script),
	}
}

// SeckillVoucher 秒杀优惠券
func (s *VoucherOrderService) SeckillVoucher(voucherID int64, userID int64) (int64, error) {
	ctx := context.Background()

	// 执行Lua脚本
	result, err := s.rdb.Eval(ctx, s.seckillScript, []string{}, voucherID, userID).Result()
	if err != nil {
		return 0, err
	}

	switch result.(int64) {
	case 0:
		// 秒杀成功，生成订单ID
		orderID := utils.NextID("order")

		// 构建订单消息
		orderMsg := map[string]interface{}{
			"order_id":    orderID,
			"voucher_id":  voucherID,
			"user_id":     userID,
			"create_time": time.Now().Unix(),
		}

		// 序列化消息
		msgBytes, err := json.Marshal(orderMsg)
		if err != nil {
			return 0, err
		}

		// 发送消息到Kafka
		if err := utils.SendMessage(msgBytes); err != nil {
			return 0, err
		}

		return orderID, nil
	case 1:
		// 库存不足
		return 0, fmt.Errorf("库存不足")
	case 2:
		// 重复秒杀
		return 0, fmt.Errorf("您已秒杀过该优惠券")
	default:
		return 0, fmt.Errorf("秒杀失败")
	}
}

// CreateVoucherOrder 创建优惠券订单
func (s *VoucherOrderService) CreateVoucherOrder(order *model.VoucherOrder) error {
	// TODO: 实现创建订单功能
	// 扣减库存
	// 保存订单

	return nil
}

// GetUserOrders 获取用户的订单列表
func (s *VoucherOrderService) GetUserOrders(userID int64) ([]model.VoucherOrder, error) {
	// TODO: 实现获取用户订单列表功能
	// 这里暂时返回空列表，后续需要实现

	return []model.VoucherOrder{}, nil
}
