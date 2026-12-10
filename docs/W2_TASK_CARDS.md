# W2 任务卡：秒杀接口 + 订单同步直建

> 用途：跨对话的任务锚点。新对话开工时先读本页 + `docs/PROGRESS.md` 顶部快照，从第一个未完成的卡开始，**一次只做一张卡**（harness §2/§19）。
>
> 协作模式：教学模式（§19.1 骨架填空）。每张卡由 AI 给「导览 + 骨架 + 分级 hint」，关键逻辑由用户实现，卡末统一 review + 讲解；用户明确说「直接写完」时才由 AI 完成实现。
>
> 时间盒：每张卡尽量在 1–1.5 个专注日内收口；卡住超过 20 分钟就问，不硬啃。
>
> 分工：**业务实现（model/repository/service/handler/main、迁移 DDL）由用户手写**；**文档与测试（ADR、PROGRESS、单测、集成测试、E2E 脚本）由 AI 负责**。测试在对应包的骨架落地后补，保证可编译。

## 进度总览

| 卡 | 内容 | 预估 | 状态 | 完成日期 |
|---|---|---|---|---|
| W2-0 | 决策与地基：ADR-0015、错误码、端口、env | 0.5 天 | 完成 | 2026-11-26 |
| W2-1 | 迁移 0002：`orders` 表 | 0.5–1 天 | 完成 | 2026-11-29 |
| W2-2 | order 服务骨架（可启动、仅 healthz） | 1 天 | 完成 | 2026-12-10 |
| W2-3 | **核心事务**：条件更新扣库存 + 建单 + 一人一单 | 1.5 天 | 待开始 | |
| W2-4 | 订单详情查询（JWT + 归属校验） | 0.5 天 | 待开始 | |
| W2-5 | seckill 服务：同步编排 product / order | 1.5 天 | 待开始 | |
| W2-6 | 并发验收测试 + E2E + 文档收口 | 1.5–2 天 | 待开始 | |

**W2 不做**：订单列表 / 支付 / 取消 / 超时回补（W3）；Redis 预热 / Lua / Kafka（里程碑 B）。

## 全局约定

### 端口与配置

| 服务 | `HTTP_ADDR` | 说明 |
|---|---|---|
| user | `:8081` | 已有 |
| product | `:8082` | 已有 |
| order | `:8083` | W2 新增，需要 MySQL |
| seckill | `:8084` | W2 新增，不需要 MySQL/Redis |

追加环境变量（`deploy/.env.example`，本地 `deploy/.env` 同步补）：

```dotenv
PRODUCT_BASE_URL=http://127.0.0.1:8082
ORDER_BASE_URL=http://127.0.0.1:8083
INTERNAL_HTTP_TIMEOUT=2s
```

### 错误码分段

沿用现有约定（1xxxx 用户、2xxxx 商品、5xxxx 系统）：

| 域 | 码 | 常量 | 含义 |
|---|---|---|---|
| order 3xxxx | 30001 | `CodeOrderInvalid` | 参数/请求体非法 |
| | 30002 | `CodeOrderNotFound` | 订单不存在或不属于当前用户 |
| | 30003 | `CodeSoldOut` | 库存不足/售罄 |
| | 30004 | `CodeAlreadyBought` | 该用户已抢到过该活动 |
| seckill 4xxxx | 40001 | `CodeSeckillInvalid` | 参数非法 |
| | 40002 | `CodeActivityNotOpen` | 活动不存在/未激活/不在时间窗 |
| | 40003 | `CodeSeckillSoldOut` | 售罄（由 order 30003 映射） |
| | 40004 | `CodeSeckillAlreadyBought` | 一人一单（由 order 30004 映射） |

> 跨域不直接透传错误码：seckill 的响应只出现 4xxxx，order 内部接口只出现 3xxxx。seckill 的 HTTP client 需要解析下游响应体里的 `code` 做映射。

### 订单状态

