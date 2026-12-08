# 施工蓝图：W2-2 `order` 服务骨架（Tier 1 · 双端协同冒烟第一枪）

> 本文档面向 WSL2 侧 `opencode` / DeepSeek 执行，严格对应 `docs/W2_TASK_CARDS.md` 的 **W2-2**。
> 请同时遵守 `.local/FLASH_RULES.md`。本轮为 **Tier 1 冒烟任务**，目标是零心智跑通「Win 出蓝图 → WSL2 施工验证 → 推回 `wsl-impl` → Win Review 合入」全闭环。

---

## 0. 架构 / Spec 速览（给学习者 2 分钟审阅）

- **服务定位**：`order` 服务监听 `:8083`，是 `seckill_activities.seckill_stock` 运行时扣减/回补与 `orders` 表的**唯一写入者**（ADR-0002 / ADR-0013）。
- **依赖边界**：只连 **MySQL**，**不连 Redis**，不引入 cache config；JWT 鉴权留到 W2-4（订单详情查询）再接入，本卡仅暴露公开的 `GET /healthz`。
- **契约先行**：本卡先固化 `model.Order`、`OrderStatus`、`ErrSoldOut` / `ErrAlreadyBought` 与 `OrderRepository` 接口签名，W2-3/W2-4 方法先返回 `errors.New("not implemented")`，确保骨架可编译、可启动、可过 `make lint && go test ./... && make build`。
- **与 `services/product/cmd/server/main.go` 的精确差异**：去掉 Redis 客户端、Redis Ping、`productconfig.LoadCache()` 与 `jwtManager`/`middleware.Auth`，保留 `config.Load()` → `slog.SetDefault` → `db.Open`（5s timeout）→ 依赖装配 → `http.Server`（Read 5s / Write 10s / Idle 60s）→ `SIGINT/SIGTERM` 10s 优雅退出。

---

## 1. 文件改动清单（Scope Lock）

> **硬性约束**：除以下清单列出的文件外，禁止修改仓库中任何其他文件（包括 `internal/*`、`services/{user,product}/*`、`docs/*`、`Makefile`、`go.mod`）。

### 【新增】文件（6 个）

1. `services/order/internal/model/order.go`
2. `services/order/internal/repository/order.go`
3. `services/order/internal/service/order.go`
4. `services/order/internal/handler/router.go`
5. `services/order/internal/handler/router_test.go`
6. `services/order/cmd/server/main.go`

---

## 2. 精确接口与实现规格

### 2.1 `services/order/internal/model/order.go`

```go
package model

import "time"

// OrderStatus 表示订单状态。
type OrderStatus int8

const (
	OrderStatusPending   OrderStatus = 1
	OrderStatusPaid      OrderStatus = 2
	OrderStatusCancelled OrderStatus = 3
)

// Order 对应 orders 表的一条订单记录。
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
```

### 2.2 `services/order/internal/repository/order.go`

- 定义导出哨兵错误（供 W2-3 / W2-4 使用）：
  - `ErrSoldOut = errors.New("sold out")`
  - `ErrAlreadyBought = errors.New("already bought")`
  - `ErrOrderNotFound = errors.New("order not found")`
- 定义导出接口 `OrderRepository`：
  ```go
  type OrderRepository interface {
      CreateWithStock(ctx context.Context, o *model.Order) error
      GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)
  }
  ```
- 定义 `MySQLOrderRepository` 结构体（持 `db *sql.DB`）与构造函数 `NewMySQLOrderRepository(db *sql.DB) *MySQLOrderRepository`。
- `CreateWithStock` 与 `GetByOrderNo` 本卡暂为桩实现，直接返回 `errors.New("not implemented")`（不留 `TODO(user)` 字样，改为清晰注释如 `// W2-3 实现。` / `// W2-4 实现。`）。
- **注意 `revive` 导出注释检查**：所有导出类型、常量、变量、函数均需带简洁 Go doc 注释（以符号名开头），确保 `make lint` 零告警。

### 2.3 `services/order/internal/service/order.go`

