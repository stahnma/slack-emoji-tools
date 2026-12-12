package cmd

import (
	"testing"
	"time"

	"github.com/stahnma/slack-emoji-tools/internal/config"
)

func TestUploadSettings(t *testing.T) {
	d := config.Defaults{UploadDelay: "3s", AutoSuffix: true}
	cases := []struct {
		name                      string
		delayChanged, autoChanged bool
		flagDelay                 time.Duration
		flagAuto                  bool
		defaults                  config.Defaults
		wantDelay                 time.Duration
		wantAuto                  bool
	}{
		{"config defaults apply", false, false, time.Second, false, d, 3 * time.Second, true},
		{"flags win", true, true, 500 * time.Millisecond, false, d, 500 * time.Millisecond, false},
		{"no defaults", false, false, time.Second, false, config.Defaults{}, time.Second, false},
	}
	for _, c := range cases {
		delay, auto, err := uploadSettings(c.delayChanged, c.flagDelay, c.autoChanged, c.flagAuto, c.defaults)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if delay != c.wantDelay || auto != c.wantAuto {
			t.Errorf("%s: got %v %v, want %v %v", c.name, delay, auto, c.wantDelay, c.wantAuto)
		}
	}
}

func TestUploadSettings_BadDelay(t *testing.T) {
	_, _, err := uploadSettings(false, time.Second, false, false, config.Defaults{UploadDelay: "soon"})
	if err == nil {
		t.Fatal("expected an error for upload_delay: soon")
	}
}
