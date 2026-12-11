package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func load(t *testing.T, content string) (Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lumen.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

func TestMissingSectionsAreOff(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Kiosk != nil || cfg.Idle != nil || cfg.Reboot != nil || cfg.Log != nil || cfg.Guard != nil || cfg.Display.Brightness != nil {
		t.Errorf("empty file turned something on: %+v", cfg)
	}
}

func TestZeroBrightnessIsKept(t *testing.T) {
	cfg, err := load(t, "display:\n  brightness: 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Display.Brightness == nil || *cfg.Display.Brightness != 0 {
		t.Errorf("brightness: 0 was lost")
	}
}

func TestPackagedConfigIsValid(t *testing.T) {
	if _, err := Load("../../packaging/debian/lumen.yaml"); err != nil {
		t.Fatal(err)
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		content string
		valid   bool
	}{
		{"kiosk:\n  url: https://example.org\n", true},
		{"kiosk:\n  url: example.org\n", false},
		{"kiosk: {}\n", false},
		{"kiosk:\n  urll: https://example.org\n", false},
		{"display:\n  brightness: 101\n", false},
		{"display:\n  rotation: 45\n", false},
		{"display:\n  resolution: 1920x1080\n", true},
		{"display:\n  resolution: 1920x1080@59.94\n", true},
		{"display:\n  resolution: 1080p\n", false},
		{"idle:\n  timeout: 90s\n", true},
		{"idle:\n  brightness: 10\n", false},
		{"reboot:\n  time: \"23:30\"\n", true},
		{"reboot:\n  time: \"24:00\"\n", false},
		{"kiosk:\n  url: https://example.org\n  restart: \"03:00\"\n", true},
		{"kiosk:\n  url: https://example.org\n  restart: \"3am\"\n", false},
		{"log:\n  level: warn\n", true},
		{"log:\n  level: loud\n", false},
		{"log:\n  loki:\n    url: https://loki.example/loki/api/v1/push\n", true},
		{"log:\n  loki:\n    url: loki.example\n", false},
		{"log:\n  loki: {}\n", false},
		{"log:\n  loki:\n    url: https://loki.example\n    timeout: -1s\n", false},
		{"log:\n  loki:\n    url: https://loki.example\n    basic_auth:\n      password: x\n", false},
		{"kiosk:\n  url: https://example.org\nguard:\n  limit: 1500MiB\n", true},
		{"kiosk:\n  url: https://example.org\nguard:\n  limit: 1.5GiB\n  for: 30m\n  interval: 1m\n  cooldown: 0s\n", true},
		{"kiosk:\n  url: https://example.org\nguard:\n  limit: 1500Mi\n", false},
		{"kiosk:\n  url: https://example.org\nguard: {}\n", false},
		{"kiosk:\n  url: https://example.org\nguard:\n  limit: 1GiB\n  interval: -5m\n", false},
		{"guard:\n  limit: 1GiB\n", false},
		{"kiosk:\n  url: https://example.org\n  restart: \"03:00\"\nreboot:\n  time: \"00:00\"\n", false},
	}

	for _, test := range tests {
		if _, err := load(t, test.content); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.content, test.valid, err)
		}
	}
}

func TestLogSurvivesMistakesElsewhere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lumen.yaml")
	content := "kiosk:\n  urll: x\nlog:\n  loki:\n    url: https://loki.example\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	log := Log(path)
	if log == nil || log.Loki == nil || log.Level != "warn" || log.Loki.Timeout != 3*time.Second {
		t.Errorf("Log() = %+v", log)
	}
}

func TestGuardDefaults(t *testing.T) {
	cfg, err := load(t, "kiosk:\n  url: https://example.org\nguard:\n  limit: 1GiB\n")
	if err != nil {
		t.Fatal(err)
	}

	g := cfg.Guard
	if g.Limit != 1<<30 || g.For != time.Hour || g.Interval != 5*time.Minute || g.Cooldown != 6*time.Hour {
		t.Errorf("guard = %+v", g)
	}
}
