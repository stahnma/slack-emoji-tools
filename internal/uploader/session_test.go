package uploader

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeSlack serves the workspace page (with the current xoxc token) and the
// API. api gets the token the caller sent and the parsed request.
type fakeSlack struct {
	token     string
	pageHits  int
	cookieGot string
	api       func(token string, r *http.Request) any
}

func (f *fakeSlack) server(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			f.pageHits++
			if c, err := r.Cookie("d"); err == nil {
				f.cookieGot = c.Value
			}
			if f.token == "" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = fmt.Fprint(w, "<html>sign in</html>")
				return
			}
			_, _ = fmt.Fprintf(w, `<script>var boot = {"api_token":"%s"};</script>`, f.token)
			return
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		_ = json.NewEncoder(w).Encode(f.api(r.FormValue("token"), r))
	}))
}

func newTestSession(url string) *Session {
	s := NewSession("xoxd-cookie", "testteam")
	s.BaseURL = url
	return s
}

func TestSessionToken_ReadsFromWorkspacePage(t *testing.T) {
	f := &fakeSlack{token: "xoxc-123-abc"}
	srv := f.server(t)
	defer srv.Close()

	s := newTestSession(srv.URL)
	tok, err := s.Token(false)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if tok != "xoxc-123-abc" {
		t.Errorf("token = %q", tok)
	}
	if f.cookieGot != "xoxd-cookie" {
		t.Errorf("cookie sent = %q", f.cookieGot)
	}
	// Cached on the second call.
	_, _ = s.Token(false)
	if f.pageHits != 1 {
		t.Errorf("page fetched %d times, want 1", f.pageHits)
	}
}

func TestSessionToken_ExpiredCookie(t *testing.T) {
	f := &fakeSlack{}
	srv := f.server(t)
	defer srv.Close()

	_, err := newTestSession(srv.URL).Token(false)
	if err == nil || !strings.Contains(err.Error(), "cookie may be expired") {
		t.Errorf("err = %v", err)
	}
}

func TestSessionCall_SendsTokenAndFields(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(token string, r *http.Request) any {
		if r.URL.Path != "/api/emoji.remove" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if token != "xoxc-1" {
			t.Errorf("token = %q", token)
		}
		if r.FormValue("name") != "wave" {
			t.Errorf("name = %q", r.FormValue("name"))
		}
		if got := r.Header.Get("Referer"); !strings.HasSuffix(got, "/customize/emoji") {
			t.Errorf("referer = %q", got)
		}
		return map[string]any{"ok": true}
	}
	srv := f.server(t)
	defer srv.Close()

	res, err := newTestSession(srv.URL).Call("emoji.remove", map[string]string{"name": "wave"}, nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !res.OK {
		t.Errorf("expected ok, got %+v", res)
	}
}

func TestSessionCall_RefetchesStaleTokenOnce(t *testing.T) {
	f := &fakeSlack{token: "xoxc-old"}
	calls := 0
	f.api = func(token string, r *http.Request) any {
		calls++
		if token != "xoxc-new" {
			return map[string]any{"ok": false, "error": "invalid_auth"}
		}
		return map[string]any{"ok": true}
	}
	srv := f.server(t)
	defer srv.Close()

	s := newTestSession(srv.URL)
	if _, err := s.Token(false); err != nil {
		t.Fatal(err)
	}
	f.token = "xoxc-new" // Slack rotated it

	res, err := s.Call("auth.test", nil, nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !res.OK {
		t.Errorf("expected ok after refetch, got %+v", res)
	}
	if calls != 2 || f.pageHits != 2 {
		t.Errorf("calls = %d, page hits = %d; want 2 and 2", calls, f.pageHits)
	}
}

func TestSessionCall_AuthErrorWhenTokenUnchanged(t *testing.T) {
	f := &fakeSlack{token: "xoxc-same"}
	calls := 0
	f.api = func(string, *http.Request) any {
		calls++
		return map[string]any{"ok": false, "error": "invalid_auth"}
	}
	srv := f.server(t)
	defer srv.Close()

	res, err := newTestSession(srv.URL).Call("auth.test", nil, nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if res.OK || res.Error != "invalid_auth" {
		t.Errorf("res = %+v", res)
	}
	if !IsAuthError(res.Error) {
		t.Error("invalid_auth should be an auth error")
	}
	if calls != 1 {
		t.Errorf("api calls = %d, want 1 (same token isn't retried)", calls)
	}
}

func TestSessionAuthTest(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(string, *http.Request) any {
		return map[string]any{
			"ok": true, "user": "pat", "user_id": "U1",
			"team": "Example", "team_id": "T1", "url": "https://example.slack.com/",
		}
	}
	srv := f.server(t)
	defer srv.Close()

	who, err := newTestSession(srv.URL).AuthTest()
	if err != nil {
		t.Fatalf("auth.test: %v", err)
	}
	if who.User != "pat" || who.Team != "Example" || who.URL != "https://example.slack.com/" {
		t.Errorf("who = %+v", who)
	}
}

func TestSessionAuthTest_Failure(t *testing.T) {
	f := &fakeSlack{token: "xoxc-1"}
	f.api = func(string, *http.Request) any { return map[string]any{"ok": false, "error": "account_inactive"} }
	srv := f.server(t)
	defer srv.Close()

	_, err := newTestSession(srv.URL).AuthTest()
	if err == nil || !strings.Contains(err.Error(), "account_inactive") {
		t.Errorf("err = %v", err)
	}
}

func TestSession_KeepsRenewedCookie(t *testing.T) {
	var cookiesSeen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Cookie("d")
		cookiesSeen = append(cookiesSeen, c.Value)
		if r.URL.Path == "/" {
			http.SetCookie(w, &http.Cookie{Name: "d", Value: "xoxd-renewed", Path: "/", Domain: ".slack.com"})
			_, _ = fmt.Fprint(w, `"api_token":"xoxc-1"`)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer srv.Close()

	s := newTestSession(srv.URL)
	var renewed []string
	s.OnRenew = func(c string) { renewed = append(renewed, c) }

	if _, err := s.Call("auth.test", nil, nil); err != nil {
		t.Fatal(err)
	}
	if s.Cookie != "xoxd-renewed" {
		t.Errorf("cookie = %q", s.Cookie)
	}
	if len(renewed) != 1 || renewed[0] != "xoxd-renewed" {
		t.Errorf("OnRenew got %v", renewed)
	}
	// The page was read with the old cookie; the API call used the new one.
	if len(cookiesSeen) != 2 || cookiesSeen[0] != "xoxd-cookie" || cookiesSeen[1] != "xoxd-renewed" {
		t.Errorf("cookies seen = %v", cookiesSeen)
	}
}

func TestSession_IgnoresClearedOrSameCookie(t *testing.T) {
	for _, header := range []string{
		"d=xoxd-cookie; Path=/",
		"d=; Path=/",
		"d=deleted; Path=/",
		"d=xoxd-x; Max-Age=0",
		"d=xoxd-x; Expires=Thu, 01 Jan 1970 00:00:00 GMT",
		"d-s=1700000000; Path=/",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Set-Cookie", header)
			_, _ = fmt.Fprint(w, `"api_token":"xoxc-1"`)
		}))
		s := newTestSession(srv.URL)
		s.OnRenew = func(c string) { t.Errorf("%q: OnRenew(%q) called", header, c) }
		if _, err := s.Token(false); err != nil {
			t.Fatal(err)
		}
		if s.Cookie != "xoxd-cookie" {
			t.Errorf("%q: cookie = %q", header, s.Cookie)
		}
		srv.Close()
	}
}