`1 = 待支付`、`2 = 已支付`、`3 = 已取消`。W2 只会产生 `1`。

### 一人一单语义

`UNIQUE(user_id, activity_id)` 表示**永久资格**：即使 W3 订单取消，同一用户也不能再次抢同一活动。这条先写进 ADR，W3 不返工。

---

## W2-0 决策与地基

- **状态**：完成（2026-11-26）
- **依赖**：无
- **目标**：把 W2 的 4 个关键决策固化成 ADR，并把错误码 / 端口 / env 准备好，后续卡片不再临时改约定。
- **涉及文件**：`docs/DECISIONS.md`、`internal/errs/errs.go`、`deploy/.env.example`、`docs/PROGRESS.md`

### 步骤

1. 新增 **ADR-0015**，包含 4 条决策：
   - 秒杀 → 订单使用同步 HTTP 内部接口 `POST /internal/orders`；B 阶段换 Kafka 时只替换这一段。
   - 价格以 order 服务在事务内读到的 `seckill_activities.seckill_price` 为准，请求体不携带价格。
   - 扣库存 + 建单在同一 MySQL 事务内；事务内禁止 HTTP/Redis 调用。
   - `orders` 使用唯一索引 `(user_id, activity_id)` 兜底一人一单；不加 `activity_id` 外键（热路径锁竞争）。
2. `internal/errs/errs.go` 增加上表 3xxxx / 4xxxx 常量。
3. `deploy/.env.example` 增加端口注释与三个新变量。
4. 更新 `docs/PROGRESS.md` 顶部快照与任务日志（一条 S 级）。

### 验收

- `make lint && go test ./... && make build` 全绿。
- ADR-0015 含背景/决策/理由/被否方案。
- 错误码注释写明「order 域 3xxxx / seckill 域 4xxxx」。

### Hint 策略

决策已在上文列全，本卡基本是文档与常量，AI 可直接维护（harness §19 例外）。

---

## W2-1 迁移 0002：`orders` 表

- **状态**：完成（2026-11-29）
- **依赖**：W2-0
- **目标**：建出订单表，唯一索引正确，up/down 可反复执行。
- **涉及文件**：`migrations/0002_create_orders.{up,down}.sql`

### 步骤

1. `make migrate-create NAME=create_orders` 生成文件。
2. 填写 DDL：

```sql
CREATE TABLE orders(
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

  order_no CHAR(26) NOT NULL COMMENT 'ULID，可按时间排序',
  user_id BIGINT UNSIGNED NOT NULL,
  activity_id BIGINT UNSIGNED NOT NULL,
  price INT UNSIGNED NOT NULL COMMENT '成交价快照，单位：分',
  status TINYINT NOT NULL COMMENT '1 待支付 / 2 已支付 / 3 已取消',

  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  PRIMARY KEY(id),
  UNIQUE KEY uk_orders_order_no (order_no),
  UNIQUE KEY uk_orders_user_activity (user_id, activity_id),
  KEY idx_orders_user_created (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

3. down 迁移写 `DROP TABLE orders;`。

### 关键坑

- 字段严格按计划 §2.1，不要顺手加 `product_id`（快照留给以后需要时再开 ADR）。
- 不加 `activity_id` 外键，理由写进 W2-0 的 ADR，不要只在代码里口头解释。
- 表注释/列注释沿用现有中文风格。

### 验收

```bash
make migrate
docker compose -f deploy/docker-compose.yml exec mysql \
  mysql -uroot -p"$MYSQL_PASSWORD" seckill -e "SHOW CREATE TABLE orders\G"
make migrate-down && make migrate
```

- 能看到 `uk_orders_order_no`、`uk_orders_user_activity` 两个唯一索引。
- 回滚不报 `Unknown table`。

---

## W2-2 order 服务骨架

- **状态**：完成（2026-12-10）
- **依赖**：W2-0、W2-1
- **目标**：服务能启动、连上 MySQL、`/healthz` 返回统一响应，`make lint/test/build` 全绿。
- **涉及文件**：
  - `services/order/internal/model/order.go`
  - `services/order/internal/repository/order.go`
  - `services/order/internal/service/order.go`
  - `services/order/internal/handler/router.go`
  - `services/order/cmd/server/main.go`

### 骨架要点

```go
// model
type OrderStatus int8

