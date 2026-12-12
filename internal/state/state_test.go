package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	dir := t.TempDir()

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load new: %v", err)
	}
	if len(s.Entries) != 0 {
		t.Fatal("expected empty state")
	}

	s.RecordSuccess("emoji/partyparrot.gif", "partyparrot")
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	s2, err := Load(dir)
	if err != nil {
		t.Fatalf("Load existing: %v", err)
	}
	entry, ok := s2.Entries["emoji/partyparrot.gif"]
	if !ok {
		t.Fatal("expected entry for partyparrot")
	}
	if entry.Name != "partyparrot" {
		t.Errorf("name = %q, want partyparrot", entry.Name)
	}
}

func TestStateIsUploaded(t *testing.T) {
	dir := t.TempDir()

	s, _ := Load(dir)
	if s.IsUploaded("emoji/partyparrot.gif") {
		t.Fatal("should not be uploaded yet")
	}
	s.RecordSuccess("emoji/partyparrot.gif", "partyparrot")
	if !s.IsUploaded("emoji/partyparrot.gif") {
		t.Fatal("should be uploaded")
	}
}

func TestConflictsRoundTrip(t *testing.T) {
	dir := t.TempDir()

	c, err := LoadConflicts(dir)
	if err != nil {
		t.Fatalf("Load new: %v", err)
	}

	c.RecordConflict("emoji/partyparrot.gif", "partyparrot", []string{"partyparrot"})
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	c2, err := LoadConflicts(dir)
	if err != nil {
		t.Fatalf("Load existing: %v", err)
	}
	entry, ok := c2.Entries["emoji/partyparrot.gif"]
	if !ok {
		t.Fatal("expected conflict entry")
	}
	if entry.Name != "partyparrot" {
		t.Errorf("name = %q, want partyparrot", entry.Name)
	}
}

func TestLoadCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "dir")

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load with nested dir: %v", err)
	}
	if len(s.Entries) != 0 {
		t.Fatal("expected empty state")
	}
	// Verify directory was created
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("directory should exist: %v", err)
	}
}

func TestLoadConflictsCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "dir")

	c, err := LoadConflicts(dir)
	if err != nil {
		t.Fatalf("LoadConflicts with nested dir: %v", err)
	}
	if len(c.Entries) != 0 {
		t.Fatal("expected empty conflicts")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("directory should exist: %v", err)
	}
}

func TestStateDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	dir, err := StateDir("T12345")
	if err != nil {
		t.Fatalf("StateDir: %v", err)
	}
	expected := filepath.Join(home, ".config", "slack-emoji-tools", "state", "T12345")
	if dir != expected {
		t.Errorf("StateDir = %q, want %q", dir, expected)
	}
}

func TestStateDirIn_MovesLegacyState(t *testing.T) {
	dir, legacy := t.TempDir(), t.TempDir()
	old := filepath.Join(legacy, "state", "T1")
	s, err := Load(old)
	if err != nil {
		t.Fatal(err)
	}
	s.RecordSuccess("party.gif", "party")
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	got := stateDirIn(dir, legacy, "T1")
	if want := filepath.Join(dir, "state", "T1"); got != want {
		t.Fatalf("stateDirIn = %q, want %q", got, want)
	}
	moved, err := Load(got)
	if err != nil {
		t.Fatal(err)
	}
	if !moved.IsUploaded("party.gif") {
		t.Error("upload progress was not carried over")
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("legacy state dir still exists: %v", err)
	}
}

func TestStateDirIn_PrefersExistingNewState(t *testing.T) {
	dir, legacy := t.TempDir(), t.TempDir()
	for _, d := range []string{filepath.Join(dir, "state", "T1"), filepath.Join(legacy, "state", "T1")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := stateDirIn(dir, legacy, "T1"), filepath.Join(dir, "state", "T1"); got != want {
		t.Errorf("stateDirIn = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(legacy, "state", "T1")); err != nil {
		t.Errorf("legacy dir should be left alone: %v", err)
	}
}

func TestStateDirIn_NoLegacy(t *testing.T) {
	dir := t.TempDir()
	if got, want := stateDirIn(dir, "", "T1"), filepath.Join(dir, "state", "T1"); got != want {
		t.Errorf("stateDirIn = %q, want %q", got, want)
	}
}
