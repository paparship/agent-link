# 46 — 换设备 ssh + attach 时屏幕被上个(更小的)client 限制尺寸

Type: BUG

## 现象

换一台设备 ssh 进来 `agentlink attach <session>` 时,概率出现屏幕有效区域被上一个设备限制,例如状态栏提示 `(size 176x50 from a smaller client)`。新设备明明更大,却被旧 client 的尺寸卡住。

## 根因

tmux 默认:多个 client attach 同一个 session 时,窗口尺寸取所有 client 的**最小值**。换设备时旧 client 往往没干净断开(网络掉线、终端没退),它还挂在 session 上,于是新 client 被它的小尺寸约束。

`RunAttach`(pkg/cli/runtime/session.go)和 init 后的自动 attach(cmd/agentlink/main.go)都用的是 `tmux attach -t =<session>`,不会踢掉旧 client。

## 方案

attach 时加 `-d`:`tmux attach -d -t =<session>`。`-d` 会 detach 该 session 上的其它 client,使新 client 成为唯一 client,尺寸随新 client。正合"换设备"的语义。两处都改:

- `RunAttach` 的 existing-session 分支;
- init 后的自动 attach(`=main`)。

`-d` 跨版本可用(tmux 2.7 亦支持)。

## 权衡

`-d` 会把其它 client 踢下线,所以"两台设备同时看同一 session"的用法会被打断。但本 issue 的场景正是换设备,踢掉残留旧 client 即为所需;若将来要支持并发多端,可再引入 `window-size largest`(tmux ≥ 2.9)等选项。
