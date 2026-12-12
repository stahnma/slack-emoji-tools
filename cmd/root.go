package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/stahnma/slack-emoji-tools/internal/config"
)

var (
	cfgFile   string
	workspace string
	verbose   bool
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "slack-emoji-tools",
	Short: "Manage custom Slack emoji: add, alias, remove, list, download and bulk upload",
	Long: `Manage a Slack workspace's custom emoji from the command line: add, alias
and remove single emoji, list or download them all, and upload a directory
of images. It works on free-tier and other non-Enterprise workspaces, using
your browser's Slack session cookie the way Slack's own "Add emoji" does.

Get started:
  slack-emoji-tools init       set up a workspace
  slack-emoji-tools whoami     check the cookie works

See "slack-emoji-tools help credentials" and "slack-emoji-tools help config".`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))
		}
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

var versionCmd = &cobra.Command{
	Use:     "version",
	Short:   "Print version",
	GroupID: groupSetup,
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")
	rootCmd.PersistentFlags().StringVar(&workspace, "workspace", "", "workspace name (overrides default_workspace)")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "enable debug logging")
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else if path := findConfig(configDirs()); path != "" {
		viper.SetConfigFile(path)
	}

	viper.SetEnvPrefix("")
	_ = viper.BindEnv("slack_token", "SLACK_TOKEN")
	_ = viper.BindEnv("slack_cookie", "SLACK_COOKIE")
	_ = viper.BindEnv("slack_team", "SLACK_TEAM")

	if viper.ConfigFileUsed() == "" {
		return // no config file; environment variables only
	}
	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: error reading config: %v\n", err)
	}
}

// configDirs are the directories searched for config.yaml, in order: the
// current directory, ~/.config/slack-emoji-tools (see config.Dir), the
// directory earlier versions of init wrote to if that is somewhere else (on
// macOS, ~/Library/Application Support/slack-emoji-tools), then the home
// directory.
func configDirs() []string {
	dirs := []string{"."}
	if dir, err := config.Dir(); err == nil {
		dirs = append(dirs, dir)
	}
	if legacy := config.LegacyDir(); legacy != "" {
		dirs = append(dirs, legacy)
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, home)
	}
	return dirs
}

// findConfig is the first config.yaml in dirs, or "". Only that exact name
// counts: viper's own search also takes config.toml, config.json and so on,
// which in the home directory are usually another program's.
func findConfig(dirs []string) string {
	for _, d := range dirs {
		path := filepath.Join(d, "config.yaml")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}
