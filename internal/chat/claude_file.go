package chat

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// EditClaudeSettings installs or removes vantage's hooks in the settings file. The first change keeps a
// copy beside it (settings.json.vantage-bak); a missing file is created.
func EditClaudeSettings(path, exe string, uninstall bool) error {
	cur, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read %s: %w", path, err)
	}
	var next []byte
	if uninstall {
		next, err = UninstallClaudeHooks(cur)
	} else {
		next, err = InstallClaudeHooks(cur, exe)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(cur) > 0 {
		if err := writeBackup(path+".vantage-bak", cur); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	return writeAtomic(path, next)
}

// writeAtomic replaces the file in one rename, so a crash cannot leave the
// user's Claude settings half written.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // best-effort cleanup; the file is gone after a successful rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// writeBackup saves the original settings once; a later run never overwrites
// the first backup.
func writeBackup(path string, data []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write backup %s: %w", path, err)
	}
	return nil
}
