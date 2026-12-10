// Package repository 提供 order 领域的订单数据访问实现。
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
)

const activityStatusActive int8 = 2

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
func (r *MySQLOrderRepository) CreateWithStock(ctx context.Context, o *model.Order, now time.Time) (retErr error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		rbErr := tx.Rollback()

		if rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			retErr = errors.Join(retErr, fmt.Errorf("rollback tx: %w", rbErr))
		}
	}()

	var (
		price     uint32
		startTime time.Time
		endTime   time.Time
		status    int8
	)
	err = tx.QueryRowContext(ctx, "SELECT seckill_price, start_time, end_time, status FROM seckill_activities WHERE id = ?", o.ActivityID).
		Scan(&price, &startTime, &endTime, &status)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrActivityNotOpen
	}

	if err != nil {
		return fmt.Errorf("query activity: %w", err)
	}

	if status != activityStatusActive || now.Before(startTime) || now.After(endTime) {
		return ErrActivityNotOpen
	}

	res, err := tx.ExecContext(ctx, "UPDATE seckill_activities SET seckill_stock = seckill_stock - 1 WHERE id = ? AND seckill_stock > 0",
		o.ActivityID)
	if err != nil {
		return fmt.Errorf("deduct seckill stock: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return ErrSoldOut
	}

	res, err = tx.ExecContext(ctx, "INSERT INTO orders(order_no, user_id, activity_id, price, status) VALUES (?, ?, ?, ?, ?)",
		o.OrderNo, o.UserID, o.ActivityID, price, o.Status)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return ErrAlreadyBought
		}
		return fmt.Errorf("insert order: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	o.Price = price
	o.ID = uint64(id)

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// GetByOrderNo 按对外单号查询订单。W2-4 实现。
func (r *MySQLOrderRepository) GetByOrderNo(_ context.Context, _ string) (*model.Order, error) {
	return nil, errors.New("not implemented")
}
