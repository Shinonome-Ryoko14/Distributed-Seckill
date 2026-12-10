# 架构师跨会话交接包（`Distributed-Seckill`）

> 新会话在 `D:\Distributed-Seckill` 开场时，只需读取本文件 + `docs/PROGRESS.md` 顶部快照 + `.local/LEARNING_MAP.md`，即可无缝衔接全部进度、双端协同铁律与分层学习机制。

## 1. 三方分工与协作红线（严格遵守）

| 角色 | 所在环境 | 职责边界 |
| :--- | :--- | :--- |
| **学习者 & 架构评审（用户）** | 双端决策中心 | 审 Spec/DDIA Tradeoff、Tier 2 难点吃透（手写核心片段或主导并发/故障实验与逐行拷打）、Code Review、最终合入拍板 |
| **架构师 & Reviewer（Antigravity）** | Windows · `D:\Distributed-Seckill` | 仓库调研、结合 DDIA 拆解原理与权衡、编写 `.local/PLAN.md` 与 `.local/REVIEW_FIX_PLAN.md`、Diff Review、挑出纯业务 commit 合入 `main`；**不直接修改业务源码** |
| **执行开发者（`opencode` / DeepSeek）** | WSL2 原生 ext4 · `~/distributed-seckill` | 按 `.local/FLASH_RULES.md` + `.local/PLAN.md` 写代码、跑 `make lint && go test ./... && make build` 与运行冒烟、填写 `.local/HANDOFF.md` 并推回 `wsl-impl` |

### 四条不可突破的红线
1. **原生文件系统铁律**：WSL2 侧所有开发、Go 编译、单测与 Docker 操作必须在原生 ext4（`~/distributed-seckill`，全小写）执行，**严禁在 `/mnt/d/` 下直接开发或构建**；Docker 由 Windows 侧 Docker Desktop 提供，使用 `make up` 前先在 Windows 手动启动 Docker Desktop。
2. **本机 Git 互联**：WSL2 侧通过 `git remote add win /mnt/d/Distributed-Seckill` 互联：
   - 拉取蓝图：`git fetch win`
   - 交回代码：`git push win HEAD:refs/heads/wsl-impl`
   - Windows 侧常驻 `main` 或 `feat/<module>`，**不要检出 `wsl-impl`**，避免 `git push win` 被拒。
3. **上游洁净红线**：`.local/*` 仅作本地双端协作与学习支架，必须放在独立的 `chore(local): ... [DO NOT UPSTREAM]` 提交中；向 GitHub `origin` 推送前，只 `cherry-pick` 纯业务 commit 到干净分支（或 `rebase -i` 丢弃 `chore(local)`）。
4. **分层学习铁律**：见 `.local/LEARNING_MAP.md`。仅当某主题达到 **L2（工程熟练）** 时，才可作为 Tier 1 放手交由 WSL2 DeepSeek 全权写码；L0–L1（Tier 2）必须先做 DDIA 原理对齐并通过卡末 3 问自测。

---

## 2. 当前仓库与环境基线

- **Windows 仓库**：`D:\Distributed-Seckill`（`origin` = `https://github.com/Shinonome-Ryoko14/Distributed-Seckill.git`）
- **基线提交**：`main @ d6229d4`（`feat(order): add order service skeleton and healthz endpoint (W2-2)`）
- **当前里程碑**：**A（同步直连全链路，W1–W3）**
  - 已完成：W1（user/product/activity + JWT + 缓存）+ W2-0（ADR-0015 / 错误码 / env）+ W2-1（`orders` 迁移）+ W2-2（`order` 服务骨架）
  - 当前任务：**W2-3 核心事务**（Tier 2，对标 DDIA Ch.7 Transactions：条件更新防超卖 + 建单 + 一人一单）
  - 下一站：**W2-4 订单详情查询**（Tier 1，JWT + 归属校验）
- **环境与工具链**：Go `1.25.0`、MySQL `8.0`（宿主 `:3307`）、Redis `7`（宿主 `:6379`）、`golangci-lint v2.12.2`、`goimports v0.49.0`、`golang-migrate v4.19.1`。
- **仓库既有文档**：`harness_project.md`、`docs/PROGRESS.md`、`docs/DECISIONS.md`、`docs/W2_TASK_CARDS.md` 均保持原样入库，不与 `.local/` 混写。

---

## 3. 日常协同标准口令（WSL2 侧 `opencode` / DeepSeek）

### 首次打通 WSL2 侧（一次性）
```bash
cd ~/distributed-seckill
git remote add win /mnt/d/Distributed-Seckill   # 若已添加可跳过
git fetch win
git checkout -b feat/w2-order-tx win/main
```

### 发给 WSL2 DeepSeek 的固定开工口令
> 请先确认当前位于 WSL2 原生目录 `~/distributed-seckill` 并已同步最新 `win` 蓝图，然后完整阅读 `.local/FLASH_RULES.md` 与 `.local/PLAN.md`。严格按蓝图清单在当前分支施工，跑通全部验收命令并将真实终端输出写入 `.local/HANDOFF.md`，最后提交并执行 `git push win HEAD:refs/heads/wsl-impl`。
