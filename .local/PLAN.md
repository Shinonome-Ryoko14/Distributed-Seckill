# 施工蓝图：W2-3 Step 1 — `order` 下单外围骨架、Service/Handler 与单测（Tier 2 · 模式 A+）

> 本文档面向 WSL2 侧 `opencode` / DeepSeek 执行，对应 `docs/W2_TASK_CARDS.md` 的 **W2-3（第一步：搭台子）**。
> 请同时遵守 `.local/FLASH_RULES.md`。
>
> **模式 A+ 特别约定（铁律）**：
> 本卡为 Tier 2 核心学习任务，**`MySQLOrderRepository.CreateWithStock` 的事务 SQL 实现必须留空给学习者亲手编写**！
> 你只负责把外围的 `errs`、`ulid` 依赖、`service`、`handler`、`router`、`main` 与全套 `service`/`handler` 单测搭好，并在 `CreateWithStock` 中放入下方指定的「5 段中文微骨架注释」+ `return errors.New("not implemented")`，确保全仓 `make lint && go test ./... && make build` 100% 通过。**严禁替用户填写 `CreateWithStock` 的事务 SQL！**

---

## 0. 架构 / Spec 速览

- **接口契约**：内部同步建单接口 `POST /internal/orders`（不挂 JWT、不注册到网关，ADR-0015）。
  - 请求体：`{"user_id": 1, "activity_id": 2}`（**不接受 `price`/`order_no`/`status`**，价格由事务内读取 `seckill_activities.seckill_price` 回填）。
  - 成功响应：`{"code": 0, "message": "ok", "data": <model.Order>}`。
- **错误码归域（3xxxx 订单域，不跨域透传）**：
  - `30001` (`CodeOrderInvalid`) / HTTP `400`：JSON 非法、`user_id == 0` 或 `activity_id == 0`
  - `30003` (`CodeSoldOut`) / HTTP `409`：库存不足
  - `30004` (`CodeAlreadyBought`) / HTTP `409`：一人一单唯一键冲突
  - `30005` (`CodeOrderActivityNotOpen`) / HTTP `409`：**本卡新增**，活动不存在 / 未激活 / 不在时间窗（后续 W2-5 由 `seckill` 映射为 `40002`）
- **时间与单号**：
  - `order_no` 在 `OrderService.Create` 中使用 `github.com/oklog/ulid/v2`（`ulid.Make().String()`，26 字符）生成，属于 `harness_project.md` §10/§14 白名单依赖。
  - `OrderService` 注入 `now func() time.Time`（nil 时回退 `time.Now`），并将 `now()` 传给 `repo.CreateWithStock(ctx, o, now)`，便于后续时间窗单测。

---

## 1. 文件改动清单（Scope Lock）

> **硬性约束**：仅允许新增/修改以下文件，禁止改动 `services/{user,product}/*`、`migrations/*`、`docs/*`、`Makefile`、`.golangci.yml`。

### 【修改】文件（7 个）
1. `go.mod`、`go.sum`（`go get github.com/oklog/ulid/v2`）
2. `internal/errs/errs.go`（新增 `CodeOrderActivityNotOpen Code = 30005`）
3. `internal/errs/errs_test.go`（`TestW2DomainCodes` 追加 `CodeOrderActivityNotOpen` 守卫）
4. `services/order/internal/repository/order.go`（新增 `ErrActivityNotOpen`、接口签名加 `now time.Time`、编译期断言、`CreateWithStock` 留 5 段微骨架注释）
5. `services/order/internal/service/order.go`（实现 `CreateOrderInput`、`NewOrderService(repo, now)`、`Create` 校验/ULID/错误映射）
6. `services/order/internal/handler/router.go` & `services/order/internal/handler/router_test.go`（装配 `OrderHandler`、挂载 `POST /internal/orders`）
7. `services/order/cmd/server/main.go`（注入 `time.Now`、装配 `OrderHandler` 传入 `NewRouter`）

### 【新增】文件（3 个）
8. `services/order/internal/handler/order.go`（`OrderHandler` 与 `POST /internal/orders`）
9. `services/order/internal/handler/order_test.go`（handler 层 HTTP 状态码与 3xxxx 响应单测）
10. `services/order/internal/service/order_test.go`（service 层 fake repo 全路径单测）

---

## 2. 精确接口与实现规格

### 2.1 `internal/errs/errs.go` & `internal/errs/errs_test.go`
- 在订单域 `3xxxx` 常量块末尾增加：
  ```go
  // CodeOrderActivityNotOpen 表示活动不存在、未激活或不在秒杀时间窗内。
  CodeOrderActivityNotOpen Code = 30005
  ```
- 在 `internal/errs/errs_test.go` 的 `TestW2DomainCodes` 中追加：
  `{"CodeOrderActivityNotOpen", CodeOrderActivityNotOpen, 30000, 39999},`

### 2.2 `services/order/internal/repository/order.go`
- 新增哨兵错误：
  - `ErrActivityNotOpen = errors.New("activity not open")`
- 新增编译期接口断言：
  - `var _ OrderRepository = (*MySQLOrderRepository)(nil)`
- 更新接口方法签名（增加 `now time.Time`）：
  ```go
  type OrderRepository interface {
      CreateWithStock(ctx context.Context, o *model.Order, now time.Time) error
      GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)
  }
  ```
- `MySQLOrderRepository.CreateWithStock` **必须保留以下微骨架，严禁提前实现 SQL**：
  ```go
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
  ```

