package tmux

import (
	"fmt"
	"strings"
)

// clientFormat expands format for the client on tty: its session, current
// window and active pane. It reads list-clients because display-message -c
// only picks where a message goes; tmux 3.8 expands its format against some
// other session.
func (c Client) clientFormat(tty, format string) (string, error) {
	out, err := c.run("list-clients", "-F", "#{client_tty}|"+format)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		if t, v, ok := strings.Cut(line, "|"); ok && t == tty {
			return v, nil
		}
	}
	return "", fmt.Errorf("no tmux client on %q", tty)
}
