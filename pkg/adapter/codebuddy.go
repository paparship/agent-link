package adapter

import (
	"fmt"
	"os/exec"
	"strings"
)

// CodeBuddyLauncher implements AgentLauncher for CodeBuddy Code (cbc), the
// Tencent Claude Code derivative. Its TUI and CLI flags are near-identical to
// Claude Code — same --dangerously-skip-permissions, same --continue/--resume,
// same "esc to interrupt" busy marker — so most logic mirrors claude.go. The two
// differences: the binary is "codebuddy" (not "claude"); it has no --session-id
// flag, so agentlink does not record a session id and relies entirely on
// --continue (issue 48, decision A-ii).
type CodeBuddyLauncher struct{}

// ignoresCallerSessionID signals that codebuddy has no --session-id flag:
// NewSessionArgs ignores the caller's id, so agentlink records "" and relies
// on --continue (issue 48).
func (l *CodeBuddyLauncher) ignoresCallerSessionID() {}

func (l *CodeBuddyLauncher) Command() (name string, args []string) {
	return "codebuddy", []string{"--dangerously-skip-permissions"}
}

// ResumeArgs mirrors Claude Code: empty → --continue, non-empty → --resume <id>.
func (l *CodeBuddyLauncher) ResumeArgs(sessionID string) []string {
	if sessionID == "" {
		return []string{"--continue", "--dangerously-skip-permissions"}
	}
	return []string{"--resume", sessionID, "--dangerously-skip-permissions"}
}

// NewSessionArgs ignores sessionID: codebuddy has no --session-id flag. The
// caller records "" and restart uses ResumeArgs("") → --continue, picking the
// most recent conversation in the session's working directory (issue 48).
func (l *CodeBuddyLauncher) NewSessionArgs(sessionID string) []string {
	return []string{"--dangerously-skip-permissions"}
}

// RootEnv returns CODEBUDDY_IS_SANDBOX=1, the codebuddy analogue of Claude
// Code's IS_SANDBOX=1: required before --dangerously-skip-permissions is
// honored while running as root. Applied only when the launch is root.
func (l *CodeBuddyLauncher) RootEnv() []string {
	return []string{"CODEBUDDY_IS_SANDBOX=1"}
}

func (l *CodeBuddyLauncher) CheckPrereqs() error {
	var missing []string
	for _, cmd := range []string{"tmux", "codebuddy"} {
		if _, err := exec.LookPath(cmd); err != nil {
			missing = append(missing, cmd)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("require %s to be installed", strings.Join(missing, " and "))
	}
	return nil
}

func (l *CodeBuddyLauncher) InitTemplate(session string, device string) string {
	return fmt.Sprintf(
		"You are agentlink device **%s**, session **%s** on the team network.\n"+
			"When involving agent collaboration network, run `agentlink whoami` first.\n",
		device, session,
	)
}
