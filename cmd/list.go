package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/config"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List custom emoji in a Slack workspace",
	GroupID: groupWorkspace,
	Long: `List the workspace's custom emoji names. Aliases are left out unless
--include-aliases is given; they're shown as "name → target".

Uses the bot token if one is configured, otherwise the browser cookie.`,
	Example: `  slack-emoji-tools list
  slack-emoji-tools list --include-aliases --format csv > emoji.csv
  slack-emoji-tools list --format json --workspace othercompany`,
	Args: cobra.NoArgs,
	RunE: runList,
}

func init() {
	listCmd.Flags().String("format", "text", "output format: text, json, or csv")
	listCmd.Flags().Bool("include-aliases", false, "include alias emoji in output")
	rootCmd.AddCommand(listCmd)
}

type emojiEntry struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
}

func runList(cmd *cobra.Command, args []string) error {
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

	format, _ := cmd.Flags().GetString("format")
	includeAliases, _ := cmd.Flags().GetBool("include-aliases")

	emojis, err := client.GetEmoji()
	if err != nil {
		return fmt.Errorf("fetching emoji list: %w", err)
	}

	var entries []emojiEntry
	for name, uri := range emojis {
		if strings.HasPrefix(uri, "alias:") {
			if !includeAliases {
				continue
			}
			target := strings.TrimPrefix(uri, "alias:")
			entries = append(entries, emojiEntry{Name: name, Alias: target})
		} else {
			entries = append(entries, emojiEntry{Name: name})
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	out := cmd.OutOrStdout()

	switch format {
	case "text":
		for _, e := range entries {
			if e.Alias != "" {
				_, _ = fmt.Fprintf(out, "%s → %s\n", e.Name, e.Alias)
			} else {
				_, _ = fmt.Fprintln(out, e.Name)
			}
		}
	case "json":
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(entries); err != nil {
			return fmt.Errorf("encoding JSON: %w", err)
		}
	case "csv":
		w := csv.NewWriter(out)
		_ = w.Write([]string{"name", "alias"})
		for _, e := range entries {
			_ = w.Write([]string{e.Name, e.Alias})
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return fmt.Errorf("writing CSV: %w", err)
		}
	default:
		return fmt.Errorf("unknown format %q: use text, json, or csv", format)
	}

	return nil
}
