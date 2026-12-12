package uploader

import (
	"fmt"
	"log/slog"
	"time"
)

// UploadResult represents the Slack API response.
type UploadResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Client uploads emoji through a Session, with rate-limit backoff.
type Client struct {
	Session     *Session
	delay       time.Duration
	baseBackoff time.Duration
}

// NewClient creates a Slack client with a token already read from the
// workspace page. The cookie parameter should be the raw cookie value
// (without the "d=" prefix).
func NewClient(token, cookie, team string, delay time.Duration) *Client {
	s := NewSession(cookie, team)
	s.SetToken(token)
	return NewSessionClient(s, delay)
}

// NewSessionClient creates a client that uploads through an existing session.
func NewSessionClient(s *Session, delay time.Duration) *Client {
	return &Client{Session: s, delay: delay, baseBackoff: 2 * time.Second}
}

// UploadEmoji uploads an emoji image to Slack.
// It retries automatically on rate limits with exponential backoff.
func (c *Client) UploadEmoji(name string, imageData []byte, filename string) (*UploadResult, error) {
	maxRetries := 5
	backoff := c.baseBackoff

	for attempt := 0; attempt <= maxRetries; attempt++ {
		result, err := c.doUpload(name, imageData, filename)
		if err != nil {
			return nil, err
		}
		if result.Error != "ratelimited" {
			return result, nil
		}
		if attempt == maxRetries {
			return result, nil
		}
		slog.Info("rate limited, retrying", "backoff", backoff)
		time.Sleep(backoff)
		backoff *= 2
		if backoff > 60*time.Second {
			backoff = 60 * time.Second
		}
	}
	return nil, fmt.Errorf("unreachable")
}

func (c *Client) doUpload(name string, imageData []byte, filename string) (*UploadResult, error) {
	res, err := c.Session.Call("emoji.add",
		map[string]string{"name": name, "mode": "data"},
		&FilePart{Field: "image", Filename: filename, Data: imageData})
	if err != nil {
		return nil, err
	}
	return &UploadResult{OK: res.OK, Error: res.Error}, nil
}

// Delay returns the configured delay between uploads.
func (c *Client) Delay() time.Duration {
	return c.delay
}
