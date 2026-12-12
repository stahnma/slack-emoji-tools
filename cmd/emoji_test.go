package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var gifBytes = []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")

func TestReadImage_URL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(gifBytes)
	}))
	defer srv.Close()

	data, err := readImage(srv.Client(), srv.URL+"/emoji/download")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, gifBytes) {
		t.Errorf("got %q, want %q", data, gifBytes)
	}

	if _, err := readImage(srv.Client(), srv.URL+"/missing"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("want a 404 error, got %v", err)
	}
}

func TestReadImage_TooBig(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, maxDownloadBytes+1))
	}))
	defer srv.Close()

	if _, err := readImage(srv.Client(), srv.URL); err == nil {
		t.Fatal("expected an error for an oversized download")
	}
}

func TestReadImage_File(t *testing.T) {
	p := filepath.Join(t.TempDir(), "e.gif")
	if err := os.WriteFile(p, gifBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := readImage(nil, p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, gifBytes) {
		t.Errorf("got %q, want %q", data, gifBytes)
	}
}