const (
    OrderStatusPending   OrderStatus = 1
    OrderStatusPaid      OrderStatus = 2
    OrderStatusCancelled OrderStatus = 3
)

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

```go
// repository：先定接口与哨兵错误，W2-3 再填实现
var (
    ErrSoldOut       = errors.New("sold out")
    ErrAlreadyBought = errors.New("already bought")
)

type OrderRepository interface {
    CreateWithStock(ctx context.Context, o *model.Order) error // TODO(user) W2-3
    GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error) // TODO(user) W2-4
}

type MySQLOrderRepository struct{ db *sql.DB }
```

`main.go` 直接对照 `services/product/cmd/server/main.go` 裁剪：保留 config / db / log / 优雅退出，去掉 Redis 与 product cache config；`HTTP_ADDR=:8083`。

### 关键坑

- `main.go` 只装配，不写业务（harness §12）。
- 骨架里允许 `TODO(user)`，但**本卡结束前必须保证可编译**；未实现的方法返回 `errors.New("not implemented")` 并在 W2-3/W2-4 清掉。
- 不要为了「先跑起来」写临时建表或 mock 数据。

### 验收

```bash
HTTP_ADDR=:8083 go run ./services/order/cmd/server
curl -s localhost:8083/healthz   # {"code":0,"message":"ok"}
make lint && go test ./... && make build
```

### Hint 策略

方向级：照抄 product 的 `main.go` 装配顺序；分层职责看 harness §12。

---

## W2-3 核心事务：条件更新 + 建单 + 一人一单

- **状态**：待开始
- **依赖**：W2-2
- **目标**：在**一个事务**内完成「校验活动 → 条件扣库存 → 建单」，并用唯一索引兜底一人一单。
- **涉及文件**：
  - `services/order/internal/repository/order.go`
  - `services/order/internal/service/order.go`
  - `services/order/internal/handler/order.go`（`POST /internal/orders`）
  - `services/order/internal/handler/router.go`
  - `services/order/internal/service/order_test.go`

### 事务契约

```text
BEGIN
  SELECT seckill_price, start_time, end_time, status
    FROM seckill_activities WHERE id = ?              -- 权威价格 + 活动态
  -- 活动不存在 / 未激活 / 不在时间窗 → 回滚并返回业务错误
  UPDATE seckill_activities
     SET seckill_stock = seckill_stock - 1
   WHERE id = ? AND seckill_stock > 0                 -- RowsAffected==0 → ErrSoldOut
  INSERT INTO orders(order_no, user_id, activity_id, price, status) VALUES(...)
  -- 1062 重复键 → ErrAlreadyBought（回滚会撤销上面的扣减）
COMMIT
```

方法签名建议：

```go
type CreateOrderInput struct {
    UserID     uint64
    ActivityID uint64
}

func (s *OrderService) Create(ctx context.Context, in CreateOrderInput) (*model.Order, error)
```

- `order_no` 用 `oklog/ulid/v2` 生成（harness §10 白名单，需 `go get`）。
- `POST /internal/orders` 请求体 `{"user_id":1,"activity_id":2}`，成功返回订单；错误按 3xxxx 映射。
- 内部接口 W2 不做鉴权，靠「不注册到网关」隔离；在 ADR 里记为已知限制。

### 关键坑（按重要性）

1. **不要先 SELECT 库存再判断再 UPDATE**：TOCTOU。条件更新本身持有行锁，是原子的。
2. **不要 `SELECT ... FOR UPDATE`**：多一次 RTT，条件更新已足够。
3. `RowsAffected==0` 才代表售罄；不要看 `seckill_stock` 的返回值（MySQL 不返回）。
4. 重复键判定用类型断言，不匹配字符串：

