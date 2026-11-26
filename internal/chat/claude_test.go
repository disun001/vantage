package chat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAlive(t *testing.T) {
	for cmd, want := range map[string]bool{"claude": true, "2.1.332": true, "node": false, "zsh": false, "ssh": false, "": false} {
		if got := Alive("claude", cmd); got != want {
			t.Errorf("Alive(claude, %q) = %v", cmd, got)
		}
	}
	if Alive("other", "claude") {
		t.Error("unknown provider is never alive")
	}
}

func TestClaudeEvent(t *testing.T) {
	tests := []struct {
		ev    string
		state State
		gone  bool
		ok    bool
	}{
		{"SessionStart", Idle, false, true},
		{"UserPromptSubmit", Working, false, true},
		{"PostToolUse", Working, false, true},
		{"Notification", Waiting, false, true},
		{"Stop", Finished, false, true},
		{"StopFailure", Error, false, true},
		{"SessionEnd", Idle, true, true},
		{"PreToolUse", Idle, false, false},
		{"", Idle, false, false},
	}
	for _, tt := range tests {
		s, gone, ok := ClaudeEvent(tt.ev)
		if ok != tt.ok || (ok && (s != tt.state || gone != tt.gone)) {
			t.Errorf("ClaudeEvent(%q) = %v %v %v", tt.ev, s, gone, ok)
		}
	}
}

const mine = "/opt/bin/vantage"

func hooksOf(t *testing.T, b []byte) map[string][]struct {
	Matcher string `json:"matcher"`
	Hooks   []struct {
		Command string `json:"command"`
	} `json:"hooks"`
} {
	t.Helper()
	var s struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s.Hooks
}

func TestInstallKeepsExistingAndIsIdempotent(t *testing.T) {
	in := []byte(`{"model":"sonnet","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo hi"}]}]}}`)
	once, err := InstallClaudeHooks(in, mine)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := InstallClaudeHooks(once, mine)
	if err != nil {
		t.Fatal(err)
	}
	if string(once) != string(twice) {
		t.Fatalf("not idempotent:\n%s\n%s", once, twice)
	}
	var top map[string]any
	_ = json.Unmarshal(once, &top)
	if top["model"] != "sonnet" {
		t.Error("lost an unrelated key")
	}
	h := hooksOf(t, once)
	if len(h["Stop"]) != 2 || h["Stop"][0].Hooks[0].Command != "echo hi" {
		t.Fatalf("Stop = %+v", h["Stop"])
	}
	if got := h["Stop"][1].Hooks[0].Command; got != "'"+mine+"' hook claude Stop" {
		t.Errorf("command = %q", got)
	}
	for _, ev := range []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "Notification", "StopFailure", "SessionEnd"} {
		if len(h[ev]) == 0 {
			t.Errorf("missing %s", ev)
		}
	}
	if len(h["Notification"]) != 2 {
		t.Errorf("Notification should have 2 matcher entries: %+v", h["Notification"])
	}
}

func TestInstallOnEmptyAndBadInput(t *testing.T) {
	if _, err := InstallClaudeHooks(nil, mine); err != nil {
		t.Errorf("empty settings: %v", err)
	}
	if _, err := InstallClaudeHooks([]byte(`{"hooks":`), mine); err == nil {
		t.Error("accepted broken JSON")
	}
	if _, err := InstallClaudeHooks([]byte(`{}`), "/bad path; rm"); err == nil {
		t.Error("accepted an unsafe executable path")
	}
	if _, err := InstallClaudeHooks([]byte(`{"hooks":[]}`), mine); err == nil {
		t.Error("accepted hooks of the wrong type")
	}
}

func TestInstallQuotesAPathWithSpaces(t *testing.T) {
	exe := "/Users/x/My Tools/vantage"
	out, err := InstallClaudeHooks(nil, exe)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "'"+exe+"' hook claude Stop") {
		t.Fatalf("path not quoted: %s", out)
	}
	back, err := UninstallClaudeHooks(out)
	if err != nil || strings.Contains(string(back), "vantage") {
		t.Fatalf("uninstall with spaces: %s %v", back, err)
	}
	for _, bad := range []string{"/a'b/vantage", "/a$b/vantage", "/a\\b/vantage", "rel/vantage"} {
		if _, err := InstallClaudeHooks(nil, bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestUninstallRemovesOnlyOurs(t *testing.T) {
	in := []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo hi"}]}]}}`)
	inst, _ := InstallClaudeHooks(in, mine)
	out, err := UninstallClaudeHooks(inst)
	if err != nil {
		t.Fatal(err)
	}
	h := hooksOf(t, out)
	if len(h) != 1 || len(h["Stop"]) != 1 || h["Stop"][0].Hooks[0].Command != "echo hi" {
		t.Fatalf("after uninstall: %s", out)
	}
	if strings.Contains(string(out), "vantage") {
		t.Error("our hook remains")
	}
}
