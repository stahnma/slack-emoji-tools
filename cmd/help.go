package cmd

import "github.com/spf13/cobra"

// Command groups for "slack-emoji-tools help".
const (
	groupEmoji     = "emoji"
	groupWorkspace = "workspace"
	groupBulk      = "bulk"
	groupSetup     = "setup"
)

// Help topics: "slack-emoji-tools help credentials", "... help config".
// They have no Run, so cobra lists them under "Additional help topics".
var credentialsTopic = &cobra.Command{
	Use:   "credentials",
	Short: "Where to find the browser cookie and the (optional) bot token",
	Long: `Browser cookie (needed for add, alias, remove, upload, resolve, whoami;
also used by list and grab when there's no bot token):

  1. Open your workspace in a browser, e.g. https://mycompany.slack.com
  2. Open DevTools (F12, or Cmd+Option+I on a Mac)
  3. Application tab (Chrome) or Storage tab (Firefox) > Cookies
  4. Copy the value of the cookie named "d" (it starts with xoxd-)

The xoxc- token is read from the workspace page with it; you don't need it.
When Slack renews the cookie, the new one is saved to the config file. It
still stops working if you sign out of that browser session; then run
"slack-emoji-tools init --update-cookie". Check it with "whoami".

Bot token (optional, for list and grab): a Slack app's Bot User OAuth Token
(xoxb-) with the emoji:read scope, from https://api.slack.com/apps.
It doesn't expire like a cookie, but needs an app installed in the workspace.`,
}

var configTopic = &cobra.Command{
	Use:   "config",
	Short: "The config file, multiple workspaces and environment variables",
	Long: `The config file is --config PATH, or else the first file named config.yaml
in the current directory, ~/.config/slack-emoji-tools/ ($XDG_CONFIG_HOME
if set), ~/Library/Application Support/slack-emoji-tools/ on macOS (where
older versions wrote it), then your home directory. "slack-emoji-tools init"
writes one to ~/.config/slack-emoji-tools/; it looks like:

  default_workspace: mycompany
  workspaces:
      mycompany:
          bot_token: xoxb-...   # optional
          cookie: xoxd-...
          team: mycompany       # the <team>.slack.com subdomain
  defaults:
      output_dir: ./emojis

The workspace used is --workspace NAME, else default_workspace. With neither,
the environment variables SLACK_COOKIE, SLACK_TEAM and SLACK_TOKEN are used
instead; when the config file names a workspace, they're ignored.`,
}

func init() {
	rootCmd.AddGroup(
		&cobra.Group{ID: groupEmoji, Title: "Single emoji:"},
		&cobra.Group{ID: groupWorkspace, Title: "Whole workspace:"},
		&cobra.Group{ID: groupBulk, Title: "Bulk upload from a directory:"},
		&cobra.Group{ID: groupSetup, Title: "Setup and other commands:"},
	)
	rootCmd.SetHelpCommandGroupID(groupSetup)
	rootCmd.SetCompletionCommandGroupID(groupSetup)
	rootCmd.AddCommand(credentialsTopic, configTopic)
}
