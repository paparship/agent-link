package adapter

import (
	"os"
	"strings"
)

// DshTuiDetector implements IdleDetector for dsh TUI (dsh --profile tui).
//
// Unlike Claude Code (which requires tmux pane content scraping), dsh is
// open-source and exposes its agent status through a bridge plugin
// (dsh-agentlink-bridge) that writes the current status to
// /tmp/dsh-agent-status.
//
// IsBusy ignores the paneContent parameter and reads the status file instead.
// IsPromptEmpty returns true because injection via tmux send-keys works
// regardless of the current prompt state in the dsh TUI.
type DshTuiDetector struct{}

// IsBusy reads /tmp/dsh-agent-status to determine if the agent is running.
// Returns true when the file contains "running", false for "idle" or any
// read error (treating a missing file as idle).
func (d *DshTuiDetector) IsBusy(paneContent string) bool {
	data, err := os.ReadFile("/tmp/dsh-agent-status")
	if err != nil {
		return false // missing file → assume idle
	}
	return strings.TrimSpace(string(data)) == "running"
}

// IsPromptEmpty always returns true. The dsh TUI accepts input via tmux
// send-keys regardless of the current prompt state, so we don't need to
// check for an empty prompt like Claude Code does.
func (d *DshTuiDetector) IsPromptEmpty(paneContent string) bool {
	return true
}