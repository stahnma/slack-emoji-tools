package cmd

import (
	"fmt"
	"os"

	"github.com/slack-go/slack"
	"github.com/spf13/viper"
	"github.com/stahnma/slack-emoji-tools/internal/config"
	"github.com/stahnma/slack-emoji-tools/internal/grabber"
	"github.com/stahnma/slack-emoji-tools/internal/uploader"
)

// workspaceSession is the browser session for the workspace picked by
// --workspace, default_workspace or the environment.
func workspaceSession() (*uploader.Session, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	ws, err := cfg.ResolveWorkspace(workspace)
	if err != nil {
		return nil, err
	}
	return cookieSession(cfg, ws)
}

// emojiLister lists emoji with the bot token when there is one, else with
// the browser session, so a cookie alone is enough for list and grab.
func emojiLister(cfg config.Config, ws config.WorkspaceConfig) (grabber.SlackClient, error) {
	if ws.BotToken != "" {
		return slack.New(ws.BotToken), nil
	}
	if ws.Cookie == "" {
		return nil, fmt.Errorf("a bot_token or a browser cookie (with team) is required")
	}
	return cookieSession(cfg, ws)
}

// cookieSession is the browser session for a workspace, for the commands that
// need the `d` cookie rather than a bot token. When Slack renews the cookie,
// the new one is written back to the config file it came from.
func cookieSession(cfg config.Config, ws config.WorkspaceConfig) (*uploader.Session, error) {
	cookie := config.StripCookiePrefix(ws.Cookie)
	if cookie == "" || ws.Team == "" {
		return nil, fmt.Errorf("cookie and team are required — set them in config or via environment variables")
	}
	s := uploader.NewSession(cookie, ws.Team)
	s.Verbose = verbose
	s.OnRenew = renewedCookieSaver(cfg.WorkspaceName(workspace), viper.ConfigFileUsed(), cookie)
	return s, nil
}

// authHint is the advice to give when Slack says the session is no good.
func authHint(code string) error {
	return fmt.Errorf("authentication failed: %s — try 'slack-emoji-tools init --update-cookie' to refresh your cookie", code)
}

// renewedCookieSaver keeps a renewed cookie in the config file. A cookie from
// SLACK_COOKIE can't be saved; say so once.
func renewedCookieSaver(name, path, cookie string) func(string) {
	saved := cookie
	warned := false
	return func(renewed string) {
		if name == "" || path == "" {
			if !warned {
				warned = true
				fmt.Fprintln(os.Stderr, "Note: Slack renewed the session cookie, but it came from SLACK_COOKIE so it isn't saved. Use a config file (slack-emoji-tools init) to keep renewed cookies.")
			}
			return
		}
		if err := config.SaveCookie(path, name, saved, renewed); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Slack renewed the session cookie but it couldn't be saved: %v\n", err)
			return
		}
		saved = renewed
	}
}
