package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenewedCookieSaver_WritesEachRenewal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg := "workspaces:\n    work:\n        cookie: xoxd-1\n        team: example\n"
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	save := renewedCookieSaver("work", path, "xoxd-1")
	save("xoxd-2")
	save("xoxd-3") // the second renewal replaces the first one saved
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "cookie: xoxd-3") {
		t.Errorf("config:\n%s", b)
	}
}

func TestRenewedCookieSaver_EnvCookieIsNotWritten(t *testing.T) {
	// No workspace name means SLACK_COOKIE; nothing to write, and no panic.
	save := renewedCookieSaver("", "", "xoxd-1")
	save("xoxd-2")
	save("xoxd-3")
}
