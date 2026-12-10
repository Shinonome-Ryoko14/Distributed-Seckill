package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/errs"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/response"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/service"
)

type orderService interface {
	Create(ctx context.Context, in service.CreateOrderInput) (*model.Order, error)
}

// OrderHandler 处理订单相关 HTTP 请求。
type OrderHandler struct {
	svc orderService
}

// NewOrderHandler 构造 OrderHandler。
func NewOrderHandler(svc orderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

type createOrderRequest struct {
	UserID     uint64 `json:"user_id"`
	ActivityID uint64 `json:"activity_id"`
}

// CreateInternal 处理 POST /internal/orders，供内部服务同步建单。
func (h *OrderHandler) CreateInternal(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c.Writer, errs.New(errs.CodeOrderInvalid, "invalid request body", http.StatusBadRequest))
		return
	}

	order, err := h.svc.Create(c.Request.Context(), service.CreateOrderInput{
		UserID:     req.UserID,
		ActivityID: req.ActivityID,
	})
	if err != nil {
		response.Fail(c.Writer, err)
		return
	}

	response.OK(c.Writer, order)
}
