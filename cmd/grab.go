package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/config"
	"github.com/stahnma/slack-emoji-tools/internal/grabber"
)

var grabCmd = &cobra.Command{
	Use:     "grab",
	Short:   "Download all custom emoji from a Slack workspace",
	GroupID: groupWorkspace,
	Long: `Download every custom emoji image to a directory, named <emoji>.<ext>.
Files that are already there are skipped, so it's safe to run again.

The directory is --output, else defaults.output_dir from the config file,
else ~/.config/slack-emoji-tools/emojis/<team>/.

Uses the bot token if one is configured, otherwise the browser cookie.`,
	Example: `  slack-emoji-tools grab
  slack-emoji-tools grab --output ./backup --skip-aliases=false`,
	Args: cobra.NoArgs,
	RunE: runGrab,
}

func init() {
	grabCmd.Flags().String("output", "", "output directory for downloaded emoji")
	grabCmd.Flags().Bool("skip-aliases", true, "skip alias emoji")
	rootCmd.AddCommand(grabCmd)
}

func runGrab(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ws, err := cfg.ResolveWorkspace(workspace)
	if err != nil {
		return err
	}

	client, err := emojiLister(cfg, ws)
	if err != nil {
		return err
	}

	// Resolve output directory: flag > config defaults > default path
	outputDir, _ := cmd.Flags().GetString("output")
	if outputDir == "" {
		outputDir = cfg.Defaults.OutputDir
	}
	if outputDir == "" {
		configDir, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("determining config directory: %w", err)
		}
		team := ws.Team
		if team == "" {
			team = "default"
		}
		outputDir = filepath.Join(configDir, "slack-emoji-tools", "emojis", team)
	}

	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Downloading emoji to %s\n", outputDir)

	skipAliases, _ := cmd.Flags().GetBool("skip-aliases")

	g := grabber.NewGrabber(client)
	g.OutputDir = outputDir
	g.SkipAliases = skipAliases

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	return g.Run(ctx)
}
