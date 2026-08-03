package api

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleConfig = `server = "http://x:8080"
device = "dev1"
base_dir = "/tmp/agent_team"
agent = "claude"

[poll]
enabled = true
interval = 5

[sessions]
main = "id-main"
worker = "id-worker"
scene-gen = "id-scene"
`

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func sessionsOf(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return ReadTOMLSection(string(data), "sessions")
}

func TestRemoveSessionID(t *testing.T) {
	t.Run("removes one, preserves the rest and other fields", func(t *testing.T) {
		path := writeTempConfig(t, sampleConfig)
		if err := RemoveSessionID(path, "worker"); err != nil {
			t.Fatal(err)
		}
		s := sessionsOf(t, path)
		if _, ok := s["worker"]; ok {
			t.Error("worker should be gone")
		}
		if s["main"] != "id-main" || s["scene-gen"] != "id-scene" {
			t.Errorf("other sessions not preserved: %v", s)
		}
		// Non-session fields must survive.
		data, _ := os.ReadFile(path)
		if ReadTOML(string(data), "device") != "dev1" {
			t.Error("device field lost")
		}
		if !ReadTOMLBool(string(data), "poll.enabled", false) {
			t.Error("poll.enabled lost")
		}
	})

	t.Run("absent session is a no-op", func(t *testing.T) {
		path := writeTempConfig(t, sampleConfig)
		if err := RemoveSessionID(path, "ghost"); err != nil {
			t.Fatal(err)
		}
		if len(sessionsOf(t, path)) != 3 {
			t.Errorf("expected 3 sessions untouched, got %v", sessionsOf(t, path))
		}
	})

	t.Run("missing config file errors", func(t *testing.T) {
		if err := RemoveSessionID(filepath.Join(t.TempDir(), "nope.toml"), "x"); err == nil {
			t.Error("expected error for missing config")
		}
	})
}

func TestUpdateSessionID_roundtrip(t *testing.T) {
	path := writeTempConfig(t, sampleConfig)

	// Update existing.
	if err := UpdateSessionID(path, "main", "id-main-2"); err != nil {
		t.Fatal(err)
	}
	// Add new.
	if err := UpdateSessionID(path, "extra", "id-extra"); err != nil {
		t.Fatal(err)
	}
	s := sessionsOf(t, path)
	if s["main"] != "id-main-2" {
		t.Errorf("main not updated: %q", s["main"])
	}
	if s["extra"] != "id-extra" {
		t.Errorf("extra not added: %q", s["extra"])
	}
	if len(s) != 4 {
		t.Errorf("expected 4 sessions, got %d: %v", len(s), s)
	}
	// Other fields intact.
	data, _ := os.ReadFile(path)
	if ReadTOML(string(data), "server") != "http://x:8080" {
		t.Error("server field lost")
	}
}