```go
var me *mysql.MySQLError
if errors.As(err, &me) && me.Number == 1062 { ... }
```

5. `defer tx.Rollback()` 与 `commit` 的错误都要处理（`errors.Join`），否则 `errcheck` 挂。
6. **事务内不做 HTTP/Redis**；事务只包 3 条 SQL。
7. 价格来自 SELECT，不接受请求体价格。
8. 时钟用注入的 `now func() time.Time`（与 activity service 一致），方便单测时间窗。

### 单测要求（fake repo）

- 成功建单。
- `ErrSoldOut` → 30003 / 409。
- `ErrAlreadyBought` → 30004 / 409。
- 活动未激活 / 未开始 / 已结束 → 40002 类的活动不可抢错误。
- 错误码不使用 1xxxx/2xxxx。

### 验收

```bash
# 手工：先用 product 接口建商品+活动，然后
curl -s -X POST localhost:8083/internal/orders \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"activity_id":1}'
# 重复调用同一 user_id+activity_id → 30004
# 把活动库存改成 1，用两个 user 抢 → 一个成功，一个 30003
make lint && go test ./... && make build
```

### Hint 策略

方向级 → 你真的卡住再给「指向 `database/sql` 的 `BeginTx` / `RowsAffected` / `MySQLError`」；核心事务代码不直接贴成品。

---

## W2-4 订单详情查询

- **状态**：待开始
- **依赖**：W2-3
- **目标**：`GET /api/v1/orders/{order_no}`，JWT 鉴权 + 归属校验。
- **涉及文件**：
  - `services/order/internal/repository/order.go`
  - `services/order/internal/service/order.go`
  - `services/order/internal/handler/order.go`
  - `services/order/internal/handler/router.go`

### 要点

- 路由挂 `middleware.Auth(jwtManager)`；`user_id` 从 `ctxkey.UserID(ctx)` 取。
- 查询 `WHERE order_no = ?`，未找到返回 30002 / 404。
- **归属不匹配也返回 30002 / 404**，不返回 403，避免订单号枚举。
- 响应不要带内部自增 `id` 以外多余字段（结构体 JSON tag 已定）。

### 验收

```bash
TOKEN=...   # 登录拿到的 JWT
curl -s localhost:8083/api/v1/orders/<order_no> -H "Authorization: Bearer $TOKEN"
# 无 token → 50001 / 401
# 用别人的 token 查 → 30002 / 404
```

---

## W2-5 seckill 服务：同步编排

- **状态**：待开始
- **依赖**：W2-3
- **目标**：`POST /api/v1/seckill/{activity_id}` 鉴权 → 校验活动 → 调 order 建单，并做跨域错误码映射。
- **涉及文件**：
  - `services/seckill/internal/config/client.go`
  - `services/seckill/internal/client/product.go`
  - `services/seckill/internal/client/order.go`
  - `services/seckill/internal/service/seckill.go`
  - `services/seckill/internal/handler/seckill.go`
  - `services/seckill/internal/handler/router.go`
  - `services/seckill/cmd/server/main.go`

### 流程

1. `middleware.Auth` 注入 `user_id`。
2. 解析 `activity_id`（非法 → 40001）。
3. `GET {PRODUCT_BASE_URL}/api/v1/activities/{id}`：
   - 404 → 40002；
   - `status != active` 或 `now` 不在 `[start_time, end_time)` → 40002。
4. `POST {ORDER_BASE_URL}/internal/orders`，body `{user_id, activity_id}`。
5. 映射下游 `code`：
   - `30003` → 40003；
   - `30004` → 40004；
   - 其它 4xx/5xx → 原样或 50000，但**网络失败不得报售罄**。
6. 成功返回 `{order_no, price, status, created_at}`。

### 关键坑

