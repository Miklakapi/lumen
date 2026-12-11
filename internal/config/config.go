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
}

func validate(cfg Config) error {
	if cfg.Kiosk != nil {
		if err := validateURL(cfg.Kiosk.URL); err != nil {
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

	return nil
}

func validateTime(name, value string) error {
	if _, err := time.Parse("15:04", value); err != nil {
		return fmt.Errorf("config: %s must be HH:MM (got: %q)", name, value)
	}

	return nil
}

func validateURL(address string) error {
	if address == "" {
		return errors.New("config: kiosk.url is required")
	}

	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("config: kiosk.url must be an http or https URL (got: %s)", address)
	}

	return nil
}
