# 44 — session remove 不同步本地(config + tmux),restart 打印与实际启动两头都不对

Type: BUG

## 现象

`agentlink session remove` 掉几个 session 后,`agentlink restart` 仍把被删的 session 打印出来,让人以为它们还在。实测三方不一致:

- server(redis device sessions):`["main","worker","scene-gen"]` ← remove 对 server 生效了
- 本地 `config.toml [sessions]`:仍列全部 7 个(含已删的 alice/bob/mike/undercover-dm)
- tmux:被删的 4 个老会话(claude + poller)**仍在跑**,已 13+ 天,server 不认它们,还在空轮询

## 根因(三处)

1. **`RunSessionRemove`(pkg/cli/runtime/session.go)只改了 server + 删 base_dir 目录**,没更新本地 `config.toml [sessions]`、也没杀该 session 的 tmux(`<name>` 与 `<name>-poller`)。→ 陈旧 config + 僵尸进程。

2. **`RunResume`(restart)打印的是 `resumeSessionList(cfg)`(= config `[sessions]`)**,而真正启动的 `launchSessions` **写死了 `[]string{"main","worker"}`**。→ 打印读一份、启动用另一份,两份都不等于 server 真实清单。

3. **`launchSessions` 写死 main/worker** → restart 永远不会重启自定义 session(如 scene-gen);scene-gen 现在活着纯粹是 `session add` 时起的,restart 从不管它。

## 方案(让 config `[sessions]` 成为单一真相源)

- **`RunSessionRemove`**:server patch + 删目录之后,追加
  (a) 从 `config.toml [sessions]` 删掉该 name(复用 `UpdateSessionID` 的重写逻辑,或加一个 `RemoveSessionID`);
  (b) `tmux kill-session -t =<name>` 和 `=<name>-poller`(session 目标,tmux 2.7 OK)。
- **`RunResume` + `launchSessions`**:restart 时按配置的 session 全量启动,不再写死 main/worker。把要启动的 session 列表传进 `launchSessions`(RunResume 已算出 `sessionNames`),让"打印"和"实际启动"用同一份。init 首次仍可默认 main/worker。
- 顺带确认 `session add` 已把新 session 写进 config `[sessions]`(scene-gen 在 config 里说明这条 OK)。

## 备注

本次已手动处置现网:杀掉 4 个僵尸会话(claude+poller)、把 config `[sessions]` 同步为 `[main, worker, scene-gen]`,四方(server/config/tmux/base_dir)现已一致。此 issue 修的是让 `session remove` 以后自动做到这些。
