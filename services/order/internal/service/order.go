// Package service 实现 order 领域的订单业务逻辑。
package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/errs"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/repository"
)

// CreateOrderInput 是同步建单的业务入参；价格与单号由服务端生成，不信任调用方传入。
type CreateOrderInput struct {
	UserID     uint64
	ActivityID uint64
}

// OrderService 提供订单创建与查询业务。
type OrderService struct {
	repo repository.OrderRepository
	now  func() time.Time
}

// NewOrderService 构造 OrderService，注入数据访问依赖与时钟。
func NewOrderService(repo repository.OrderRepository, now func() time.Time) *OrderService {
	if now == nil {
		now = time.Now
	}
	return &OrderService{repo: repo, now: now}
}

// Create 生成单号并调用仓储在单个事务内扣减库存、创建订单。
func (s *OrderService) Create(ctx context.Context, in CreateOrderInput) (*model.Order, error) {
	if in.UserID == 0 || in.ActivityID == 0 {
		return nil, errs.New(errs.CodeOrderInvalid, "invalid user_id or activity_id", http.StatusBadRequest)
	}

	o := &model.Order{
		OrderNo:    ulid.Make().String(),
		UserID:     in.UserID,
		ActivityID: in.ActivityID,
		Status:     model.OrderStatusPending,
	}

	if err := s.repo.CreateWithStock(ctx, o, s.now()); err != nil {
		switch {
		case errors.Is(err, repository.ErrActivityNotOpen):
			return nil, errs.Wrap(err, errs.CodeOrderActivityNotOpen, "activity not open", http.StatusConflict)
		case errors.Is(err, repository.ErrSoldOut):
			return nil, errs.Wrap(err, errs.CodeSoldOut, "sold out", http.StatusConflict)
		case errors.Is(err, repository.ErrAlreadyBought):
			return nil, errs.Wrap(err, errs.CodeAlreadyBought, "already bought", http.StatusConflict)
		default:
			return nil, fmt.Errorf("create order: %w", err)
		}
	}

	return o, nil
}

// GetByOrderNo 按对外单号查询订单；W2-4 补充鉴权与归属校验。
func (s *OrderService) GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error) {
	return s.repo.GetByOrderNo(ctx, orderNo)
}