- HTTP client 必须设超时（`INTERNAL_HTTP_TIMEOUT`，默认 2s），请求用 `c.Request.Context()`，不要 `context.Background()`（lint `noctx`）。
- 下游响应体要完整读取并 `defer Body.Close()`（`bodyclose`）。
- 区分「业务失败」与「下游不可用」：网络错误/5xx → 500 或 502，不能落成 40003。
- seckill 不需要 MySQL/Redis，`main.go` 只加载 config + 装配 client。
- 活动校验在 seckill 与 order 各做一次是刻意的：前者快速失败，后者权威兜底。

### 验收

```bash
# 正常抢购
curl -s -X POST localhost:8084/api/v1/seckill/1 -H "Authorization: Bearer $TOKEN"
# 同一活动再抢 → 40004
# 未开始/已结束活动 → 40002
# 库存耗尽 → 40003
# 停掉 order 服务 → 500/502，而不是 40003
```

---

## W2-6 并发验收 + E2E + 收口

- **状态**：待开始
- **依赖**：W2-5
- **目标**：用真实 MySQL 证明「不超卖 + 一人一单」，并完成 W2 收口。
- **涉及文件**：
  - `services/order/internal/repository/order_integration_test.go`（`//go:build integration`）
  - `scripts/e2e_w2.sh`（可选）
  - `docs/PROGRESS.md`、`README.md`

### 集成测试（核心验收）

- 开关：未设置 `TEST_MYSQL_DSN` 时 `t.Skip`。
- 造数：直接 SQL 插入 1 个上架商品 + 1 个 active 活动，库存 100。
- 用例 A（防超卖）：100 个不同 user 并发抢 → 成功 100、库存 0、订单 100。
- 用例 B（一人一单）：同一 user 并发 100 次 → 成功 1、其余 30004。
- 用例 C（超额）：库存 100，150 个不同 user 并发 → 成功 100、50 个 30003。
- 断言：`SELECT seckill_stock` 与订单数一致，订单无重复 `order_no`、无重复 `(user_id, activity_id)`。
- 清理：`t.Cleanup` 删除订单/活动/商品。

```bash
TEST_MYSQL_DSN='root:密码@tcp(127.0.0.1:3307)/seckill?parseTime=true' \
  go test -tags integration ./services/order/... -run TestConcurrent -count=1 -v
```

### E2E 冒烟

注册 → 登录 → 建商品 → 建活动 → 抢购 → 查订单，全部走真实 HTTP；把命令固化到 `scripts/e2e_w2.sh`，后续里程碑可复用。

### 收口清单

- [ ] `make lint && make test && make build` 实际执行通过。
- [ ] 集成测试 A/B/C 通过，结果贴进 PROGRESS 任务日志（含库存/订单数）。
- [ ] PROGRESS 顶部快照更新为「W2 完成，下一步 W3」。
- [ ] README 补 4 个服务的启动顺序与 W2 API。
- [ ] 无残留 `TODO(user)`、调试代码、教学注释。
- [ ] ADR-0015 与实际实现一致（若有偏差，补 ADR 或修正）。

### Hint 策略

并发测试的 goroutine / WaitGroup / 结果收集给方向级提示；断言与清理自己写。

---

## 已完成卡记录

（每完成一张卡，把状态改为「完成」并在此追加：日期 / 卡号 / 实际耗时 / 卡点 / 下一步）

| 日期 | 卡 | 实际耗时 | 卡点 | 备注 |
|---|---|---|---|---|
| 2026-11-26 | W2-0 | 约 0.5 天 | 无 | ADR-0015、3xxxx/4xxxx 错误码、env；AI 负责文档与测试，业务代码由用户手写 |
| 2026-11-29 | W2-1 | 约 1 天 | `CURRENT_TIMRSTAMP` 拼写、索引后多余逗号、本地 dirty 状态 | 修正 DDL 并统一索引命名；`up → down → up` 验证通过，中文注释编码正确 |
