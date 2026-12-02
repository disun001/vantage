package tmux

import (
	"fmt"
	"regexp"
	"strings"
)

// ChatOption is the pane option that holds the status of a chat running in
// the pane, as "<provider>:<state>" (package chat owns the format).
const ChatOption = "@vantage_chat"

// chatValueRe is as strict as chat.Parse accepts: the value reaches tmux as
// one argument, but a tight check keeps junk out of the option. The tmux
// package imports nothing from this repo, so it cannot call chat.Parse.
var chatValueRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}:(idle|working|finished|waiting|error)$`)

// SetChat records the chat status of a pane.
func (c Client) SetChat(pane, value string) error {
	if !paneIDRe.MatchString(pane) {
		return fmt.Errorf("invalid pane id %q", pane)
	}
	if !chatValueRe.MatchString(value) {
		return fmt.Errorf("invalid chat status %q", value)
	}
	_, err := c.run("set-option", "-p", "-t", pane, ChatOption, value)
	return err
}

// ClearChat removes the pane's chat status. A pane that is gone is fine.
func (c Client) ClearChat(pane string) error {
	if !paneIDRe.MatchString(pane) {
		return fmt.Errorf("invalid pane id %q", pane)
	}
	out, err := c.run("set-option", "-p", "-u", "-t", pane, ChatOption)
	if err != nil && strings.Contains(out, "can't find pane") {
		return nil
	}
	return err
}
