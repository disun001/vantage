package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func chatClient(t *testing.T) Client {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	c := Client{Socket: fmt.Sprintf("vantage-test-%d-%d", os.Getpid(), time.Now().UnixNano())}
	t.Cleanup(func() { _ = c.KillServer() })
	return c
}

func TestSetChatShowsInPaneList(t *testing.T) {
	c := chatClient(t)
	pane, err := c.NewSession("s", "w", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SetChat(pane, "claude:waiting"); err != nil {
		t.Fatal(err)
	}
	refs, err := c.ListAllPanes()
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || refs[0].Chat != "claude:waiting" || refs[0].Command == "" {
		t.Fatalf("refs = %+v", refs)
	}
	if err := c.ClearChat(pane); err != nil {
		t.Fatal(err)
	}
	refs, _ = c.ListAllPanes()
	if refs[0].Chat != "" {
		t.Errorf("chat not cleared: %+v", refs[0])
	}
}

func TestSetChatRejectsBadInput(t *testing.T) {
	c := Client{Socket: "never-used"}
	for _, tt := range [][2]string{{"x", "claude:idle"}, {"%1", "claude:bogus"}, {"%1", "a b:idle"}, {"%1", ""}} {
		if err := c.SetChat(tt[0], tt[1]); err == nil {
			t.Errorf("SetChat(%q, %q) accepted", tt[0], tt[1])
		}
	}
}
