package adapter

import (
	"os"
	"strings"
)

// DshTuiDetector implements IdleDetector for dsh TUI (dsh --profile tui).
//
// Unlike Claude Code (which requires tmux pane content scraping), dsh is
// open-source and exposes its agent status through a bridge plugin
// (dsh-agentlink-bridge) that writes the current status to a per-session
// status file (see dshStatusPath). IsBusy reads that file and ignores the
// paneContent parameter; IsPromptEmpty returns true because injection via
// tmux send-keys works regardless of the current prompt state.
//
// The detector is SessionScoped: the poller calls UseSession so each session
// reads its own status file rather than a shared global one (issue 47).
type DshTuiDetector struct{ session string }

// UseSession scopes the status file this detector reads to a specific session.
func (d *DshTuiDetector) UseSession(session string) { d.session = session }

// IsBusy reads the per-session status file to determine if the agent is busy.
// Only an explicit "idle" counts as not-busy; "running", any unexpected value,
// AND a missing/unreadable file all count as busy. Treating a missing file as
// busy is deliberate (issue 47): during startup (before the bridge writes) or
// if the bridge is absent/crashed, we must NOT inject into a not-ready TUI —
// injection resumes only once a positive "idle" appears.
func (d *DshTuiDetector) IsBusy(paneContent string) bool {
	data, err := os.ReadFile(dshStatusPath(d.session))
	if err != nil {
		return true // no status yet / bridge down → not safe to inject
	}
	return strings.TrimSpace(string(data)) != "idle"
}

// IsPromptEmpty always returns true. The dsh TUI accepts input via tmux
// send-keys regardless of the current prompt state, so we don't need to
// check for an empty prompt like Claude Code does. (The "is it ready?" gate
// is carried entirely by IsBusy for dsh.)
func (d *DshTuiDetector) IsPromptEmpty(paneContent string) bool {
	return true
}
