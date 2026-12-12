package config

import (
	"path/filepath"
	"testing"
)

func TestDir_DefaultsToDotConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	got, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "slack-emoji-tools"); got != want {
		t.Errorf("Dir = %q, want %q", got, want)
	}
}

func TestDir_HonorsXDGConfigHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	got, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(xdg, "slack-emoji-tools"); got != want {
		t.Errorf("Dir = %q, want %q", got, want)
	}
}

func TestDir_IgnoresRelativeXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/dir")
	got, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "slack-emoji-tools"); got != want {
		t.Errorf("Dir = %q, want %q", got, want)
	}
}

func TestLegacyDir_EmptyWhenSameAsDir(t *testing.T) {
	// os.UserConfigDir uses $XDG_CONFIG_HOME on Linux; on macOS it ignores it,
	// so there LegacyDir must differ from Dir.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, _ := Dir()
	if legacy := LegacyDir(); legacy == dir {
		t.Errorf("LegacyDir = Dir = %q, want them distinct or LegacyDir empty", legacy)
	}
}
