package uploader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"regexp"
	"sort"
	"time"
)

var xoxcToken = regexp.MustCompile(`xoxc-[a-zA-Z0-9-]+`)

// authErrors are the Slack errors that mean the session (cookie or token) is
// no good, as opposed to a problem with the request.
var authErrors = map[string]bool{
	"invalid_auth":           true,
	"not_authed":             true,
	"token_revoked":          true,
	"token_expired":          true,
	"account_inactive":       true,
	"not_allowed_token_type": true,
}

// IsAuthError reports whether a Slack error means the session stopped working.
func IsAuthError(code string) bool {
	return authErrors[code]
}

// Response is the part of a Slack Web API answer every method shares. Body
// holds the whole JSON for callers that need more.
type Response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Body  []byte `json:"-"`
}

// FilePart is a file sent with a Call, as a multipart form file.
type FilePart struct {
	Field    string
	Filename string
	Data     []byte
}

// Session talks to Slack's web API the way the browser does: with the `d`
// session cookie and the xoxc token read from the workspace page using it.
// This is what lets emoji be added or removed without an admin API.
type Session struct {
	Cookie  string
	Team    string
	BaseURL string
	HTTP    *http.Client
	Verbose bool

	// OnRenew is called with the new cookie when Slack hands back a newer
	// `d` cookie, so the caller can keep it. The session uses it from then on.
	OnRenew func(cookie string)

	token string
}

// NewSession makes a session for https://<team>.slack.com with the raw `d`
// cookie value (without the "d=" prefix).
func NewSession(cookie, team string) *Session {
	return &Session{
		Cookie:  cookie,
		Team:    team,
		BaseURL: fmt.Sprintf("https://%s.slack.com", team),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *Session) setHeaders(req *http.Request) {
	req.Header.Set("Cookie", "d="+s.Cookie)
	req.Header.Set("Origin", s.BaseURL)
	req.Header.Set("Referer", s.BaseURL+"/customize/emoji")
}

// Token returns the session's xoxc token, read from the workspace page. It is
// cached; fresh reads it again.
func (s *Session) Token(fresh bool) (string, error) {
	if s.token != "" && !fresh {
		return s.token, nil
	}
	req, err := http.NewRequest("GET", s.BaseURL+"/", nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	s.setHeaders(req)
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	s.renew(resp)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	match := xoxcToken.Find(body)
	if match == nil {
		return "", fmt.Errorf("could not find xoxc-* token in page — cookie may be expired")
	}
	s.token = string(match)
	return s.token, nil
}

// renew switches to a newer `d` cookie if Slack sent one. Slack refreshes the
// session this way, so keeping it makes a session last as long as it's used.
func (s *Session) renew(resp *http.Response) {
	for _, c := range resp.Cookies() {
		if c.Name != "d" || c.Value == "" || c.Value == "deleted" || c.Value == s.Cookie {
			continue
		}
		if c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(time.Now())) {
			continue
		}
		s.Cookie = c.Value
		slog.Debug("slack renewed the session cookie")
		if s.OnRenew != nil {
			s.OnRenew(c.Value)
		}
	}
}

// SetToken uses a token the caller already has instead of reading one.
func (s *Session) SetToken(token string) {
	s.token = token
}

// Call posts one Slack Web API method with the session. If Slack says the
// token is no good, the token is read again and the call retried, once, when
// the page hands back a different one. An auth error in the Response (not an
// error) means the cookie itself has stopped working.
func (s *Session) Call(method string, fields map[string]string, file *FilePart) (*Response, error) {
	token, err := s.Token(false)
	if err != nil {
		return nil, err
	}
	res, err := s.post(method, token, fields, file)
	if err != nil || res.OK || !IsAuthError(res.Error) {
		return res, err
	}
	slog.Debug("session token rejected; reading it again", "method", method, "error", res.Error)
	fresh, err := s.Token(true)
	if err != nil {
		return nil, err
	}
	if fresh == token {
		return res, nil
	}
	return s.post(method, fresh, fields, file)
}

func (s *Session) post(method, token string, fields map[string]string, file *FilePart) (*Response, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("token", token); err != nil {
		return nil, fmt.Errorf("write field token: %w", err)
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := w.WriteField(k, fields[k]); err != nil {
			return nil, fmt.Errorf("write field %s: %w", k, err)
		}
	}
	if file != nil {
		part, err := w.CreateFormFile(file.Field, file.Filename)
		if err != nil {
			return nil, fmt.Errorf("create form file: %w", err)
		}
		if _, err := part.Write(file.Data); err != nil {
			return nil, fmt.Errorf("write file: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("close writer: %w", err)
	}

	url := s.BaseURL + "/api/" + method
	req, err := http.NewRequest("POST", url, &body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	s.setHeaders(req)

	if s.Verbose {
		attrs := []any{"url", url}
		if len(token) > 16 {
			attrs = append(attrs, "token_prefix", token[:10], "token_suffix", token[len(token)-6:])
		}
		if len(s.Cookie) > 16 {
			attrs = append(attrs, "cookie_prefix", s.Cookie[:10], "cookie_suffix", s.Cookie[len(s.Cookie)-6:])
		}
		slog.Debug("slack call", attrs...)
	}

	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	s.renew(resp)
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if s.Verbose {
		slog.Debug("slack response", "method", method, "status", resp.StatusCode, "bytes", len(raw))
	}
	var res Response
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("parse response (HTTP %d): %w", resp.StatusCode, err)
	}
	res.Body = raw
	return &res, nil
}

// Identity is who the session is logged in as (auth.test).
type Identity struct {
	User   string `json:"user"`
	UserID string `json:"user_id"`
	Team   string `json:"team"`
	TeamID string `json:"team_id"`
	URL    string `json:"url"`
}

// AuthTest reports who the session is logged in as.
func (s *Session) AuthTest() (*Identity, error) {
	res, err := s.Call("auth.test", nil, nil)
	if err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, fmt.Errorf("auth.test: %s", res.Error)
	}
	var who Identity
	if err := json.Unmarshal(res.Body, &who); err != nil {
		return nil, fmt.Errorf("parse auth.test: %w", err)
	}
	return &who, nil
}
