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

func TestConfigDirs_SearchesDotConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	want := filepath.Join(home, ".config", "slack-emoji-tools")
	if err := os.MkdirAll(want, 0o755); err != nil {
		t.Fatal(err)
	}
	touch(t, filepath.Join(want, "config.yaml"))

	dirs := configDirs()
	if len(dirs) < 2 || dirs[1] != want {
		t.Fatalf("configDirs = %q, want %q second", dirs, want)
	}
	if got := findConfig(dirs[1:]); got != filepath.Join(want, "config.yaml") {
		t.Errorf("findConfig = %q, want the ~/.config file", got)
	}
}

func TestConfigDirs_HonorsXDGConfigHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	dirs := configDirs()
	if want := filepath.Join(xdg, "slack-emoji-tools"); len(dirs) < 2 || dirs[1] != want {
		t.Errorf("configDirs = %q, want %q second", dirs, want)
	}
}

func TestConfigDirs_IgnoresRelativeXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/dir")
	dirs := configDirs()
	if want := filepath.Join(home, ".config", "slack-emoji-tools"); len(dirs) < 2 || dirs[1] != want {
		t.Errorf("configDirs = %q, want %q second", dirs, want)
	}
}

func TestDefaultConfigPath_WritesUnderDotConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	old := cfgFile
	cfgFile = ""
	t.Cleanup(func() { cfgFile = old })

	got, err := defaultConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "slack-emoji-tools", "config.yaml"); got != want {
		t.Errorf("defaultConfigPath = %q, want %q", got, want)
	}
}
