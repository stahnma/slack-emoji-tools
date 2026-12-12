package uploader

import (
	"net/http"
	"strings"
	"testing"
)

var (
	pngHead = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0}
	gifHead = []byte("GIF89a\x01\x00\x01\x00")
	jpgHead = []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0, 0, 0}
)

func TestImageType(t *testing.T) {
	cases := []struct {
		data []byte
		want string
	}{
		{pngHead, "png"},
		{gifHead, "gif"},
		{[]byte("GIF87a\x01\x00"), "gif"},
		{jpgHead, "jpeg"},
		{[]byte("<svg xmlns=...>"), ""},
		{[]byte("short"), ""},
		{nil, ""},
	}
	for _, c := range cases {
		if got := ImageType(c.data); got != c.want {
			t.Errorf("ImageType(%q) = %q, want %q", c.data, got, c.want)
		}
	}
}

func TestCleanName(t *testing.T) {
	good := map[string]string{"wave": "wave", ":party-parrot:": "party-parrot", "a_1": "a_1"}
	for in, want := range good {
		got, err := CleanName(in)
		if err != nil || got != want {
			t.Errorf("CleanName(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "Wave", "two words", "café", strings.Repeat("a", 101), "+1"} {
		if _, err := CleanName(bad); err == nil {
			t.Errorf("CleanName(%q) should fail", bad)
		}
	}
}

func TestSessionAlias(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(_ string, r *http.Request) any {
		if r.URL.Path != "/api/emoji.add" || r.FormValue("mode") != "alias" ||
			r.FormValue("name") != "yes" || r.FormValue("alias_for") != "+1" {
			t.Errorf("unexpected request %s %v", r.URL.Path, r.MultipartForm.Value)
		}
		return map[string]any{"ok": true}
	}
	srv := f.server(t)
	defer srv.Close()

	res, err := newTestSession(srv.URL).Alias("yes", "+1")
	if err != nil || !res.OK {
		t.Fatalf("alias: %+v %v", res, err)
	}
}

func TestSessionRemove(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(_ string, r *http.Request) any {
		if r.URL.Path != "/api/emoji.remove" || r.FormValue("name") != "old" {
			t.Errorf("unexpected request %s %v", r.URL.Path, r.MultipartForm.Value)
		}
		return map[string]any{"ok": false, "error": "emoji_not_found"}
	}
	srv := f.server(t)
	defer srv.Close()

	res, err := newTestSession(srv.URL).Remove("old")
	if err != nil {
		t.Fatal(err)
	}
	if res.OK || Explain(res.Error, "old") != ":old: isn't a custom emoji" {
		t.Errorf("res = %+v, explained %q", res, Explain(res.Error, "old"))
	}
}

func TestExplain(t *testing.T) {
	if got := Explain("error_name_taken", "wave"); got != ":wave: already exists" {
		t.Errorf("got %q", got)
	}
	if got := Explain("something_new", "wave"); got != "slack: something_new" {
		t.Errorf("got %q", got)
	}
}

func TestSessionGetEmoji(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(_ string, r *http.Request) any {
		if r.URL.Path != "/api/emoji.list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		return map[string]any{"ok": true, "emoji": map[string]string{
			"wave2": "https://emoji.slack-edge.com/T1/wave2/abc.png",
			"yes":   "alias:+1",
		}}
	}
	srv := f.server(t)
	defer srv.Close()

	em, err := newTestSession(srv.URL).GetEmoji()
	if err != nil {
		t.Fatal(err)
	}
	if len(em) != 2 || em["yes"] != "alias:+1" {
		t.Errorf("emoji = %v", em)
	}
}

func TestSessionGetEmoji_Error(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(string, *http.Request) any { return map[string]any{"ok": false, "error": "invalid_auth"} }
	srv := f.server(t)
	defer srv.Close()

	if _, err := newTestSession(srv.URL).GetEmoji(); err == nil || !strings.Contains(err.Error(), "invalid_auth") {
		t.Errorf("err = %v", err)
	}
}
