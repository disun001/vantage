package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A package manager puts a stable link in front of a versioned folder. The
// hooks must name the link, which survives upgrades.
func TestHookExeKeepsTheInvokedLink(t *testing.T) {
	dir := t.TempDir()
	write := func(p string) string {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	binary := write(filepath.Join(dir, "Cellar", "1.0", "bin", "vantage"))
	other := write(filepath.Join(dir, "other", "vantage"))
	link := filepath.Join(dir, "bin", "vantage")
	alias := filepath.Join(dir, "bin", "vt")
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, l := range []string{link, alias} {
		if err := os.Symlink(binary, l); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", filepath.Dir(link))
	resolved, err := filepath.EvalSymlinks(binary)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct{ name, arg0, exe, want string }{
		{"found on PATH, exe resolved (Linux)", "vantage", binary, link},
		{"run by link path (macOS)", link, link, link},
		{"another vantage is not this one", other, binary, resolved},
		{"a renamed link could not be uninstalled", alias, binary, resolved},
		{"unknown arg0", "nope", binary, resolved},
	}
	for _, c := range cases {
		got, err := hookExe(c.arg0, c.exe)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v, want %q", c.name, got, err, c.want)
		}
	}
}
