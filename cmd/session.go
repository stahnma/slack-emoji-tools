package cmd

import (
	"fmt"

	"github.com/stahnma/slack-emoji-tools/internal/config"
	"github.com/stahnma/slack-emoji-tools/internal/uploader"
)

// cookieSession is the browser session for a workspace, for the commands that
// need the `d` cookie rather than a bot token.
func cookieSession(ws config.WorkspaceConfig) (*uploader.Session, error) {
	cookie := config.StripCookiePrefix(ws.Cookie)
	if cookie == "" || ws.Team == "" {
		return nil, fmt.Errorf("cookie and team are required — set them in config or via environment variables")
	}
	s := uploader.NewSession(cookie, ws.Team)
	s.Verbose = verbose
	return s, nil
}

// authHint is the advice to give when Slack says the session is no good.
func authHint(code string) error {
	return fmt.Errorf("authentication failed: %s — try 'slack-emoji-tools init --update-cookie' to refresh your cookie", code)
}
