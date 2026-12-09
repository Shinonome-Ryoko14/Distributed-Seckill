// Package service 实现 order 领域的订单业务逻辑。
package service

import (
	"context"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/repository"
)

// OrderService 提供订单创建与查询业务。
type OrderService struct {
	repo repository.OrderRepository
}

// NewOrderService 构造 OrderService，注入数据访问依赖。
func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// CreateWithStock 预占库存并创建订单；W2-3 接入事务与库存扣减。
func (s *OrderService) CreateWithStock(ctx context.Context, o *model.Order) error {
	return s.repo.CreateWithStock(ctx, o)
}

// GetByOrderNo 按对外单号查询订单；W2-4 补充鉴权与归属校验。
func (s *OrderService) GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error) {
	return s.repo.GetByOrderNo(ctx, orderNo)
}
