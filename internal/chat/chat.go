// Package chat models the status of AI chat sessions running in tmux panes.
// It owns the states, their order of urgency and the pane option value format.
// It knows nothing about tmux or any one tool: adapters (claude.go) map a
// tool's events to states.
package chat

import (
	"regexp"
	"sort"
	"strings"
)

// State is what one chat is doing. The order is the order of urgency, most
// urgent last, so a larger value wins when states are summarized.
type State int

// The states a chat can be in.
const (
	Idle     State = iota // resting, or a finished turn that was seen
	Working               // a turn is running
	Finished              // a turn ended and nobody has looked yet
	Waiting               // blocked on the user (permission, question)
	Error                 // the turn failed
)

var names = [...]string{"idle", "working", "finished", "waiting", "error"}

func (s State) String() string {
	if s < 0 || int(s) >= len(names) {
		return "idle"
	}
	return names[s]
}

// Seen is the state once the user has looked at the chat: a finished turn
// becomes idle, everything else stays.
func (s State) Seen() State {
	if s == Finished {
		return Idle
	}
	return s
}

// Status is one pane's chat: which tool and what state.
type Status struct {
	Provider string
	State    State
}

// providerRe keeps the stored value one safe token: it reaches a tmux option.
var providerRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// ValidProvider reports whether name is usable as a provider.
func ValidProvider(name string) bool { return providerRe.MatchString(name) }

// String is the pane option value, "<provider>:<state>".
func (s Status) String() string { return s.Provider + ":" + s.State.String() }

// Parse reads a pane option value. Anything malformed is not a status.
func Parse(v string) (Status, bool) {
	p, st, ok := strings.Cut(v, ":")
	if !ok || !ValidProvider(p) {
		return Status{}, false
	}
	for i, n := range names {
		if n == st {
			return Status{Provider: p, State: State(i)}, true
		}
	}
	return Status{}, false
}

// WorstFirst returns the states ordered most urgent first. The input is left
// alone.
func WorstFirst(in []State) []State {
	out := append([]State(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return out[i] > out[j] })
	return out
}

// Alive reports whether the pane's foreground command still looks like the
// provider's tool, so a status left behind by a killed chat is ignored. Claude
// Code shows up as "claude", "node" or its version number, depending on how it
// was installed.
func Alive(provider, command string) bool {
	if provider != Provider {
		return false
	}
	return command == "claude" || command == "node" || versionRe.MatchString(command)
}

var versionRe = regexp.MustCompile(`^\d+\.\d+\.\d+`)
