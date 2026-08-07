# 45 — attach 回退用 new-session 未命名,会话变数字名,poller 找不到窗口

Type: BUG

## 现象

从多个设备 attach 一个 session 后,该会话被"改名"成数字(如 `screenplay-gen` → tmux 会话 `310`),它的 poller 随即 `capture-pane -t =screenplay-gen` 报 `can't find pane`,消息再也注不进去。现网还累积了一堆数字名会话(310/311/316/…/322)。

## 根因

`RunAttach`(pkg/cli/runtime/session.go)在目标 tmux 会话**不存在**时走回退,重新拉起 agent:

```go
cmdArgs := []string{"new-session", "-c", sessionDir, "sh", "-c", inner}
```

`tmux new-session` **没带 `-s <session>`** → tmux 分配一个自增数字名。于是:

- 当 `screenplay-gen` 的 tmux 会话已消失(agent 退出、或某次多设备 attach 时它恰好不在),`agentlink attach screenplay-gen` 的 `has-session -t =screenplay-gen` 为假 → 进回退 → 用未命名的 `new-session` 拉起 agent → 会话叫 `310` 而不是 `screenplay-gen`;
- `screenplay-gen-poller` 仍按 `=screenplay-gen` 找 → `can't find pane` → poller 失效;
- 每次撞回退都新增一个数字名会话,越积越多。

`init.go` 里的两处 `new-session` 都带了 `-s`(main/worker/scene-gen 命名正确),唯独 attach 回退漏了。

## 方案

attach 回退的 `new-session` 补上 `-s <session>`:

```go
cmdArgs := []string{"new-session", "-s", session, "-c", sessionDir, "sh", "-c", inner}
```

创建时即命名为 `<session>`,poller 的 `=session` 精确匹配继续生效,不再产生数字名会话。

## 备注(未在本 issue 处理)

attach 回退是"新起一个全新 agent"(`launcher.Command()`,不带 --continue/--session-id),不会续接原对话,也不会同时拉起 poller。这与 `restart`(--continue + 起 poller)不同,属另一独立话题,本次只修命名 bug。
