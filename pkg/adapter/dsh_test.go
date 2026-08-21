package adapter

import (
	"os"
	"testing"
)

func TestDshStatusPathScoping(t *testing.T) {
	if got := dshStatusPath("scene-gen"); got != "/tmp/dsh-agent-status-scene-gen" {
		t.Errorf("scoped status path = %q", got)
	}
	if got := dshSessionPath("scene-gen"); got != "/tmp/dsh-agent-status-scene-gen.session" {
		t.Errorf("scoped session path = %q", got)
	}
	// Empty session falls back to the unsuffixed legacy path.
	if got := dshStatusPath(""); got != "/tmp/dsh-agent-status" {
		t.Errorf("fallback status path = %q", got)
	}
}

func TestDshDetectorIsBusy(t *testing.T) {
	d := &DshTuiDetector{}
	d.UseSession("busytest")
	path := dshStatusPath("busytest")
	t.Cleanup(func() { os.Remove(path) })

	// Missing file → busy (not safe to inject during startup / bridge down).
	os.Remove(path)
	if !d.IsBusy("") {
		t.Error("missing status file should read as busy")
	}

	// Only explicit "idle" is not-busy.
	cases := map[string]bool{"idle": false, "idle\n": false, "running": true, "": true, "weird": true}
	for content, wantBusy := range cases {
		os.WriteFile(path, []byte(content), 0644)
		if got := d.IsBusy(""); got != wantBusy {
			t.Errorf("status %q: IsBusy=%v want %v", content, got, wantBusy)
		}
	}

	// Two sessions read independent files.
	d2 := &DshTuiDetector{}
	d2.UseSession("othertest")
	other := dshStatusPath("othertest")
	t.Cleanup(func() { os.Remove(other) })
	os.WriteFile(path, []byte("running"), 0644)
	os.WriteFile(other, []byte("idle"), 0644)
	if !d.IsBusy("") || d2.IsBusy("") {
		t.Error("sessions must read independent status files")
	}
}

func TestDshLauncherSessionState(t *testing.T) {
	l := &DshTuiLauncher{}
	l.UseSession("idtest")
	sessPath := dshSessionPath("idtest")
	statPath := dshStatusPath("idtest")
	t.Cleanup(func() { os.Remove(sessPath); os.Remove(statPath) })

	// PostLaunchSessionID reads the per-session file; missing → "".
	os.Remove(sessPath)
	if id := l.PostLaunchSessionID(); id != "" {
		t.Errorf("missing session file should give empty id, got %q", id)
	}
	os.WriteFile(sessPath, []byte("session-abc\n"), 0644)
	if id := l.PostLaunchSessionID(); id != "session-abc" {
		t.Errorf("PostLaunchSessionID = %q", id)
	}

	// ResetSessionState removes both files.
	os.WriteFile(statPath, []byte("idle"), 0644)
	l.ResetSessionState()
	if _, err := os.Stat(sessPath); !os.IsNotExist(err) {
		t.Error("ResetSessionState should remove the .session file")
	}
	if _, err := os.Stat(statPath); !os.IsNotExist(err) {
		t.Error("ResetSessionState should remove the status file")
	}
}

func TestDshLauncherArgs(t *testing.T) {
	l := &DshTuiLauncher{}
	// NewSessionArgs ignores the caller id (dsh has no --session-id).
	if args := l.NewSessionArgs("ignored-uuid"); len(args) != 2 || args[0] != "--profile" || args[1] != "tui" {
		t.Errorf("NewSessionArgs = %v", args)
	}
	// ResumeArgs: empty → --continue; non-empty → --resume <id>.
	if args := l.ResumeArgs(""); args[len(args)-1] != "--continue" {
		t.Errorf("ResumeArgs(\"\") = %v", args)
	}
	if args := l.ResumeArgs("session-xyz"); args[len(args)-2] != "--resume" || args[len(args)-1] != "session-xyz" {
		t.Errorf("ResumeArgs(id) = %v", args)
	}
}

// DshTuiLauncher and DshTuiDetector must satisfy SessionScoped (issue 47).
var _ SessionScoped = (*DshTuiLauncher)(nil)
var _ SessionScoped = (*DshTuiDetector)(nil)
