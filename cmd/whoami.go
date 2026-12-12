package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/config"
)

var whoamiCmd = &cobra.Command{
	Use:     "whoami",
	Aliases: []string{"check"},
	Short:   "Show which account the browser cookie is logged in as",
	Args:    cobra.NoArgs,
	RunE:    runWhoami,
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}

func runWhoami(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	ws, err := cfg.ResolveWorkspace(workspace)
	if err != nil {
		return err
	}
	sess, err := cookieSession(cfg, ws)
	if err != nil {
		return err
	}
	who, err := sess.AuthTest()
	if err != nil {
		return fmt.Errorf("%w — try 'slack-emoji-tools init --update-cookie' to refresh your cookie", err)
	}
	out := cmd.OutOrStdout()
	_, _ = fmt.Fprintf(out, "Logged in as @%s (%s)\n", who.User, who.UserID)
	_, _ = fmt.Fprintf(out, "Workspace:   %s (%s) %s\n", who.Team, who.TeamID, who.URL)
	return nil
}
