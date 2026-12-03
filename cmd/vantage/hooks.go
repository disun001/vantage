package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/disun001/vantage/internal/chat"
)

var hooksCmd = command{
	name:    "hooks",
	usage:   "hooks install|uninstall",
	summary: "add or remove vantage's hooks in Claude Code settings (shows chat status in the sidebar)",
	run:     runHooks,
}

func runHooks(args []string, out io.Writer) error {
	if len(args) != 1 || (args[0] != "install" && args[0] != "uninstall") {
		return errors.New("usage: hooks install|uninstall")
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find vantage executable: %w", err)
	}
	if exe, err = hookExe(os.Args[0], exe); err != nil {
		return err
	}
	path, err := claudeSettingsPath()
	if err != nil {
		return err
	}
	if err := chat.EditClaudeSettings(path, exe, args[0] == "uninstall"); err != nil {
		return err
	}
	fmt.Fprintf(out, "%sed hooks in %s\n", args[0], path)
	return nil
}

// hookExe is the path the hooks run. It prefers the path vantage was invoked
// by, because a package manager's link (Homebrew) outlives the versioned
// folder behind it. That path must be this same binary and be named vantage,
// or uninstall would not recognise it; otherwise the resolved exe is used.
func hookExe(arg0, exe string) (string, error) {
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolve vantage executable: %w", err)
	}
	invoked, err := exec.LookPath(arg0)
	if err != nil || filepath.Base(invoked) != "vantage" {
		return resolved, nil
	}
	if invoked, err = filepath.Abs(invoked); err != nil || !sameFile(invoked, resolved) {
		return resolved, nil
	}
	return invoked, nil
}

func sameFile(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(x, y)
}

// claudeSettingsPath is Claude Code's user settings file, honouring
// CLAUDE_CONFIG_DIR like Claude does.
func claudeSettingsPath() (string, error) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}
		dir = filepath.Join(home, ".claude")
	}
	return filepath.Join(dir, "settings.json"), nil
}
