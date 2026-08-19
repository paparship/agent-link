# 47 — dsh-tui 支持(DeepSeek Harness 终端 TUI)

<!-- 原编号 46,与 attach 客户端尺寸修复(#46)撞号,改为 47 -->

Type: AFK

## 背景

dsh(DeepSeek Harness) 是 DeepSeek 开源的 agent 框架,其 TUI 插件 `deepseek-harness-tui` 提供了类似 Claude Code 的终端交互体验,但在架构上有一个根本差异:

- **Claude Code**:闭源,agent 状态只能通过 tmux pane 内容反推(字符检测 `esc to interrupt` / `❯`)
- **dsh**:开源,基于 Cordis 插件系统,内部通过 `agent/status` 事件广播 `"running"` / `"idle"` 状态

因此 dsh-tui 的适配**不应走 tmux 字符检测路线**,而应利用其事件系统直接获取状态——更可靠、零延迟、零误判。

## 方案

### 整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│ dsh process (Cordis)                                            │
│                                                                 │
│  agent/status ──→ dsh-agentlink-bridge ──→ /tmp/dsh-agent-status │
│  agent/created──→ dsh-agentlink-bridge ──→ /tmp/dsh-agent-status.session
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
                      │                    │
                      ▼                    ▼
             agentlink poller       agentlink launchSessions
              DshTuiDetector         PostLaunchSessionID()
                 读文件                   读文件
```

### 1. dsh-agentlink-bridge(Cordis 插件,驻在 dsh 进程内)

一个极小的 dsh bundle 插件,作用是监听 Cordis 事件并写出到文件,供 agentlink 在进程外读取:

```js
// 监听 agent/status → 写 /tmp/dsh-agent-status  (内容: "running" | "idle")
// 监听 agent/created → 写 /tmp/dsh-agent-status.session (内容: session id)
```

**为什么是插件而非进程间通信?** dsh 的 Cordis 事件是进程内广播,agentlink 无法直接订阅。最轻量的跨进程方案就是文件——`writeFileSync` 原子写入,agentlink 侧 `os.ReadFile` 读取,无锁无竞态。

### 2. 适配器层(agentlink 侧)

| 接口 | 实现 | 与 Claude Code 的区别 |
|------|------|----------------------|
| `AgentLauncher` | `DshTuiLauncher` | `Command()` → `dsh --profile tui`;无需 `--dangerously-skip-permissions`;无需 `RootEnv()` |
| `IdleDetector` | `DshTuiDetector` | `IsBusy` 读文件而非 tmux pane;`IsPromptEmpty` 始终返回 true(注入方式不同) |
| `PostLaunchSessionID` | 读 `/tmp/dsh-agent-status.session` | Claude Code 有 `--session-id`,dsh 不支持,需后置回读 |

### 3. Session id 处理(关键差异)

Claude Code 支持 `--session-id <uuid>` 启动时指定 id,agentlink 自生成 UUID 传入,立即写入 config。dsh 不支持该参数,因此:

| 阶段 | Claude Code | dsh-tui |
|------|-------------|---------|
| **新建会话** | `--session-id <agentlink-uuid>` | `dsh --profile tui`(无 id),启动后轮询 bridge 文件得真实 id |
| **恢复会话** | `--continue`(每个目录单一会话) | `--continue` 或 `--resume <id>`(deepseek-harness-tui 均支持) |
| **id 记录** | 启动前已知,立即写 config | 启动后等待 bridge 写入,再写 config |

`launchSessions` 新增了后置读取逻辑:启动存活探测通过后,若 launcher 实现了 `PostLaunchSessionID()` 接口,最多轮询 8 秒读取真实 session id。

### 4. 消息注入与中断

| 操作 | 方式 | dsh-tui 兼容性 |
|------|------|---------------|
| **发送消息** | `tmux send-keys -l <text>` + `send-keys Enter` | ✅ TUI 从 stdin 读,与 Claude Code 相同 |
| **中断运行** | `tmux send-keys Escape` | ✅ `app.cancel` 键绑定为 `Escape` |
| **等待空闲** | 轮询 `IsBusy`(读文件) + `IsPromptEmpty`(恒 true) | ✅ 无字符检测,无 ANSI 干扰 |

## 实现

### A. adapter 注册

`pkg/adapter/adapter.go` 加一行:

```go
"dsh-tui": {
    newLauncher: func() AgentLauncher { return &DshTuiLauncher{} },
    newDetector: func() IdleDetector { return &DshTuiDetector{} },
},
```

`SupportedAgents()` / `AvailableAgents()` / `whoami` 提示自动派生,无需改文案。

### B. DshTuiLauncher

`pkg/adapter/dsh.go`:

- `Command()` → `("dsh", ["--profile", "tui"])`
- `ResumeArgs(sessionID)` → 非空走 `--resume <id>`,空走 `--continue`
- `NewSessionArgs(sessionID)` → 忽略 sessionID,返回 `["--profile", "tui"]`
- `PostLaunchSessionID()` → 读 `/tmp/dsh-agent-status.session`
- `CheckPrereqs()` → 检查 `tmux` + `dsh`
- `RootEnv()` → nil(dsh 无需 root 特殊处理)
- `InitTemplate()` → 标准 agentlink CLAUDE.md 模板

### C. DshTuiDetector

`pkg/adapter/dsh_detector.go`:

- `IsBusy(paneContent)` → 忽略参数,读 `/tmp/dsh-agent-status` 内容是否为 `"running"`
- `IsPromptEmpty(paneContent)` → 始终 true(注入通过 tmux send-keys,无需等输入框为空)

### D. launchSessions 后置读 id

`pkg/cli/runtime/init.go`:

- 新增 `agentlinkPostLaunchID` 接口: `PostLaunchSessionID() string`
- 存活探测通过后,若 launcher 实现了该接口,循环最多 8 秒读取真实 session id
- 读到的非空 id 覆盖 `recorded[session]`,写入 config

### E. dsh-agentlink-bridge(插件,不在 agentlink 仓库)

- 位置: `/root/dsh-agentlink-bridge/`(用户仓库,非 agentlink 托管)
- 作用: 监听 `agent/status` / `agent/created` 事件,写文件
- 安装: `dsh plugin --profile tui add <path>`,自动加入 bundle 列表

## 边界与注意事项

### 1. 两种 TUI 插件的差异

`deepseek-harness-tui`(大而全,本实现默认)和 `@tomowang/dsh-tui`(轻量)在以下几点行为不同:

| 能力 | `deepseek-harness-tui` | `@tomowang/dsh-tui` |
|------|:---:|:---:|
| `--continue` | ✅ | ❌ |
| `--resume <id>` | ✅ | ✅ |
| 依赖规模 | 45 个 | 7 个 |
| 状态栏文本 | 无(仅 glyph 符号) | `running` / `idle` 明文 |

`ResumeArgs` 目前按 `deepseek-harness-tui` 实现。若迁至 `@tomowang/dsh-tui`,需将空 sessionID 的 fallback 改为 `["--profile", "tui"]`(无 `--continue`)。

### 2. 文件写入可靠性

`/tmp/dsh-agent-status` 放在 `/tmp`(tmpfs),进程退出后自动清除,无残留。多个 dsh 进程同时运行时会互相覆盖——目前 agentlink 每个设备只跑一个 agent 会话,不会冲突。若未来支持多 dsh 实例,需改为按 session id 分文件。

### 3. 启动时序

`PostLaunchSessionID` 依赖 bridge 插件在 dsh 启动后完成初始化。dsh 的 bundle 加载是同步的,`agent/created` 事件在 agent 创建后立即触发,因此 bridge 文件在 agent 可用前就已写入。8 秒轮询超时已覆盖冷启动 + 模型加载场景。

## 验收

- [ ] `agentlink init --server <url> --password <pw>` 交互式向导出现 `dsh-tui` 选项(通过 registry 自动派生)
- [ ] `agentlink session add --type dsh-tui <name>` 创建成功,回显 `agent: dsh-tui (permanent)`
- [ ] 新建会话后 `/tmp/dsh-agent-status` 内容为 `idle`,`.session` 文件内容为真实 session id
- [ ] 新建会话后 `~/.agentlink/config.toml` 的 `[sessions]` 记录的是**真实** session id(非空,非随机 UUID)
- [ ] agent 工作时 `cat /tmp/dsh-agent-status` 返回 `running`,空闲时返回 `idle`
- [ ] 轮询器(poller)在 agent 空闲时成功注入消息,繁忙时等待
- [ ] `tmux send-keys -l <text>` + `Enter` 成功将消息输入 dsh TUI 并发送
- [ ] `tmux send-keys Escape` 成功取消正在运行的 turn
- [ ] `agentlink restart` 后 `--continue` 恢复最近会话,而非创建新会话
- [ ] `agentlink attach <session>` 通过 `launcher.Command()` 正确启动 `dsh --profile tui`
- [ ] 构建与测试通过:`go build ./...` + `go test ./...`
- [ ] 老 config(无 dsh-tui session)不受影响,claude/tclaude 行为不变