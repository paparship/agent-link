package adapter

import "testing"

func contains(s []string, want string) bool {
	for _, v := range s {
		if v == want {
			return true
		}
	}
	return false
}

func TestCodeBuddyLauncherArgs(t *testing.T) {
	l := &CodeBuddyLauncher{}

	name, args := l.Command()
	if name != "codebuddy" || len(args) != 1 || args[0] != "--dangerously-skip-permissions" {
		t.Fatalf("Command = %q %v", name, args)
	}

	// NewSessionArgs ignores the caller id (no --session-id) — issue 48.
	if a := l.NewSessionArgs("ignored-uuid"); len(a) != 1 || a[0] != "--dangerously-skip-permissions" {
		t.Errorf("NewSessionArgs should ignore id, got %v", a)
	}

	// ResumeArgs: empty → contains --continue; non-empty → --resume <id>.
	if a := l.ResumeArgs(""); !contains(a, "--continue") {
		t.Errorf("ResumeArgs(\"\") = %v", a)
	}
	if a := l.ResumeArgs("sid-1"); !contains(a, "--resume") || !contains(a, "sid-1") {
		t.Errorf("ResumeArgs(id) = %v", a)
	}
}

func TestCodeBuddyLauncherFlags(t *testing.T) {
	l := &CodeBuddyLauncher{}
	// Root env is the codebuddy-specific sandbox var (not IS_SANDBOX).
	env := l.RootEnv()
	if len(env) != 1 || env[0] != "CODEBUDDY_IS_SANDBOX=1" {
		t.Errorf("RootEnv = %v", env)
	}
}

func TestCodeBuddyDetector(t *testing.T) {
	d := &CodeBuddyDetector{}

	// Busy marker is the same string Claude Code uses.
	if !d.IsBusy("foo\nesc to interrupt\nbar") {
		t.Error("IsBusy should be true on 'esc to interrupt'")
	}
	if d.IsBusy("just idle here") {
		t.Error("IsBusy should be false without the marker")
	}

	// Ready anchor: codebuddy's bottom fingerprint line.
	ready := "⏵⏵ bypass permissions on (shift+Tab to cycle) ← for agents"
	if !d.IsPromptEmpty(ready) {
		t.Error("IsPromptEmpty should be true on the codebuddy fingerprint")
	}
	// A bare ">" alone must NOT count as ready (ordinary shell also has ">").
	if d.IsPromptEmpty("some output\n> ") {
		t.Error("bare '>' must not be treated as a codebuddy-ready prompt")
	}
	// Busy panes are not ready even if the fingerprint were somehow present.
	if d.IsPromptEmpty("esc to interrupt") {
		t.Error("busy pane must not be ready")
	}
}

// Interface satisfaction guards.
var _ AgentLauncher = (*CodeBuddyLauncher)(nil)
var _ IdleDetector = (*CodeBuddyDetector)(nil)
