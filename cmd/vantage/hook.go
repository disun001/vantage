package main

import (
	"fmt"
	"io"
	"os"

	"github.com/disun001/vantage/internal/chat"
	"github.com/disun001/vantage/internal/tmux"
)

var hookCmd = command{
	name:    "hook",
	usage:   "hook claude <event>",
	summary: "record a chat tool's event on its pane (called by the tool's hooks, not by hand)",
	run:     runHook,
}

// runHook is called by Claude Code on every hook event, so it must be quick
// and quiet: outside tmux it does nothing, and it never reads the payload.
func runHook(args []string, _ io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: hook <provider> <event>")
	}
	pane := os.Getenv("TMUX_PANE")
	if !paneRe.MatchString(pane) {
		return nil // not in tmux: nothing to mark
	}
	return runHookOn(tmux.Client{Socket: os.Getenv("VANTAGE_SOCKET")}, pane, args[0], args[1])
}

// runHookOn applies one event to a pane. An unknown event is ignored so a
// newer hook list never breaks an older vantage.
func runHookOn(c tmux.Client, pane, provider, event string) error {
	if provider != chat.Provider {
		return fmt.Errorf("unknown chat provider %q", provider)
	}
	if pane == "" {
		return nil
	}
	state, gone, ok := chat.ClaudeEvent(event)
	if !ok {
		return nil
	}
	if gone {
		return c.ClearChat(pane)
	}
	return c.SetChat(pane, chat.Status{Provider: provider, State: state}.String())
}
