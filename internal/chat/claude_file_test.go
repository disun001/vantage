package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditClaudeSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	orig := `{"model":"sonnet"}`
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EditClaudeSettings(path, "/opt/bin/vantage", false); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "'/opt/bin/vantage' hook claude Stop") {
		t.Fatalf("not installed: %s", got)
	}
	bak, err := os.ReadFile(path + ".vantage-bak")
	if err != nil || string(bak) != orig {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	if err := EditClaudeSettings(path, "/opt/bin/vantage", true); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(path)
	if strings.Contains(string(got), "vantage hook") || !strings.Contains(string(got), "sonnet") {
		t.Fatalf("uninstall left %s", got)
	}
}

func TestEditClaudeSettingsMissingIsCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "settings.json")
	if err := EditClaudeSettings(path, "/opt/bin/vantage", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
