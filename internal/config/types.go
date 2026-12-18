package config

import (
	"time"

	"github.com/Miklakapi/byteflow"
	"github.com/Miklakapi/lokislog"
)

// A missing section or option means the feature is off.
type Config struct {
	Editor  string        `yaml:"editor"` // Used by "lumen edit".
	Kiosk   *KioskConfig  `yaml:"kiosk"`
	Display DisplayConfig `yaml:"display"`
	Idle    *IdleConfig   `yaml:"idle"`
	Reboot  *RebootConfig `yaml:"reboot"`
	Log     *LogConfig    `yaml:"log"`
	Guard   *GuardConfig  `yaml:"guard"`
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

// Only Loki is filtered by the level. The journal gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`
}

// Restarts the browser when it keeps too much memory for too long.
type GuardConfig struct {
	Limit    ByteSize      `yaml:"limit"`    // e.g. 1500MiB. Required.
	For      time.Duration `yaml:"for"`      // Default 1h.
	Interval time.Duration `yaml:"interval"` // How often memory is checked, default 5m.
	Cooldown time.Duration `yaml:"cooldown"` // Least time between restarts, default 6h.
}

// ByteSize is written with a unit, e.g. 1500MiB or 1.5GiB.
type ByteSize byteflow.Size

func (s *ByteSize) UnmarshalText(text []byte) error {
	size, err := byteflow.ParseSize(string(text))
	*s = ByteSize(size)
	return err
}
