# 43 — agent 发完消息后干等 reply,前台不结束回合就永远收不到

Type: BUG

## 现象

概率复现:agent 执行 `agentlink send` 后,决定"等对方回复",于是一直占着回合 sleep-wait。但只要它在前台(生成中 / 跑命令 / 干等),就永远收不到回复。

## 根因

poller 注入消息的唯一条件是本会话 pane **空闲在 `❯` 提示符**(`poller.go`:`!IsBusy && IsPromptEmpty` 才 send-keys)。这是 tmux 注入模型的硬约束 —— 回合中途无法注入(会破坏输入)。agent 只要不结束回合,reply 就一直躺在 inbox,死等。

task 结果同理:`handleTaskResult` 通过 `notifyInbox` 把结果推进发起方 inbox,一样只在发起方空闲时注入。原来 `tasks.go` 的 `no need to poll` 反而误导 agent"等着就行",加剧此坑。

## 方案

在动作输出里提示 agent「要收回复就结束回合」(纯文案,不动 poller/server):

- `messages.go`(send 成功后):`  To receive the reply, end your turn.`
- `tasks.go`(task 发出后):把 `Result will be delivered via notification when done — no need to poll.` 改为 `Result will be delivered when done — end your turn to receive it (no need to poll).`
