# Execution Harness for WSL2 (`opencode` / DeepSeek)

> 本文件为 WSL2 执行侧的硬性执行约束。每次开工前必须与 `.local/PLAN.md` 一同通读并严格遵守。

1. **Scope Lock（范围锁）**
   - 只创建或修改 `.local/PLAN.md`（或 `.local/REVIEW_FIX_PLAN.md`）明确列出的文件。
   - 禁止顺手重构 `internal/` 或已有 `services/{user,product}`；除非蓝图明确要求，禁止修改 `harness_project.md`、`docs/DECISIONS.md`、`Makefile` 或 `go.mod`。

2. **Go & Architecture Hygiene（工程铁律，对齐 `harness_project.md` §3/§10–§12）**
   - `cmd/server/main.go` 只做依赖装配与优雅退出，严禁写业务逻辑。
   - `handler` 层不得直接访问 `repository`，必须经由 `service`。
   - 数据访问仅用标准库 `database/sql` + 手写 SQL；禁止引入 ORM，禁止在代码里自动建表。
   - 所有 IO 函数首参必须为 `context.Context`；日志统一使用 `log/slog`（禁止 `fmt.Println`）；错误统一用 `fmt.Errorf("...: %w", err)` 包装，禁止静默吞错（若 `defer` 中必须忽略错误，沿用仓库已有 `_ = conn.Close()` 惯例）。
   - import 严格分三组并空行分隔：标准库 / 三方依赖 / `github.com/Shinonome-Ryoko14/Distributed-Seckill/...`。
   - 禁止擅自 `go get` 引入白名单外的新依赖。

3. **Compile-Verify Loop（编译-验证闭环）**
   - 每次实质性修改后，必须在 WSL2 原生 ext4 目录内执行 `.local/PLAN.md` 规定的全部检查命令（至少包含 `make lint`、`go test ./...`、`make build` 及指定运行时冒烟）。
   - **严禁口头宣称通过**：必须把真实命令和完整/关键终端输出粘贴到 `.local/HANDOFF.md`。

4. **Circuit Breaker（防死循环熔断）**
   - 若同一个编译、lint、迁移或测试错误连续修复 **3 次** 仍未解决，**立即停止改代码**。
   - 将完整报错日志、根因假设、已尝试的 3 次修复写入 `.local/HANDOFF.md` 的「熔断记录」区，提交并推回 `wsl-impl` 交由 Windows 架构师接管。

5. **Git Delivery（洁净交付）**
   - 业务改动与 `.local/HANDOFF.md` 分开提交（或保证业务 commit 干净、遵循 Conventional Commits：`feat:` / `fix:` / `test:`，便于 Windows 侧 `cherry-pick` 纯业务 commit 到 `main`）。
   - 完成后推送：`git push win HEAD:refs/heads/wsl-impl`。
