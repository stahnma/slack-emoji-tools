package config

import (
	"os"
	"path/filepath"
)

const appName = "slack-emoji-tools"

// Dir is the app's config directory: $XDG_CONFIG_HOME/slack-emoji-tools, or
// ~/.config/slack-emoji-tools when that is unset or not absolute, on every
// OS. The config file, upload state and default grab output live under it.
// It is not os.UserConfigDir, which on macOS is ~/Library/Application Support.
func Dir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) { // the XDG spec says to ignore relative paths
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, appName), nil
}

// LegacyDir is where earlier versions kept their files, under
// os.UserConfigDir (on macOS, ~/Library/Application Support/slack-emoji-tools).
// It is "" when that is the same as Dir, as it usually is on Linux.
func LegacyDir() string {
	osDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	legacy := filepath.Join(osDir, appName)
	if dir, err := Dir(); err == nil && dir == legacy {
		return ""
	}
	return legacy
}