- 定义 `OrderService` 结构体（持 `repo repository.OrderRepository`）与构造函数 `NewOrderService(repo repository.OrderRepository) *OrderService`。
- 若因暂未调用字段触发 `unused` linter，可暴露一个最小方法或待装配依赖，**务必确保 `make lint` 零告警**（例如在 `router.go` 暂不强塞未使用参数，或在 `service` 中保持干净可编译并通过 `golangci-lint`）。
- 建议：为避免 `unused` 告警，`NewOrderService` 仅在 `main.go` 装配 `_ = orderSvc` 会触发 linter 或不优雅；更干净的做法是 `NewRouter` 暂不接收 `orderSvc`（仅挂载 `/healthz`），同时 `OrderService` 提供 `Repo()` 或 `CreateWithStock` 占位转发方法并在 `main.go` 确认 `make lint` 通过，或者直接验证 `golangci-lint` 对 `OrderService` 的检查结果（以 `make lint` 真实通过为准）。

### 2.4 `services/order/internal/handler/router.go`

完全对齐 `services/product/internal/handler/router.go`：
```go
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/response"
)

// NewRouter 装配 order 服务的路由与中间件。
func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c.Writer, nil)
	})

	return r
}
```

### 2.5 `services/order/internal/handler/router_test.go`

- 使用 `httptest.NewRecorder()` + `httptest.NewRequest(http.MethodGet, "/healthz", nil)` 调用 `NewRouter().ServeHTTP(w, req)`。
- 断言：HTTP 状态码 `200`，响应 JSON 解析后 `code == 0` 且 `message == "ok"`。

### 2.6 `services/order/cmd/server/main.go`

参照 `services/product/cmd/server/main.go` 裁剪：
- `config.Load()` → `slog.SetDefault(log.New(cfg.Log))`
- `openCtx, cancelOpen := context.WithTimeout(context.Background(), 5*time.Second)` → `db.Open(openCtx, cfg.MySQL)` → `defer func() { _ = conn.Close() }()`
- 装配 `orderRepo := repository.NewMySQLOrderRepository(conn)` 与 `orderSvc := service.NewOrderService(orderRepo)`（若本卡尚无 handler 消费 `orderSvc`，确保处理方式满足 `make lint` 且不引入无意义死代码；例如加一条简洁注释说明 W2-3 接入 handler）。
- `router := handler.NewRouter()`
- `http.Server`：`Addr: cfg.HTTP.Addr`、`ReadTimeout: 5 * time.Second`、`WriteTimeout: 10 * time.Second`、`IdleTimeout: 60 * time.Second`。
- `slog.Info("order service listening", "addr", cfg.HTTP.Addr)`
- 监听 `SIGINT`/`SIGTERM`，`10 * time.Second` 超时优雅退出。

---

## 3. 验收命令与通过标准（必须贴真实输出到 `.local/HANDOFF.md`）

1. **静态与编译单测门禁**：
   ```bash
   make lint
   go test -v ./services/order/...
   go test ./...
   make build
   ```
2. **运行时冒烟（需先确保 MySQL 已 `make up`）**：
   ```bash
   # 后台启动 order 服务，探测 /healthz 后优雅停止
   HTTP_ADDR=:8083 go run ./services/order/cmd/server &
   PID=$!
   sleep 2
   curl -sS http://127.0.0.1:8083/healthz
   kill -TERM $PID
   wait $PID || true
   ```
   期望输出：`{"code":0,"message":"ok"}`，且退出日志包含 `shutting down`、无 panic。

---

## 4. 交付方式

1. 业务代码打一个干净提交（Conventional Commits），例如：
   `feat(order): add order service skeleton and healthz endpoint (W2-2)`
2. 将验收结果写入 `.local/HANDOFF.md`，打一条独立本地提交：
   `chore(local): record W2-2 WSL2 handoff [DO NOT UPSTREAM]`
3. 推送回 Windows 仓库：
   ```bash
   git push win HEAD:refs/heads/wsl-impl
   ```
