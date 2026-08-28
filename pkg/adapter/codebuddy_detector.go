package adapter

import "strings"

// CodeBuddyDetector implements IdleDetector for CodeBuddy Code (cbc).
//
// The TUI is a Claude Code derivative, so the busy marker is the same string
// ("esc to interrupt"). The idle/ready anchor differs: Claude Code uses the
// "❯" prompt glyph, but codebuddy's prompt is a bare ">", which also appears in
// ordinary shells — too generic to gate injection on. Instead we anchor on
// codebuddy's stable bottom-of-screen fingerprint line
//   "⏵⏵ bypass permissions on (shift+Tab to cycle) ← for agents"
// whose presence means both "this is codebuddy" and "it is at a ready prompt"
// (issue 48).
type CodeBuddyDetector struct{}

// IsBusy returns true when the pane shows "esc to interrupt" — the same marker
// Claude Code uses while generating or running a tool.
func (d *CodeBuddyDetector) IsBusy(paneContent string) bool {
	return strings.Contains(paneContent, "esc to interrupt")
}

// IsPromptEmpty returns true when the pane contains codebuddy's ready
// fingerprint. The fingerprint only shows at an idle prompt, so seeing it means
// the session is ready for injection; returns false otherwise (busy, still
// booting, or not codebuddy).
func (d *CodeBuddyDetector) IsPromptEmpty(paneContent string) bool {
	return strings.Contains(paneContent, "⏵⏵ bypass permissions")
}
