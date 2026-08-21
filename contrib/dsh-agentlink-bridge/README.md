# dsh-agentlink-bridge

A tiny [Cordis](https://cordis.js.org) plugin that lets agentlink drive a
`dsh --profile tui` (DeepSeek Harness TUI) session as a `dsh-tui` agent.

## Why

Claude Code is closed-source, so agentlink infers its busy/idle state by
scraping the tmux pane (`esc to interrupt` / `❯`). dsh is open-source and
broadcasts `agent/status` (`running`/`idle`) internally — far more reliable.
This plugin bridges that in-process event to the filesystem so agentlink (a
separate process) can read it.

## What it writes

Keyed by the `AGENTLINK_SESSION` env var agentlink injects at launch, so
multiple dsh sessions on one device never clobber each other (issue 47):

- `/tmp/dsh-agent-status-<session>`         — `running` | `idle`
- `/tmp/dsh-agent-status-<session>.session` — the real dsh session id

agentlink's `DshTuiDetector` reads the first (idle → safe to inject; missing →
treated as busy), and `DshTuiLauncher.PostLaunchSessionID` reads the second to
record the real session id (dsh has no `--session-id`). **Keep these paths in
sync with `pkg/adapter/dsh.go`.**

## Install

```sh
dsh plugin --profile tui add /path/to/contrib/dsh-agentlink-bridge
```

This appends the bundle to dsh's tui profile (see `cordis.patch.yml`). No
agentlink-side install step — the launcher sets `AGENTLINK_SESSION` for you.

## Note

This is a versioned copy. The plugin is loaded by dsh, not by agentlink, so it
is not compiled into the binary — but it lives here so the file-path contract
stays in lockstep with the Go adapter.
