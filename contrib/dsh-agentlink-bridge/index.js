/**
 * dsh-agentlink-bridge — exposes agent status to agentlink via a file.
 *
 * Listens to `agent/status` events emitted by the dsh agent and writes the
 * current status (`running` or `idle`) to a per-session status file, so
 * agentlink can read it without parsing terminal output. Also writes the
 * current session id to the same path with a `.session` suffix so agentlink
 * can record the real id for agents that don't support --session-id.
 *
 * This is the versioned copy of the plugin. Install it into dsh with:
 *   dsh plugin --profile tui add /path/to/this/dir
 * (see README.md). agentlink's DshTuiLauncher/DshTuiDetector read the exact
 * same paths — keep the two in sync (agentlink issue 47).
 *
 * @module dsh-agentlink-bridge
 */
import { writeFileSync } from 'node:fs'

export const name = 'agentlink-bridge'
export const inject = ['agents']

// Keyed by the AGENTLINK_SESSION env var agentlink injects when launching dsh,
// so multiple dsh sessions on one device write to separate files instead of
// clobbering a shared one (agentlink issue 47). Falls back to the unsuffixed
// path when the var is absent (manual launch / older agentlink).
const SUFFIX = process.env.AGENTLINK_SESSION ? `-${process.env.AGENTLINK_SESSION}` : ''
const STATUS_FILE = `/tmp/dsh-agent-status${SUFFIX}`
const SESSION_FILE = `/tmp/dsh-agent-status${SUFFIX}.session`

export function apply(ctx) {
  // Initial state: idle
  writeFileSync(STATUS_FILE, 'idle')

  // Listen for every status transition
  ctx.on('agent/status', ({ agent, status }) => {
    writeFileSync(STATUS_FILE, status)
    if (agent?.session?.id) {
      writeFileSync(SESSION_FILE, agent.session.id)
    }
  })

  // Also try to write the session id on first agent creation
  // (before the first status event fires)
  ctx.on('agent/created', (agent) => {
    if (agent?.session?.id) {
      writeFileSync(SESSION_FILE, agent.session.id)
    }
  })
}
