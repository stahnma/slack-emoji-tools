package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("default_workspace: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFindConfig_IgnoresOtherExtensions(t *testing.T) {
	home := t.TempDir()
	// Someone else's config.toml / config.json in a searched directory.
	touch(t, filepath.Join(home, "config.toml"))
	touch(t, filepath.Join(home, "config.json"))
	if got := findConfig([]string{home}); got != "" {
		t.Errorf("findConfig = %q, want none", got)
	}
}

func TestFindConfig_FirstConfigYAMLWins(t *testing.T) {
	cwd, xdg, home := t.TempDir(), t.TempDir(), t.TempDir()
	touch(t, filepath.Join(xdg, "config.yaml"))
	touch(t, filepath.Join(home, "config.yaml"))
	touch(t, filepath.Join(cwd, "config.toml"))
	if got := findConfig([]string{cwd, xdg, home}); got != filepath.Join(xdg, "config.yaml") {
		t.Errorf("findConfig = %q", got)
	}
}

func TestFindConfig_SkipsDirectoryNamedConfigYAML(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findConfig([]string{dir}); got != "" {
		t.Errorf("findConfig = %q, want none", got)
	}
}
