# 48 — codebuddy cli 适配(腾讯 Claude Code 衍生品)

Type: AFK

## 背景

codebuddy(`cbc`/`codebuddy`,腾讯 `@tencent-ai/codebuddy-code`,v2.141.0)是 Claude Code 的衍生 CLI,TUI 行为与 Claude Code 高度同源。实测对照:

| 维度 | claude code | codebuddy | 处理 |
|------|-------------|-----------|------|
| 注入 `send-keys -l + Enter` | ✓ | ✓ 实测成功 | 复用 |
| busy 标记 `esc to interrupt` | ✓ | ✓ 完全相同字符串 | 复用 |
| 中断 `Escape` | ✓ | ✓(`⏵⏵ … Esc to reset`) | 复用 |
| idle 提示符 | `❯` | `>` | **改判定锚点** |
| `--dangerously-skip-permissions` | ✓ | ✓ `-y` 同义 | 复用形,改二进制名 |
| root sandbox env | `IS_SANDBOX=1` | `CODEBUDDY_IS_SANDBOX=1` | 改 env 名 |
| `--continue` / `--resume <id>` | ✓ | ✓ 完全一致 | 复用 |
| `--session-id <uuid>` | ✓ | ✗ **无此 flag** | **不记 id,走 --continue** |

## 方案(决策:不记 id;独立文件)

- **A(ii) 不记 session id**:codebuddy 无 `--session-id`,全程用 `--continue`(每个目录最近会话),与 claude 的 resume 路径一致。`NewSessionArgs` 返回不带 id 的参数;`recorded[session]` 记 `""`,`restart` 走 `--continue`。不引入 PostLaunchSessionID,避免依赖 codebuddy 内部状态文件格式。
- **B(i) 独立适配器文件**:`pkg/adapter/codebuddy.go` + `codebuddy_detector.go`,不重构 claude detector(零风险动现有代码)。

### codebuddy.go(CodeBuddyLauncher)
- `Command()` → `("codebuddy", ["--dangerously-skip-permissions"])`(等价 `-y`)
- `ResumeArgs("")` → `["--continue", "--dangerously-skip-permissions"]`;非空 → `["--resume", id, "--dangerously-skip-permissions"]`
- `NewSessionArgs(id)` → 忽略 id(无 `--session-id`),返回 `["--dangerously-skip-permissions"]`
- `RootEnv()` → `["CODEBUDDY_IS_SANDBOX=1"]`(root 下免批准所需的 sandbox env,对应 claude 的 `IS_SANDBOX=1`)
- `CheckPrereqs()` → 查 `tmux` + `codebuddy`
- `InitTemplate()` → 标准 agentlink CLAUDE.md 模板(注:codebuddy 读 `CODEBUDDY.md`/`AGENTS.md`,但 agentlink 统一写 `CLAUDE.md` 作 marker,不影响)

### codebuddy_detector.go(CodeBuddyDetector)
- `IsBusy` → `strings.Contains(pane, "esc to interrupt")`(与 claude 同串,直接复用判定)
- `IsPromptEmpty` → `strings.Contains(pane, "⏵⏵ bypass permissions")`。codebuddy 底部稳定指纹行 `⏵⏵ bypass permissions on (shift+Tab to cycle) ← for agents`,出现即表示已就绪且确实是 codebuddy 本体;比裸扫 `>` 稳(普通 shell 也有 `>`)。

### registry
`adapter.go` 加一项 `codebuddy`,自动派生进 `SupportedAgents`/`AvailableAgents`/`session add` 候选/whoami 提示。

## 验收
- [ ] `agentlink session add --type codebuddy <name>` 创建成功
- [ ] 新建会话用 `--continue` 态运行(root 下 `CODEBUDDY_IS_SANDBOX=1` 生效)
- [ ] agent busy 时 `esc to interrupt` 出现 → 不注入;idle 时 `⏵⏵ bypass permissions` 出现 → 注入成功
- [ ] `tmux send-keys Escape` 成功中断
- [ ] `restart` 后 `--continue` 恢复
- [ ] `go build ./...` + `go test ./...`
- [ ] claude/tclaude/dsh-tui 不受影响
