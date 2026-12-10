// Package repository 提供 order 领域的订单数据访问实现。
package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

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
	// ErrActivityNotOpen 表示活动不存在、未激活或不在秒杀时间窗内。
	ErrActivityNotOpen = errors.New("activity not open")
)

// OrderRepository 定义订单数据访问接口，便于 service 层依赖替换与单测。
type OrderRepository interface {
	CreateWithStock(ctx context.Context, o *model.Order, now time.Time) error
	GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)
}

// MySQLOrderRepository 是基于 database/sql 的 OrderRepository 实现。
type MySQLOrderRepository struct {
	db *sql.DB
}

var _ OrderRepository = (*MySQLOrderRepository)(nil)

// NewMySQLOrderRepository 构造 MySQLOrderRepository。
func NewMySQLOrderRepository(db *sql.DB) *MySQLOrderRepository {
	return &MySQLOrderRepository{db: db}
}

// CreateWithStock 在同一事务中校验活动、条件扣减库存并创建订单。
// 成功后会回填 o.Price（权威秒杀价）与 o.ID（自增主键）。
func (r *MySQLOrderRepository) CreateWithStock(_ context.Context, _ *model.Order, _ time.Time) error {
	// TODO(user): 第 1 步 — 开启事务（BeginTx）并用 defer 安全回滚（处理已提交时的 sql.ErrTxDone）
	// TODO(user): 第 2 步 — 查询 seckill_activities（seckill_price, start_time, end_time, status），
	//             校验活动存在、status == 2（进行中）且 !now.Before(startTime) && !now.After(endTime)，
	//             不满足返回 ErrActivityNotOpen
	// TODO(user): 第 3 步 — 条件更新库存：UPDATE seckill_activities SET seckill_stock = seckill_stock - 1
	//             WHERE id = ? AND seckill_stock > 0，RowsAffected == 0 返回 ErrSoldOut
	// TODO(user): 第 4 步 — INSERT INTO orders(order_no, user_id, activity_id, price, status) VALUES(...)，
	//             捕获 *mysql.MySQLError 且 Number == 1062 返回 ErrAlreadyBought；
	//             成功时回填 o.Price 与 o.ID（LastInsertId）
	// TODO(user): 第 5 步 — tx.Commit() 提交事务
	return errors.New("not implemented")
}

// GetByOrderNo 按对外单号查询订单。W2-4 实现。
func (r *MySQLOrderRepository) GetByOrderNo(_ context.Context, _ string) (*model.Order, error) {
	return nil, errors.New("not implemented")
}
