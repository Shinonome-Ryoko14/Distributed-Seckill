// Package repository 提供 order 领域的订单数据访问实现。
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
)

// 订单写入与查询的哨兵错误，供 service 层映射为业务错误码。
var (
	// ErrSoldOut 表示秒杀库存已耗尽。
	ErrSoldOut = errors.New("sold out")
	// ErrAlreadyBought 表示同一用户对同一活动已下过单。
	ErrAlreadyBought = errors.New("already bought")
	// ErrOrderNotFound 表示订单不存在。
	ErrOrderNotFound = errors.New("order not found")
)

// OrderRepository 定义订单数据访问接口，便于 service 层依赖替换与单测。
type OrderRepository interface {
	CreateWithStock(ctx context.Context, o *model.Order) error
	GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)
}

// MySQLOrderRepository 是基于 database/sql 的 OrderRepository 实现。
type MySQLOrderRepository struct {
	db *sql.DB
}

// NewMySQLOrderRepository 构造 MySQLOrderRepository。
func NewMySQLOrderRepository(db *sql.DB) *MySQLOrderRepository {
	return &MySQLOrderRepository{db: db}
}

// CreateWithStock 在扣减活动库存的同一事务中创建订单。W2-3 实现。
func (r *MySQLOrderRepository) CreateWithStock(_ context.Context, _ *model.Order) error {
	return errors.New("not implemented")
}

// GetByOrderNo 按对外单号查询订单。W2-4 实现。
func (r *MySQLOrderRepository) GetByOrderNo(_ context.Context, _ string) (*model.Order, error) {
	return nil, errors.New("not implemented")
}
