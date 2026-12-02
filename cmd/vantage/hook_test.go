package main

import (
	"testing"

	"github.com/disun001/vantage/internal/chat"
)

func TestHookSetsAndClearsPaneStatus(t *testing.T) {
	c, pane := renameClient(t)
	steps := []struct{ event, want string }{
		{"UserPromptSubmit", "claude:working"},
		{"Notification", "claude:waiting"},
		{"Stop", "claude:finished"},
		{"SessionEnd", ""},
	}
	for _, s := range steps {
		if err := runHookOn(c, pane, "claude", s.event); err != nil {
			t.Fatalf("%s: %v", s.event, err)
		}
		refs, _ := c.ListAllPanes()
		if refs[0].Chat != s.want {
			t.Errorf("after %s: chat = %q, want %q", s.event, refs[0].Chat, s.want)
		}
	}
}

func TestHookIgnoresUnknownAndOutsideTmux(t *testing.T) {
	c, pane := renameClient(t)
	if err := runHookOn(c, pane, "claude", "PreToolUse"); err != nil {
		t.Errorf("unknown event: %v", err)
	}
	if err := runHookOn(c, "", "claude", "Stop"); err != nil {
		t.Errorf("no pane must be a no-op: %v", err)
	}
	if err := runHookOn(c, pane, "nope", "Stop"); err != nil {
		t.Errorf("an unknown provider must stay silent: %v", err)
	}
	refs, _ := c.ListAllPanes()
	if refs[0].Chat != "" {
		t.Errorf("an ignored event set %q", refs[0].Chat)
	}
}

// Every state chat can produce must pass tmux's own check of the stored
// value, so the two copies of the format cannot drift apart.
func TestEveryStateIsAcceptedByTmux(t *testing.T) {
	c, pane := renameClient(t)
	for s := chat.Idle; s <= chat.Error; s++ {
		v := chat.Status{Provider: chat.Provider, State: s}.String()
		if err := c.SetChat(pane, v); err != nil {
			t.Errorf("SetChat(%q): %v", v, err)
		}
	}
}
