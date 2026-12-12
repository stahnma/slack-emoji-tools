package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `# my emoji config
default_workspace: work

workspaces:
    work:
        bot_token: xoxb-1
        cookie: xoxd-old # pasted from Chrome
        team: example
    home:
        cookie: xoxd-home
        team: home
defaults:
    output_dir: ./emojis
`

func writeSample(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSaveCookie_ReplacesOnlyThatCookie(t *testing.T) {
	path := writeSample(t)
	if err := SaveCookie(path, "work", "xoxd-old", "xoxd-new"); err != nil {
		t.Fatalf("save: %v", err)
	}
	b, _ := os.ReadFile(path)
	got := string(b)
	for _, want := range []string{"cookie: xoxd-new", "cookie: xoxd-home", "# my emoji config", "# pasted from Chrome", "bot_token: xoxb-1", "output_dir: ./emojis"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "xoxd-old") {
		t.Errorf("old cookie still there:\n%s", got)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestSaveCookie_AcceptsDPrefix(t *testing.T) {
	path := writeSample(t)
	b, _ := os.ReadFile(path)
	_ = os.WriteFile(path, []byte(strings.Replace(string(b), "cookie: xoxd-old", "cookie: d=xoxd-old", 1)), 0o600)
	if err := SaveCookie(path, "work", "xoxd-old", "xoxd-new"); err != nil {
		t.Fatalf("save: %v", err)
	}
	b, _ = os.ReadFile(path)
	if !strings.Contains(string(b), "cookie: xoxd-new") {
		t.Errorf("not saved:\n%s", b)
	}
}

func TestSaveCookie_RefusesWhenFileChanged(t *testing.T) {
	path := writeSample(t)
	// Someone ran init --update-cookie meanwhile: don't overwrite their cookie.
	err := SaveCookie(path, "work", "xoxd-something-else", "xoxd-new")
	if err == nil {
		t.Fatal("expected an error")
	}
	b, _ := os.ReadFile(path)
	if string(b) != sample {
		t.Errorf("file changed:\n%s", b)
	}
}

func TestSaveCookie_UnknownWorkspace(t *testing.T) {
	path := writeSample(t)
	if err := SaveCookie(path, "nope", "xoxd-old", "xoxd-new"); err == nil {
		t.Fatal("expected an error")
	}
}
