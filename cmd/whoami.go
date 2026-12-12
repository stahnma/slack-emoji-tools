package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:     "whoami",
	Aliases: []string{"check"},
	Short:   "Show which account the browser cookie is logged in as",
	GroupID: groupSetup,
	Long: `Show which account and workspace the browser cookie is logged in as.
Use it to check a cookie before a long upload, or to see whether it expired.`,
	Example: `  slack-emoji-tools whoami
  slack-emoji-tools check --workspace othercompany`,
	Args: cobra.NoArgs,
	RunE: runWhoami,
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}

func runWhoami(cmd *cobra.Command, args []string) error {
	sess, err := workspaceSession()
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
