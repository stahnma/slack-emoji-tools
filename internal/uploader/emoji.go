package uploader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// MaxImageBytes is the size Slack asks emoji images to stay under. Larger
// images are resized by Slack, which can fail (resized_but_still_too_large).
const MaxImageBytes = 128 * 1024

var (
	emojiName   = regexp.MustCompile(`^[a-z0-9_-]{1,100}$`)
	aliasTarget = regexp.MustCompile(`^[a-z0-9_+'-]{1,100}$`)
)

// CleanName strips surrounding colons and checks the name is one Slack
// accepts for a custom emoji: lowercase letters, numbers, - and _.
func CleanName(name string) (string, error) {
	n := strings.Trim(name, ":")
	if !emojiName.MatchString(n) {
		return "", fmt.Errorf("%q isn't a valid emoji name: use lowercase letters, numbers, - and _ (up to 100)", name)
	}
	return n, nil
}

// CleanTarget is CleanName for an alias target, which may also be a standard
// emoji such as +1.
func CleanTarget(name string) (string, error) {
	n := strings.Trim(name, ":")
	if !aliasTarget.MatchString(n) {
		return "", fmt.Errorf("%q isn't an emoji name", name)
	}
	return n, nil
}

// ImageType is "png", "gif" or "jpeg" from the image's first bytes, or "" if
// it's none of those.
func ImageType(data []byte) string {
	switch {
	case len(data) < 8:
		return ""
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return "png"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "gif"
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		return "jpeg"
	}
	return ""
}

// Alias adds :name: as another name for :target: (custom or standard).
func (s *Session) Alias(name, target string) (*Response, error) {
	return s.Call("emoji.add", map[string]string{"mode": "alias", "name": name, "alias_for": target}, nil)
}

// Remove deletes a custom emoji or alias. Slack decides whether the account
// may: usually its own emoji, or any if it's an admin.
func (s *Session) Remove(name string) (*Response, error) {
	return s.Call("emoji.remove", map[string]string{"name": name}, nil)
}

// GetEmoji lists the workspace's custom emoji, name to image URL (or
// "alias:target"), like the bot-token emoji.list. It satisfies
// grabber.SlackClient, so grab and list can work with only a cookie.
func (s *Session) GetEmoji() (map[string]string, error) {
	res, err := s.Call("emoji.list", nil, nil)
	if err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, fmt.Errorf("emoji.list: %s", res.Error)
	}
	var body struct {
		Emoji map[string]string `json:"emoji"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return nil, fmt.Errorf("parse emoji.list: %w", err)
	}
	return body.Emoji, nil
}

// Explain turns a Slack emoji error into a sentence.
func Explain(code, name string) string {
	switch code {
	case "error_name_taken":
		return fmt.Sprintf(":%s: already exists", name)
	case "error_name_taken_i18n":
		return fmt.Sprintf(":%s: is taken by a built-in emoji", name)
	case "error_bad_name_i18n":
		return "Slack doesn't accept that name"
	case "too_many_frames":
		return "too many animation frames for Slack"
	case "resized_but_still_too_large":
		return "too big, even after Slack resized it"
	case "no_permission":
		return "this account isn't allowed to do that (the workspace may limit who can manage emoji)"
	case "emoji_not_found":
		return fmt.Sprintf(":%s: isn't a custom emoji", name)
	case "error_invalid_alias":
		return "that alias target isn't an emoji Slack knows"
	}
	return "slack: " + code
}
