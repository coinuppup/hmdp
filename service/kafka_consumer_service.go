package service

import (
	"encoding/json"
	"fmt"
	"hmdp-go/model"
	"hmdp-go/utils"
	"log"
)

// KafkaConsumerService Kafka消费者服务
type KafkaConsumerService struct {
	voucherOrderService *VoucherOrderService
}

// NewKafkaConsumerService 创建Kafka消费者服务
func NewKafkaConsumerService(voucherOrderService *VoucherOrderService) *KafkaConsumerService {
	return &KafkaConsumerService{
		voucherOrderService: voucherOrderService,
	}
}

// StartConsuming 开始消费Kafka消息
func (s *KafkaConsumerService) StartConsuming() {
	go func() {
		err := utils.ConsumeMessages(func(message []byte) error {
			return s.handleOrderMessage(message)
		})
		if err != nil {
			log.Printf("Error consuming messages: %v", err)
		}
	}()
	log.Println("Kafka consumer started")
}

// handleOrderMessage 处理订单消息
func (s *KafkaConsumerService) handleOrderMessage(message []byte) error {
	// 解析消息
	var orderMsg map[string]interface{}
	if err := json.Unmarshal(message, &orderMsg); err != nil {
		return fmt.Errorf("failed to unmarshal message: %v", err)
	}

	// 提取订单信息
	orderID := int64(orderMsg["order_id"].(float64))
	voucherID := int64(orderMsg["voucher_id"].(float64))
	userID := int64(orderMsg["user_id"].(float64))

	// 创建订单
	order := &model.VoucherOrder{
		ID:        orderID,
		UserID:    userID,
		VoucherID: voucherID,
		Status:    1, // 待支付
	}

	// 调用订单服务创建订单
	if err := s.voucherOrderService.CreateVoucherOrder(order); err != nil {
		return fmt.Errorf("failed to create order: %v", err)
	}

	log.Printf("Order created successfully: %d", orderID)
	return nil
}
