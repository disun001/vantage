package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Provider names the Claude Code adapter.
const Provider = "claude"

// Alive reports whether the pane's foreground command still looks like the
// provider's tool, so a status left behind by a killed chat is ignored. Claude
// Code shows up as "claude" or as its version number, depending on how it was
// installed.
func Alive(provider, command string) bool {
	if provider != Provider {
		return false
	}
	return command == "claude" || versionRe.MatchString(command)
}

var versionRe = regexp.MustCompile(`^\d+\.\d+\.\d+`)

// ClaudeEvent maps a Claude Code hook event to a state. gone is true when
// the chat is over and its pane status should be removed. ok is false for
// events vantage does not use.
func ClaudeEvent(name string) (s State, gone, ok bool) {
	switch name {
	case "SessionStart":
		return Idle, false, true
	case "UserPromptSubmit", "PostToolUse": // PostToolUse ends a "waiting" once a prompt is answered
		return Working, false, true
	case "Notification":
		return Waiting, false, true
	case "Stop":
		return Finished, false, true
	case "StopFailure":
		return Error, false, true
	case "SessionEnd":
		return Idle, true, true
	}
	return Idle, false, false
}

// hookSpec is one settings entry vantage installs. Notification is limited to
// the two matchers that need the user: the idle reminder is not "waiting".
type hookSpec struct{ event, matcher string }

var claudeHooks = []hookSpec{
	{"SessionStart", ""},
	{"UserPromptSubmit", ""},
	{"PostToolUse", ""},
	{"Notification", "permission_prompt"},
	{"Notification", "elicitation_dialog"},
	{"Stop", ""},
	{"StopFailure", ""},
	{"SessionEnd", ""},
}

// exeRe limits the executable path to characters that are safe inside single
// quotes: the hook command is run by a shell. Spaces are fine, quotes, `$` and
// backslashes are not.
var exeRe = regexp.MustCompile(`^/[A-Za-z0-9._/+@ -]+$`)

// hookCommand quotes the path so a space in it survives the shell.
func hookCommand(exe, event string) string { return "'" + exe + "' hook claude " + event }

var oursRe = regexp.MustCompile(`^'([^']+)' hook claude [A-Za-z]+$`)

// isOurs recognises a hook command vantage installed, whatever its path.
func isOurs(cmd string) bool {
	m := oursRe.FindStringSubmatch(cmd)
	return m != nil && filepath.Base(m[1]) == "vantage"
}

// InstallClaudeHooks adds vantage's hooks to Claude Code settings JSON and
// returns the new document. Other settings and other hooks are kept, and
// installing twice changes nothing. exe is the absolute path of vantage.
func InstallClaudeHooks(settings []byte, exe string) ([]byte, error) {
	if !exeRe.MatchString(exe) {
		return nil, fmt.Errorf("executable path %q is not safe to put in a hook", exe)
	}
	top, hooks, err := splitSettings(settings)
	if err != nil {
		return nil, err
	}
	for _, h := range claudeHooks {
		entries, err := entriesOf(hooks, h.event)
		if err != nil {
			return nil, err
		}
		cmd := hookCommand(exe, h.event)
		found := false
		for _, e := range entries {
			if m, _ := e["matcher"].(string); m == h.matcher && entryHas(e, cmd) {
				found = true
			}
		}
		if !found {
			entries = append(entries, newEntry(h.matcher, cmd))
		}
		hooks[h.event] = asList(entries)
	}
	top["hooks"] = hooks
	return marshalSettings(top)
}

// UninstallClaudeHooks removes the hooks InstallClaudeHooks added.
func UninstallClaudeHooks(settings []byte) ([]byte, error) {
	top, hooks, err := splitSettings(settings)
	if err != nil {
		return nil, err
	}
	for ev := range hooks {
		entries, err := entriesOf(hooks, ev)
		if err != nil {
			return nil, err
		}
		var keep []map[string]any
		for _, e := range entries {
			if !entryAllOurs(e) {
				keep = append(keep, e)
			}
		}
		if len(keep) == 0 {
			delete(hooks, ev)
		} else {
			hooks[ev] = asList(keep)
		}
	}
	if len(hooks) == 0 {
		delete(top, "hooks")
	} else {
		top["hooks"] = hooks
	}
	return marshalSettings(top)
}

func splitSettings(b []byte) (top, hooks map[string]any, err error) {
	top = map[string]any{}
	if len(strings.TrimSpace(string(b))) > 0 {
		if err := json.Unmarshal(b, &top); err != nil {
			return nil, nil, fmt.Errorf("settings are not valid JSON: %w", err)
		}
	}
	hooks = map[string]any{}
	if v, ok := top["hooks"]; ok {
		if hooks, ok = v.(map[string]any); !ok {
			return nil, nil, errors.New(`settings "hooks" is not an object`)
		}
	}
	return top, hooks, nil
}

func entriesOf(hooks map[string]any, event string) ([]map[string]any, error) {
	v, ok := hooks[event]
	if !ok {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("settings hooks.%s is not a list", event)
	}
	out := make([]map[string]any, 0, len(list))
	for _, x := range list {
		m, ok := x.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("settings hooks.%s has an entry that is not an object", event)
		}
		out = append(out, m)
	}
	return out, nil
}

func commandsOf(e map[string]any) []string {
	var cmds []string
	list, _ := e["hooks"].([]any)
	for _, x := range list {
		if m, ok := x.(map[string]any); ok {
			if c, ok := m["command"].(string); ok {
				cmds = append(cmds, c)
			}
		}
	}
	return cmds
}

func entryHas(e map[string]any, cmd string) bool {
	for _, c := range commandsOf(e) {
		if c == cmd {
			return true
		}
	}
	return false
}

// entryAllOurs is true when the entry holds hooks and every one is ours, so
// removing the entry loses nothing of the user's.
func entryAllOurs(e map[string]any) bool {
	cmds := commandsOf(e)
	list, _ := e["hooks"].([]any)
	if len(cmds) == 0 || len(cmds) != len(list) {
		return false
	}
	for _, c := range cmds {
		if !isOurs(c) {
			return false
		}
	}
	return true
}

func newEntry(matcher, cmd string) map[string]any {
	e := map[string]any{"hooks": []any{map[string]any{"type": "command", "command": cmd}}}
	if matcher != "" {
		e["matcher"] = matcher
	}
	return e
}

func marshalSettings(top map[string]any) ([]byte, error) {
	b, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// asList converts entries back to the []any shape encoding/json produces, so
// the hooks map reads the same before and after an edit.
func asList(entries []map[string]any) []any {
	out := make([]any, len(entries))
	for i, e := range entries {
		out[i] = e
	}
	return out
}
