package main

import (
	"errors"
	"fmt"
	"io"
	"os"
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
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return fmt.Errorf("resolve vantage executable: %w", err)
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
