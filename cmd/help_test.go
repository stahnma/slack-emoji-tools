package cmd

import (
	"bytes"
	"strings"
	"testing"
)

// Every command a user can run has a group, an explanation and examples, so
// "help" stays useful as commands are added.
func TestEveryCommandHasHelp(t *testing.T) {
	for _, c := range rootCmd.Commands() {
		name := c.Name()
		if name == "help" || name == "completion" || !c.IsAvailableCommand() {
			continue
		}
		if c.Short == "" {
			t.Errorf("%s: no Short", name)
		}
		if !c.Runnable() {
			continue // a help topic
		}
		if c.GroupID == "" {
			t.Errorf("%s: no GroupID, so help lists it under Additional Commands", name)
		}
		if name == "version" {
			continue // nothing more to say
		}
		if c.Long == "" {
			t.Errorf("%s: no Long", name)
		}
		if c.Example == "" {
			t.Errorf("%s: no Example", name)
		}
	}
}

func runHelp(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(append([]string{"help"}, args...))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	}()
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("help %v: %v", args, err)
	}
	return out.String()
}

func TestHelpListsGroupsAndTopics(t *testing.T) {
	got := runHelp(t)
	for _, want := range []string{"Single emoji:", "Whole workspace:", "Bulk upload from a directory:",
		"Setup and other commands:", "Additional help topics:", "credentials", "config"} {
		if !strings.Contains(got, want) {
			t.Errorf("help is missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Additional Commands:") {
		t.Errorf("a command has no group:\n%s", got)
	}
}

func TestHelpTopics(t *testing.T) {
	if got := runHelp(t, "credentials"); !strings.Contains(got, `cookie named "d"`) {
		t.Errorf("help credentials:\n%s", got)
	}
	if got := runHelp(t, "config"); !strings.Contains(got, "SLACK_COOKIE") {
		t.Errorf("help config:\n%s", got)
	}
	if got := runHelp(t, "remove"); !strings.Contains(got, "Examples:") || !strings.Contains(got, "--yes") {
		t.Errorf("help remove:\n%s", got)
	}
}
