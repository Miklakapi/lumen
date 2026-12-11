package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// WIDTHxHEIGHT with an optional refresh rate, e.g. 1920x1080@60.
var resolutionPattern = regexp.MustCompile(`^[1-9][0-9]*x[1-9][0-9]*(@[1-9][0-9]*(\.[0-9]+)?)?$`)

func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}

	// Unknown fields are errors, so a typo does not silently turn a feature off.
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config: %w", err)
	}

	normalize(&cfg)

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Editor returns the editor chosen in the file. It ignores other mistakes,
// because "lumen edit" is how they get fixed.
func Editor(path string) string {
	var cfg Config

	data, err := os.ReadFile(path)
	if err == nil && yaml.Unmarshal(data, &cfg) == nil && strings.TrimSpace(cfg.Editor) != "" {
		return cfg.Editor
	}

	return "nano"
}

// Log returns the log settings of the file, or nil when there are none or they are wrong.
// It ignores other mistakes, so that a broken file can still be reported to Loki.
func Log(path string) *LogConfig {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	_ = yaml.Unmarshal(data, &cfg)

	normalize(&cfg)

	if validateLog(cfg.Log) != nil {
		return nil
	}

	return cfg.Log
}

func normalize(cfg *Config) {
	cfg.Display.Rotation = strings.ToLower(strings.TrimSpace(cfg.Display.Rotation))

	cfg.Display.Resolution = strings.ToLower(strings.TrimSpace(cfg.Display.Resolution))

	if cfg.Kiosk != nil {
		cfg.Kiosk.URL = strings.TrimSpace(cfg.Kiosk.URL)
		cfg.Kiosk.Restart = strings.TrimSpace(cfg.Kiosk.Restart)
	}

	if cfg.Reboot != nil {
		cfg.Reboot.Time = strings.TrimSpace(cfg.Reboot.Time)
	}

	if g := cfg.Guard; g != nil {
		g.For = orDefault(g.For, time.Hour)
		g.Interval = orDefault(g.Interval, 5*time.Minute)
		g.Cooldown = orDefault(g.Cooldown, 6*time.Hour)
	}

	if cfg.Log != nil {
		cfg.Log.Level = strings.ToLower(strings.TrimSpace(cfg.Log.Level))
		if cfg.Log.Level == "" {
			cfg.Log.Level = "warn"
		}

		if loki := cfg.Log.Loki; loki != nil {
			loki.URL = strings.TrimSpace(loki.URL)
			if loki.Timeout == 0 {
				loki.Timeout = 3 * time.Second
			}
		}
	}
}

func orDefault(value, fallback time.Duration) time.Duration {
	if value == 0 {
		return fallback
	}
	return value
}

func validate(cfg Config) error {
	if cfg.Kiosk != nil {
		if err := validateURL("kiosk.url", cfg.Kiosk.URL); err != nil {
			return err
		}

		if cfg.Kiosk.Restart != "" {
			if err := validateTime("kiosk.restart", cfg.Kiosk.Restart); err != nil {
				return err
			}
			if cfg.Reboot != nil {
				return errors.New("config: kiosk.restart and reboot cannot be used together")
			}
		}
	}

	if b := cfg.Display.Brightness; b != nil && (*b < 0 || *b > 100) {
		return fmt.Errorf("config: display.brightness must be between 0 and 100 (got: %d)", *b)
	}

	switch cfg.Display.Rotation {
	case "", "normal", "90", "180", "270":
	default:
		return fmt.Errorf("config: display.rotation must be one of: normal, 90, 180, 270 (got: %s)", cfg.Display.Rotation)
	}

	if r := cfg.Display.Resolution; r != "" && !resolutionPattern.MatchString(r) {
		return fmt.Errorf("config: display.resolution must look like 1920x1080 or 1920x1080@60 (got: %s)", r)
	}

	if cfg.Idle != nil {
		if cfg.Idle.Timeout < time.Second {
			return errors.New("config: idle.timeout must be at least 1s (e.g. 90s)")
		}
		if cfg.Idle.Brightness < 0 || cfg.Idle.Brightness > 100 {
			return fmt.Errorf("config: idle.brightness must be between 0 and 100 (got: %d)", cfg.Idle.Brightness)
		}
	}

	if cfg.Reboot != nil {
		if err := validateTime("reboot.time", cfg.Reboot.Time); err != nil {
			return err
		}
	}

	if err := validateGuard(cfg); err != nil {
		return err
	}

	return validateLog(cfg.Log)
}

func validateGuard(cfg Config) error {
	g := cfg.Guard
	if g == nil {
		return nil
	}

	if cfg.Kiosk == nil {
		return errors.New("config: guard needs the kiosk section")
	}
	if g.Limit <= 0 {
		return errors.New("config: guard.limit is required (e.g. 1500MiB)")
	}
	if g.For < 0 || g.Interval < time.Second || g.Cooldown < 0 {
		return errors.New("config: guard.for and guard.cooldown must not be negative, guard.interval must be at least 1s")
	}

	return nil
}

func validateLog(log *LogConfig) error {
	if log == nil {
		return nil
	}

	switch log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: log.level must be one of: debug, info, warn, error (got: %s)", log.Level)
	}

	loki := log.Loki
	if loki == nil {
		return nil
	}

	if err := validateURL("log.loki.url", loki.URL); err != nil {
		return err
	}
	if loki.Timeout < 0 {
		return errors.New("config: log.loki.timeout must be positive (e.g. 3s)")
	}
	if loki.BasicAuth != nil && loki.BasicAuth.Username == "" {
		return errors.New("config: log.loki.basic_auth.username is required")
	}

	return nil
}

func validateTime(name, value string) error {
	if _, err := time.Parse("15:04", value); err != nil {
		return fmt.Errorf("config: %s must be HH:MM (got: %q)", name, value)
	}

	return nil
}

func validateURL(name, address string) error {
	if address == "" {
		return fmt.Errorf("config: %s is required", name)
	}

	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("config: %s must be an http or https URL (got: %s)", name, address)
	}

	return nil
}
