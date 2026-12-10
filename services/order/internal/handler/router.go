// Package handler 装配 order 服务的 HTTP 路由。
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/response"
)

// NewRouter 装配 order 服务的路由与中间件。
func NewRouter(orderHandler *OrderHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c.Writer, nil)
	})

	r.POST("/internal/orders", orderHandler.CreateInternal)

	return r
}
