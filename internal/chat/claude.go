package chat

import "regexp"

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
