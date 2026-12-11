package config

import "time"

// A missing section or option means the feature is off.
type Config struct {
	Editor  string        `yaml:"editor"` // Used by "lumen edit".
	Kiosk   *KioskConfig  `yaml:"kiosk"`
	Display DisplayConfig `yaml:"display"`
	Idle    *IdleConfig   `yaml:"idle"`
	Reboot  *RebootConfig `yaml:"reboot"`
}

type KioskConfig struct {
	URL     string `yaml:"url"`
	Restart string `yaml:"restart"` // HH:MM, restarts only the browser. Excludes "reboot".
}

type DisplayConfig struct {
	Brightness *int   `yaml:"brightness"` // Pointer, because 0 is a valid value.
	Rotation   string `yaml:"rotation"`
	Resolution string `yaml:"resolution"`

	HideKeyboard bool `yaml:"hide_keyboard"` // On-screen keyboard.
}

type IdleConfig struct {
	Timeout    time.Duration `yaml:"timeout"`
	Brightness int           `yaml:"brightness"`
}

// Nightly reboot of the whole system.
type RebootConfig struct {
	Time string `yaml:"time"`
}
