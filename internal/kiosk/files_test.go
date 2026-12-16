package kiosk

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/byteflow"

	"github.com/Miklakapi/lumen/internal/config"
)

func TestHideKeyboard(t *testing.T) {
	p := paths{autostart: t.TempDir()}

	for _, hide := range []bool{true, false} {
		cfg := config.Config{Display: config.DisplayConfig{HideKeyboard: hide}}
		files, err := desiredFiles(cfg, "/etc/lumen.yaml", p)
		if err != nil {
			t.Fatal(err)
		}
		if got := files[p.keyboardEntry()] != ""; got != hide {
			t.Errorf("hide_keyboard %v: entry wanted = %v", hide, got)
		}
	}
}

func TestKioskRestart(t *testing.T) {
	p := paths{units: t.TempDir(), autostart: t.TempDir()}
	_, err := findFirefox()
	if err != nil {
		t.Skip(err)
	}

	for _, restart := range []string{"03:00", ""} {
		cfg := config.Config{Kiosk: &config.KioskConfig{URL: "http://panel.local", Restart: restart}}
		files, err := desiredFiles(cfg, "/etc/lumen.yaml", p)
		if err != nil {
			t.Fatal(err)
		}
		if got := files[p.unit(restartTimerUnit)] != ""; got != (restart != "") {
			t.Errorf("restart %q: timer wanted = %v", restart, got)
		}
	}
}

// A file the user made by hand must survive apply and remove.
func TestForeign(t *testing.T) {
	path := filepath.Join(t.TempDir(), "squeekboard.desktop")
	if foreign(path) {
		t.Error("a missing file is not foreign")
	}

	for content, want := range map[string]bool{keyboardFile: false, "[Desktop Entry]\n": true} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if foreign(path) != want {
			t.Errorf("foreign(%q) = %v", content, !want)
		}
	}
}

// A mistake here does not fail loudly, the service just gets a different value.
func TestUnitArgument(t *testing.T) {
	tests := []struct{ value, want string }{
		{"http://panel.local:8123", `"http://panel.local:8123"`},
		{"http://x/?q=a%20b", `"http://x/?q=a%%20b"`},
		{"http://x/$HOME", `"http://x/$$HOME"`},
		{`say "hi" \o/`, `"say \"hi\" \\o/"`},
	}

	for _, test := range tests {
		if got := unitArgument(test.value); got != test.want {
			t.Errorf("unitArgument(%q) = %s, want %s", test.value, got, test.want)
		}
	}
}

func TestShellArgument(t *testing.T) {
	for _, value := range []string{"/etc/lumen.yaml", "/tmp/my panel.yaml", "it's $HOME `id`; true"} {
		// The shell has to see exactly the original value.
		got, err := exec.Command("sh", "-c", "printf %s "+shellArgument(value)).Output()
		if err != nil || string(got) != value {
			t.Errorf("%q became %q (%v)", value, got, err)
		}
	}
}

func TestGuardTimer(t *testing.T) {
	p := paths{units: t.TempDir(), autostart: t.TempDir()}
	if _, err := findFirefox(); err != nil {
		t.Skip(err)
	}

	cfg := config.Config{
		Kiosk: &config.KioskConfig{URL: "http://panel.local"},
		Guard: &config.GuardConfig{Interval: 5 * time.Minute},
	}
	files, err := desiredFiles(cfg, "/etc/lumen.yaml", p)
	if err != nil {
		t.Fatal(err)
	}

	if timer := files[p.unit(guardTimerUnit)]; !strings.Contains(timer, "OnUnitActiveSec=300s") {
		t.Errorf("timer lacks the interval:\n%s", timer)
	}
}

func TestParseSmapsRollup(t *testing.T) {
	data := `Rss:     800 kB
Pss:     500 kB
Pss_Anon: 400 kB
Swap:    350 kB
SwapPss: 300 kB
`
	if got := parseSmapsRollup(data); got != 800*byteflow.KiB {
		t.Errorf("got %v, want RAM and swap summed to 800 KiB", got)
	}
}

func TestGuardState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "guard")

	if state := readGuardState(path); !state.Exceeded.IsZero() || !state.Restarted.IsZero() {
		t.Errorf("a missing file remembered %+v", state)
	}

	want := guardState{Exceeded: time.Now().Add(-time.Hour).Round(0)}
	if err := writeGuardState(path, want); err != nil {
		t.Fatal(err)
	}
	if got := readGuardState(path); !got.Exceeded.Equal(want.Exceeded) || !got.Restarted.IsZero() {
		t.Errorf("read %+v, wrote %+v", got, want)
	}

	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if state := readGuardState(path); !state.Exceeded.IsZero() {
		t.Errorf("a broken file remembered %+v", state)
	}
}
