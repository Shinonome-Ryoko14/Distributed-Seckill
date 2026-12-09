// Package model 定义 order 领域的订单实体与状态枚举。
package model

import "time"

// OrderStatus 表示订单状态，与 orders.status（TINYINT）一一对应。
type OrderStatus int8

// 订单状态取值。
const (
	OrderStatusPending   OrderStatus = 1
	OrderStatusPaid      OrderStatus = 2
	OrderStatusCancelled OrderStatus = 3
)

// Order 对应 orders 表的一条订单记录；Price 为成交价快照，单位：分。
type Order struct {
	ID         uint64      `json:"id"`
	OrderNo    string      `json:"order_no"`
	UserID     uint64      `json:"user_id"`
	ActivityID uint64      `json:"activity_id"`
	Price      uint32      `json:"price"`
	Status     OrderStatus `json:"status"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}
