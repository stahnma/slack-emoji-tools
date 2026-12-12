package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/stahnma/slack-emoji-tools/internal/uploader"
)

var flagRemoveYes bool

var addCmd = &cobra.Command{
	Use:     "add <name> <image>",
	Short:   "Add one custom emoji from an image file",
	GroupID: groupEmoji,
	Long: `Add one custom emoji from a PNG, GIF or JPEG file. The name may have
colons (:wave:) and must be lowercase letters, numbers, - and _.
Images over 128KB are resized by Slack, which can fail for large animations.

Needs the browser cookie.`,
	Example: `  slack-emoji-tools add partyparrot ./parrot.gif
  slack-emoji-tools add :shipit: shipit.png --workspace work`,
	Args: cobra.ExactArgs(2),
	RunE: runAdd,
}

var aliasCmd = &cobra.Command{
	Use:     "alias <name> <target>",
	Short:   "Add :name: as another name for an existing emoji",
	GroupID: groupEmoji,
	Long: `Add :name: as another name for :target:, which may be a custom or a
standard emoji. Remove an alias with "remove <name>".

Needs the browser cookie.`,
	Example: `  slack-emoji-tools alias yes +1
  slack-emoji-tools alias parrot partyparrot`,
	Args: cobra.ExactArgs(2),
	RunE: runAlias,
}

var removeCmd = &cobra.Command{
	Use:     "remove <name>...",
	Aliases: []string{"rm"},
	Short:   "Remove custom emoji or aliases",
	GroupID: groupEmoji,
	Long: `Remove custom emoji or aliases. This can't be undone. It asks first unless
--yes is given, and won't run without --yes when it can't ask (no terminal).
Slack decides what the account may remove: usually its own emoji, or any if
it's an admin.

Needs the browser cookie.`,
	Example: `  slack-emoji-tools remove oldparrot
  slack-emoji-tools rm --yes one two three`,
	Args: cobra.MinimumNArgs(1),
	RunE: runRemove,
}

func init() {
	removeCmd.Flags().BoolVarP(&flagRemoveYes, "yes", "y", false, "don't ask for confirmation")
	rootCmd.AddCommand(addCmd, aliasCmd, removeCmd)
}

// slackResult turns a session call's outcome into an error worth showing.
func slackResult(res *uploader.Response, err error, name string) error {
	if err != nil {
		return err
	}
	if res.OK {
		return nil
	}
	if uploader.IsAuthError(res.Error) {
		return authHint(res.Error)
	}
	return errors.New(uploader.Explain(res.Error, name))
}

func runAdd(cmd *cobra.Command, args []string) error {
	name, err := uploader.CleanName(args[0])
	if err != nil {
		return err
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	kind := uploader.ImageType(data)
	if kind == "" {
		return fmt.Errorf("%s isn't a PNG, GIF or JPEG image", args[1])
	}
	if len(data) > uploader.MaxImageBytes {
		fmt.Fprintf(os.Stderr, "Note: %s is %dKB; Slack will try to resize it to fit 128KB.\n", filepath.Base(args[1]), (len(data)+1023)/1024)
	}
	sess, err := workspaceSession()
	if err != nil {
		return err
	}
	res, err := uploader.NewSessionClient(sess, 0).UploadEmoji(name, data, name+"."+kind)
	if err != nil {
		return err
	}
	if err := slackResult(&uploader.Response{OK: res.OK, Error: res.Error}, nil, name); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Added :%s:\n", name)
	return nil
}

func runAlias(cmd *cobra.Command, args []string) error {
	name, err := uploader.CleanName(args[0])
	if err != nil {
		return err
	}
	target, err := uploader.CleanTarget(args[1])
	if err != nil {
		return err
	}
	if target == name {
		return fmt.Errorf("an emoji can't be an alias for itself")
	}
	sess, err := workspaceSession()
	if err != nil {
		return err
	}
	res, err := sess.Alias(name, target)
	if err := slackResult(res, err, name); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Added :%s: as an alias for :%s:\n", name, target)
	return nil
}

func runRemove(cmd *cobra.Command, args []string) error {
	names := make([]string, 0, len(args))
	for _, a := range args {
		n, err := uploader.CleanName(a)
		if err != nil {
			return err
		}
		names = append(names, n)
	}
	if !flagRemoveYes {
		if !isTerminal(os.Stdin) {
			return fmt.Errorf("removing emoji can't be undone; pass --yes to confirm")
		}
		list := ":" + strings.Join(names, ":, :") + ":"
		answer := prompt(bufio.NewReader(os.Stdin), fmt.Sprintf("Remove %s? This can't be undone. (y/N): ", list))
		if !strings.EqualFold(strings.TrimSpace(answer), "y") {
			fmt.Println("Nothing removed.")
			return nil
		}
	}
	sess, err := workspaceSession()
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	failed := 0
	for i, name := range names {
		if i > 0 {
			time.Sleep(500 * time.Millisecond)
		}
		res, err := sess.Remove(name)
		if err := slackResult(res, err, name); err != nil {
			if res != nil && uploader.IsAuthError(res.Error) {
				return err
			}
			fmt.Fprintf(os.Stderr, "Couldn't remove :%s:: %v\n", name, err)
			failed++
			continue
		}
		_, _ = fmt.Fprintf(out, "Removed :%s:\n", name)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d not removed", failed, len(names))
	}
	return nil
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