### 2.3 `services/order/internal/service/order.go`
```go
// CreateOrderInput 是同步建单的业务入参；价格与单号由服务端生成，不信任调用方传入。
type CreateOrderInput struct {
	UserID     uint64
	ActivityID uint64
}
```
- `OrderService` 字段：`repo repository.OrderRepository`、`now func() time.Time`。
- `NewOrderService(repo repository.OrderRepository, now func() time.Time) *OrderService`（若 `now == nil`，默认赋 `time.Now`）。
- `Create(ctx context.Context, in CreateOrderInput) (*model.Order, error)`：
  1. 若 `in.UserID == 0 || in.ActivityID == 0`，返回 `errs.New(errs.CodeOrderInvalid, "invalid user_id or activity_id", http.StatusBadRequest)`。
  2. 构造 `o := &model.Order{OrderNo: ulid.Make().String(), UserID: in.UserID, ActivityID: in.ActivityID, Status: model.OrderStatusPending}`。
  3. 调用 `err := s.repo.CreateWithStock(ctx, o, s.now())`。
  4. 错误映射：
     - `errors.Is(err, repository.ErrActivityNotOpen)` → `errs.Wrap(err, errs.CodeOrderActivityNotOpen, "activity not open", http.StatusConflict)`
     - `errors.Is(err, repository.ErrSoldOut)` → `errs.Wrap(err, errs.CodeSoldOut, "sold out", http.StatusConflict)`
     - `errors.Is(err, repository.ErrAlreadyBought)` → `errs.Wrap(err, errs.CodeAlreadyBought, "already bought", http.StatusConflict)`
     - 其他非 nil 错误 → `fmt.Errorf("create order: %w", err)`（保留原始错误，handler 经 `response.Fail` / `errs.From` 自动归一化为 50000/500）。
  5. 返回 `o, nil`。
- 保留 `GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error)` 占位转发（W2-4 补全）。

### 2.4 `services/order/internal/handler/order.go` & `router.go`
- 对齐 `services/product/internal/handler/activity.go` 风格：
  - 定义私有接口 `orderService`：`Create(ctx context.Context, in service.CreateOrderInput) (*model.Order, error)`。
  - `OrderHandler` + `NewOrderHandler(svc orderService) *OrderHandler`。
  - `CreateInternal(c *gin.Context)`：
    - 绑定 JSON `struct { UserID uint64 `json:"user_id"`; ActivityID uint64 `json:"activity_id"` }`，绑定失败返回 `errs.New(errs.CodeOrderInvalid, "invalid request body", http.StatusBadRequest)`。
    - 调用 `h.svc.Create(c.Request.Context(), service.CreateOrderInput{UserID: req.UserID, ActivityID: req.ActivityID})`。
    - 失败调 `response.Fail(c.Writer, err)`；成功调 `response.OK(c.Writer, order)`。
- `router.go`：
  - `NewRouter(orderHandler *OrderHandler) *gin.Engine`
  - 保留 `GET /healthz`，新增 `r.POST("/internal/orders", orderHandler.CreateInternal)`（若 `orderHandler != nil` 再注册或直接在 `router_test.go` 传 `NewOrderHandler(&stubOrderService{})`）。

### 2.5 `services/order/cmd/server/main.go`
- 装配：
  ```go
  orderRepo := repository.NewMySQLOrderRepository(conn)
  orderSvc := service.NewOrderService(orderRepo, time.Now)
  orderHandler := handler.NewOrderHandler(orderSvc)
  router := handler.NewRouter(orderHandler)
  ```

### 2.6 单测要求（必须全部覆盖）
1. `services/order/internal/service/order_test.go`（使用 fake repo）：
   - 成功建单：校验生成的 `OrderNo` 长度为 26（合法 ULID）、`Status == model.OrderStatusPending`、传入的 `now` 等于注入时钟、repo 回填的 `Price`/`ID` 原样返回。
   - 参数非法：`UserID == 0`、`ActivityID == 0` → `errs.CodeOrderInvalid` (30001) / `400`。
   - `ErrSoldOut` → `errs.CodeSoldOut` (30003) / `409`。
   - `ErrAlreadyBought` → `errs.CodeAlreadyBought` (30004) / `409`。
   - `ErrActivityNotOpen` → `errs.CodeOrderActivityNotOpen` (30005) / `409`。
   - 未知 DB 错误：保留错误链且不是 1xxxx/2xxxx 业务码（经 `errs.From` 后为 `50000`/`500`）。
2. `services/order/internal/handler/order_test.go`（使用 fake service）：
   - 非法 JSON → HTTP `400` / `code == 30001`。
   - 正常请求 → HTTP `200` / `code == 0` / `data.order_no` 与 `data.price` 正确。
   - 业务错误透传（如 `30003` / `30004` / `30005`）→ HTTP `409` / 对应 `code`。

---

## 3. 验收命令与通过标准（贴真实输出到 `.local/HANDOFF.md`）

```bash
make lint
go test -v ./internal/errs/... ./services/order/...
go test ./...
make build
```
- `make lint` 必须 `0 issues.`
- 全部单测与 `make build` 通过
- 确认 `services/order/internal/repository/order.go` 中 `CreateWithStock` 保留 5 条 `TODO(user)` 注释且未实现 SQL。

---

## 4. 交付方式

1. 业务代码打一个干净提交（Conventional Commits）：
   `feat(order): scaffold W2-3 create order service, handler, and tests`
2. 更新 `.local/HANDOFF.md`（贴真实命令输出），打独立本地提交：
   `chore(local): record W2-3 step1 WSL2 handoff [DO NOT UPSTREAM]`
3. 推送回 Windows：
   ```bash
   git push win HEAD:refs/heads/wsl-impl
   ```
