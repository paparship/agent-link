package adapter

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// dshStatusPath / dshSessionPath return the per-session files the bridge
// plugin writes to. Keyed by agentlink session so multiple dsh sessions on one
// device don't clobber each other (issue 47). The bridge derives the same
// paths from the AGENTLINK_SESSION env var the launcher injects. An empty
// session falls back to the unsuffixed legacy path.
func dshStatusPath(session string) string {
	if session == "" {
		return "/tmp/dsh-agent-status"
	}
	return "/tmp/dsh-agent-status-" + session
}

func dshSessionPath(session string) string {
	return dshStatusPath(session) + ".session"
}

// DshTuiLauncher implements AgentLauncher for DeepSeek Harness TUI (dsh --profile tui).
//
// It launches dsh in a tmux session with the TUI profile. Session management
// uses --resume/--continue for existing sessions, and relies on the bridge
// plugin (dsh-agentlink-bridge) to expose the real session id after launch
// since dsh does not support --session-id. It is SessionScoped so its state
// files are keyed per session (issue 47).
type DshTuiLauncher struct{ session string }

// UseSession scopes this launcher's state files to a specific session.
func (l *DshTuiLauncher) UseSession(session string) { l.session = session }

// ResetSessionState removes this session's stale status files before a launch,
// so PostLaunchSessionID reads only the id THIS launch's bridge writes, not a
// leftover from a previous run (issue 47). Best-effort.
func (l *DshTuiLauncher) ResetSessionState() {
	os.Remove(dshStatusPath(l.session))
	os.Remove(dshSessionPath(l.session))
}

func (l *DshTuiLauncher) Command() (name string, args []string) {
	return "dsh", []string{"--profile", "tui"}
}

// ResumeArgs returns args for resuming a prior dsh session.
// An empty sessionID triggers the --continue fallback for configs
// created before session_id recording.
func (l *DshTuiLauncher) ResumeArgs(sessionID string) []string {
	if sessionID == "" {
		return []string{"--profile", "tui", "--continue"}
	}
	return []string{"--profile", "tui", "--resume", sessionID}
}

// NewSessionArgs starts a fresh dsh session.
// dsh does not support --session-id, so the sessionID is ignored.
// The real session id is recorded post-launch via PostLaunchSessionID.
func (l *DshTuiLauncher) NewSessionArgs(sessionID string) []string {
	return []string{"--profile", "tui"}
}

// PostLaunchSessionID reads the real session id the bridge plugin wrote for
// this session. Returns empty string if not yet available (caller polls).
func (l *DshTuiLauncher) PostLaunchSessionID() string {
	data, err := os.ReadFile(dshSessionPath(l.session))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// RootEnv returns nil since dsh does not need special root environment.
func (l *DshTuiLauncher) RootEnv() []string {
	return nil
}

func (l *DshTuiLauncher) CheckPrereqs() error {
	var missing []string
	for _, cmd := range []string{"tmux", "dsh"} {
		if _, err := exec.LookPath(cmd); err != nil {
			missing = append(missing, cmd)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("require %s to be installed", strings.Join(missing, " and "))
	}
	return nil
}

func (l *DshTuiLauncher) InitTemplate(session string, device string) string {
	return fmt.Sprintf(
		"You are agentlink device **%s**, session **%s** on the team network.\n"+
			"When involving agent collaboration network, run `agentlink whoami` first.\n",
		device, session,
	)
}