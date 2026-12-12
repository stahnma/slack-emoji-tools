package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/slack-go/slack"
	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/config"
	"github.com/stahnma/slack-emoji-tools/internal/state"
	"github.com/stahnma/slack-emoji-tools/internal/uploader"
	"github.com/stahnma/slack-emoji-tools/internal/walker"
)

var (
	flagAutoSuffix bool
	flagDelay      time.Duration
	flagDryRun     bool
)

var uploadCmd = &cobra.Command{
	Use:     "upload <directory>",
	Short:   "Upload emoji from a directory to Slack",
	GroupID: groupBulk,
	Long: `Upload every .png, .gif, .jpg and .jpeg under <directory>; the file name
(without extension) becomes the emoji name. Progress is saved, so an
interrupted run picks up where it stopped.

When a name is taken, the existing emoji is compared with the file: the same
image counts as uploaded; otherwise the conflict is recorded for "resolve",
or with --auto-suffix the next free name (wave2, wave3, ...) is used.

Needs the browser cookie.`,
	Example: `  slack-emoji-tools upload --dry-run ./emoji/
  slack-emoji-tools upload ./emoji/
  slack-emoji-tools upload --auto-suffix --delay 2s ./emoji/`,
	Args:          cobra.ExactArgs(1),
	RunE:          runUpload,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	uploadCmd.Flags().BoolVar(&flagAutoSuffix, "auto-suffix", false, "on a name conflict, use the next free name (wave2, wave3, ...)")
	uploadCmd.Flags().DurationVar(&flagDelay, "delay", 1*time.Second, "delay between uploads")
	uploadCmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "show what would be uploaded without uploading")
	rootCmd.AddCommand(uploadCmd)
}

func runUpload(cmd *cobra.Command, args []string) error {
	dir := args[0]

	entries, err := walker.WalkDir(dir)
	if err != nil {
		return fmt.Errorf("walking directory: %w", err)
	}
	if len(entries) == 0 {
		fmt.Println("No emoji files found.")
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	ws, err := cfg.ResolveWorkspace(workspace)
	if err != nil {
		return err
	}
	delay, autoSuffix, err := uploadSettings(
		cmd.Flags().Changed("delay"), flagDelay,
		cmd.Flags().Changed("auto-suffix"), flagAutoSuffix, cfg.Defaults)
	if err != nil {
		return err
	}
	sess, err := cookieSession(cfg, ws)
	if err != nil {
		return err
	}
	team := ws.Team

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

	if flagDryRun {
		for _, entry := range entries {
			if st.IsUploaded(entry.Path) {
				continue
			}
			if _, hasConflict := conflicts.Entries[entry.Path]; hasConflict {
				continue
			}
			fmt.Printf("[dry-run] Would upload: %s → :%s:\n", entry.Path, entry.Name)
		}
		return nil
	}

	fmt.Print("Fetching API token... ")
	if _, err := sess.Token(false); err != nil {
		return fmt.Errorf("fetching token: %w", err)
	}
	fmt.Println("ok")

	client := uploader.NewSessionClient(sess, delay)

	// Dedup support: on the first name conflict, fetch the emoji list (with the
	// bot token if there is one, else the session) to compare images.
	var emojiMap map[string]string // lazily populated on first conflict
	var emojiMapFetched bool
	httpClient := &http.Client{Timeout: 30 * time.Second}

	fetchEmojiMap := func() map[string]string {
		if emojiMapFetched {
			return emojiMap
		}
		emojiMapFetched = true
		slog.Info("fetching emoji list for duplicate detection")
		var lister interface {
			GetEmoji() (map[string]string, error)
		} = sess
		if ws.BotToken != "" {
			lister = slack.New(ws.BotToken)
		}
		em, err := lister.GetEmoji()
		if err != nil {
			slog.Warn("could not fetch emoji list for dedup", "error", err)
			return nil
		}
		emojiMap = em
		return emojiMap
	}

	var uploaded, skipped, conflicted, duplicates int

	for _, entry := range entries {
		if st.IsUploaded(entry.Path) {
			skipped++
			continue
		}
		if _, hasConflict := conflicts.Entries[entry.Path]; hasConflict {
			skipped++
			continue
		}

		name := entry.Name
		attempted := []string{}
		success := false
		isConflict := false

		imageData, err := os.ReadFile(filepath.Join(dir, entry.Path))
		if err != nil {
			return fmt.Errorf("reading %s: %w", entry.Path, err)
		}

		for suffix := 0; suffix < 100; suffix++ {
			candidateName := name
			if suffix > 0 {
				candidateName = fmt.Sprintf("%s%d", name, suffix+1)
			}
			attempted = append(attempted, candidateName)

			fmt.Printf("Uploading: %s → :%s: ... ", entry.Path, candidateName)
			result, err := client.UploadEmoji(candidateName, imageData, filepath.Base(entry.Path))
			if err != nil {
				return fmt.Errorf("uploading %s: %w", entry.Path, err)
			}

			if result.OK {
				fmt.Println("OK")
				st.RecordSuccess(entry.Path, candidateName)
				if err := st.Save(); err != nil {
					return fmt.Errorf("saving state: %w", err)
				}
				uploaded++
				success = true
				break
			}

			if result.Error == "error_name_taken" {
				// Check if the remote emoji is identical (SHA256 dedup).
				if em := fetchEmojiMap(); em != nil {
					if remoteURL, found := uploader.LookupEmojiURL(em, candidateName); found {
						isDup, dedupErr := uploader.IsDuplicate(context.Background(), httpClient, remoteURL, imageData)
						if dedupErr != nil {
							slog.Warn("dedup check failed", "emoji", candidateName, "error", dedupErr)
						} else if isDup {
							fmt.Printf("duplicate (same image: %s)\n", candidateName)
							st.RecordSuccess(entry.Path, candidateName)
							if err := st.Save(); err != nil {
								return fmt.Errorf("saving state: %w", err)
							}
							duplicates++
							success = true
							break
						}
					}
				}
				fmt.Printf("conflict (%s)\n", candidateName)
				isConflict = true
				if !autoSuffix {
					break
				}
				continue
			}

			if result.Error == "ratelimited" {
				fmt.Println("rate limited (retries exhausted, will retry on next run)")
				break
			}

			if uploader.IsAuthError(result.Error) {
				return authHint(result.Error)
			}

			fmt.Printf("error: %s (will retry on next run)\n", result.Error)
			break
		}

		if !success && isConflict {
			conflicts.RecordConflict(entry.Path, name, attempted)
			if err := conflicts.Save(); err != nil {
				return fmt.Errorf("saving conflicts: %w", err)
			}
			conflicted++
		}

		time.Sleep(client.Delay())
	}

	fmt.Printf("\nDone: %d uploaded, %d duplicates, %d skipped, %d conflicts\n", uploaded, duplicates, skipped, conflicted)
	return nil
}

// uploadSettings is the delay and auto-suffix for an upload: a flag given on
// the command line wins, then the config file's defaults, then the flag's
// default.
func uploadSettings(delayChanged bool, flagDelay time.Duration, autoChanged, flagAuto bool, d config.Defaults) (time.Duration, bool, error) {
	delay, auto := flagDelay, flagAuto
	if !delayChanged && d.UploadDelay != "" {
		parsed, err := time.ParseDuration(d.UploadDelay)
		if err != nil {
			return 0, false, fmt.Errorf("defaults.upload_delay in the config file: %w", err)
		}
		delay = parsed
	}
	if !autoChanged && d.AutoSuffix {
		auto = true
	}
	return delay, auto, nil
}
