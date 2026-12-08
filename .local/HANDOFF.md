# HANDOFF — WSL2 执行验收单

> 本文件由 WSL2 侧 `opencode` / DeepSeek 在每次任务完工或触发 3 次熔断时填写，随后推回 `win` 的 `wsl-impl` 分支交由 Windows 架构师验收。

- **当前任务**：W2-2 `order` 服务骨架
- **状态**：`PENDING`（等待 WSL2 首次施工）

---

## 1. 执行环境

| 项 | 值 |
| :--- | :--- |
| Host | （如 WSL2 Ubuntu 24.04） |
| 仓库路径 | （必须为原生 ext4，如 `~/Distributed-Seckill`） |
| Go 版本 | |
| MySQL 状态 | （如 docker compose `127.0.0.1:3307` running） |
| 提交 Commit | （纯业务 commit hash + message） |

---

## 2. 改动文件清单

### 新增
| 文件 | 用途 |
| :--- | :--- |
| | |

### 修改
| 文件 | 变更说明 |
| :--- | :--- |
| | |

---

## 3. 验收命令与真实输出

### 3.1 `make lint`
```console
(粘贴真实输出)
```

### 3.2 `go test ./...`
```console
(粘贴真实输出)
```

### 3.3 `make build`
```console
(粘贴真实输出)
```

### 3.4 `/healthz` 运行时冒烟
```console
(粘贴 curl 输出与优雅退出日志)
```

---

## 4. 熔断记录（若未触发可写“无”）

- **是否触发 3 次熔断**：否 / 是
- **完整报错日志**：
- **根因假设与已尝试的修复**：
