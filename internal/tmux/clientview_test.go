package tmux

import (
	"io"
	"testing"
	"time"

	"github.com/creack/pty"
)

// attach runs a real client on session and returns its tty.
func attach(t *testing.T, c Client, session string) string {
	t.Helper()
	cmd := c.AttachCmd(session)
	f, err := pty.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = io.Copy(io.Discard, f) }()
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = f.Close(); _ = cmd.Wait() })
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
		if tty, err := c.ClientTTY(cmd.Process.Pid); err == nil {
			return tty
		}
	}
	t.Fatal("client never registered")
	return ""
}

// A session made after the client attached must not be taken for the one the
// client shows.
func TestClientQueriesFollowTheClientsSession(t *testing.T) {
	c := testClient(t)
	want, err := c.NewSession("alpha", "w", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tty := attach(t, c, "alpha")
	if _, err := c.NewSession("beta", "w", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if s, err := c.ClientSession(tty); err != nil || s != "alpha" {
		t.Errorf("ClientSession = %q, %v, want alpha", s, err)
	}
	if id, _, err := c.ActivePane(tty); err != nil || id != want {
		t.Errorf("ActivePane = %q, %v, want %q", id, err, want)
	}
	if _, err := c.ClientSession("/dev/none"); err == nil {
		t.Error("want an error for an unknown client")
	}
}
