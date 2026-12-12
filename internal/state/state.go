package state

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/stahnma/slack-emoji-tools/internal/config"
)

const (
	stateFile    = "emoji-state.json"
	conflictFile = "emoji-conflicts.json"
)

// StateDir returns the state directory for the given team under the app's
// config directory: ~/.config/slack-emoji-tools/state/{team} (see config.Dir).
//
// Earlier versions kept state under os.UserConfigDir, which on macOS is
// ~/Library/Application Support. If the team's state is only there, it is
// moved to the new place so upload progress carries over; if the move fails,
// the old directory is used as is.
func StateDir(team string) (string, error) {
	dir, err := config.Dir()
	if err != nil {
		return "", err
	}
	return stateDirIn(dir, config.LegacyDir(), team), nil
}

func stateDirIn(dir, legacyDir, team string) string {
	current := filepath.Join(dir, "state", team)
	if legacyDir == "" {
		return current
	}
	if _, err := os.Stat(current); !errors.Is(err, fs.ErrNotExist) {
		return current
	}
	old := filepath.Join(legacyDir, "state", team)
	if info, err := os.Stat(old); err != nil || !info.IsDir() {
		return current
	}
	if err := os.MkdirAll(filepath.Dir(current), 0755); err != nil {
		return old
	}
	if err := os.Rename(old, current); err != nil {
		return old
	}
	return current
}

// StateEntry records a successful upload.
type StateEntry struct {
	Name       string    `json:"name"`
	UploadedAt time.Time `json:"uploaded_at"`
}

// State tracks uploaded emoji.
type State struct {
	Entries map[string]StateEntry `json:"entries"`
	path    string
}

// Load reads state from a directory, or returns empty state if the file
// doesn't exist. The directory is created with MkdirAll if needed.
func Load(dir string) (*State, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, stateFile)
	s := &State{
		Entries: make(map[string]StateEntry),
		path:    path,
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.Entries); err != nil {
		return nil, err
	}
	return s, nil
}

// Save writes state to disk atomically.
func (s *State) Save() error {
	return atomicWrite(s.path, s.Entries)
}

// RecordSuccess marks a file as successfully uploaded.
func (s *State) RecordSuccess(filePath, emojiName string) {
	s.Entries[filePath] = StateEntry{
		Name:       emojiName,
		UploadedAt: time.Now().UTC(),
	}
}

// IsUploaded returns true if the file has been uploaded.
func (s *State) IsUploaded(filePath string) bool {
	_, ok := s.Entries[filePath]
	return ok
}

// ConflictEntry records a name conflict.
type ConflictEntry struct {
	Name        string    `json:"name"`
	Error       string    `json:"error"`
	Attempted   []string  `json:"attempted"`
	LastAttempt time.Time `json:"last_attempt"`
}

// Conflicts tracks emoji with name collisions.
type Conflicts struct {
	Entries map[string]ConflictEntry `json:"entries"`
	path    string
}

// LoadConflicts reads conflicts from a directory, or returns empty if the file
// doesn't exist. The directory is created with MkdirAll if needed.
func LoadConflicts(dir string) (*Conflicts, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, conflictFile)
	c := &Conflicts{
		Entries: make(map[string]ConflictEntry),
		path:    path,
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &c.Entries); err != nil {
		return nil, err
	}
	return c, nil
}

// Save writes conflicts to disk atomically.
func (c *Conflicts) Save() error {
	return atomicWrite(c.path, c.Entries)
}

// RecordConflict logs a name conflict for a file.
func (c *Conflicts) RecordConflict(filePath, emojiName string, attempted []string) {
	c.Entries[filePath] = ConflictEntry{
		Name:        emojiName,
		Error:       "error_name_taken",
		Attempted:   attempted,
		LastAttempt: time.Now().UTC(),
	}
}

// Remove deletes a conflict entry (used after successful resolution).
func (c *Conflicts) Remove(filePath string) {
	delete(c.Entries, filePath)
}

// atomicWrite writes data as indented JSON to path via a temp file + rename.
func atomicWrite(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
