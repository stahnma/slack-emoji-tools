package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/config"
	"github.com/stahnma/slack-emoji-tools/internal/state"
	"github.com/stahnma/slack-emoji-tools/internal/walker"
)

var statusCmd = &cobra.Command{
	Use:     "status <directory>",
	Short:   "Show upload progress for a workspace",
	GroupID: groupBulk,
	Long: `Show how many files in <directory> have been uploaded to the workspace,
how many hit name conflicts, and how many are left, from the state that
"upload" keeps. Nothing is sent to Slack.`,
	Example: `  slack-emoji-tools status ./emoji/`,
	Args:    cobra.ExactArgs(1),
	RunE:    runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	dir := args[0]

	entries, err := walker.WalkDir(dir)
	if err != nil {
		return fmt.Errorf("walking directory: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	ws, err := cfg.ResolveWorkspace(workspace)
	if err != nil {
		return err
	}
	team := ws.Team
	if team == "" {
		return fmt.Errorf("team is required — set it in config or via SLACK_TEAM environment variable")
	}

	stateDir, err := state.StateDir(team)
	if err != nil {
		return fmt.Errorf("determining state directory: %w", err)
	}

	st, err := state.Load(stateDir)
	if err != nil {
		return fmt.Errorf("loading state: %w", err)
	}
	conflicts, err := state.LoadConflicts(stateDir)
	if err != nil {
		return fmt.Errorf("loading conflicts: %w", err)
	}

	total := len(entries)
	uploaded := len(st.Entries)
	conflicted := len(conflicts.Entries)
	remaining := total - uploaded - conflicted

	fmt.Printf("Total:      %d\n", total)
	fmt.Printf("Uploaded:   %d\n", uploaded)
	fmt.Printf("Conflicts:  %d\n", conflicted)
	fmt.Printf("Remaining:  %d\n", remaining)

	return nil
}
