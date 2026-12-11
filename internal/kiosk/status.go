package kiosk

import (
	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/systemd"
)

// Report is a stable contract for "lumen status --json".
type Report struct {
	Healthy     bool   `json:"healthy"`
	Session     bool   `json:"session"`
	Maintenance bool   `json:"maintenance"`
	URL         string `json:"url"`
	Kiosk       string `json:"kiosk"` // systemd state or "off" when not configured.
	OnScreen    bool   `json:"on_screen"`
	Idle        string `json:"idle"`
	Brightness  *int   `json:"brightness"`
	Reboot      string `json:"reboot"`
	Restart     string `json:"restart"`
}

func Status(cfg config.Config) (Report, error) {
	report := Report{Kiosk: "off", Idle: "off"}

	wayland, err := systemd.WaylandDisplay()
	if err != nil {
		return report, err
	}
	report.Session = wayland != ""

	p, err := userPaths()
	if err != nil {
		return report, err
	}
	report.Maintenance = exists(p.maintenance)

	if cfg.Kiosk != nil {
		report.URL = cfg.Kiosk.URL
		report.Restart = cfg.Kiosk.Restart
		unit, err := systemd.Show(kioskUnit)
		if err != nil {
			return report, err
		}
		report.Kiosk = unit["ActiveState"]
		report.OnScreen = report.Session && onScreen()
	}

	if cfg.Idle != nil {
		unit, err := systemd.Show(idleUnit)
		if err != nil {
			return report, err
		}
		report.Idle = unit["ActiveState"]
	}

	if cfg.Reboot != nil {
		report.Reboot = cfg.Reboot.Time
	}

	if backlight, err := display.Open(); err == nil {
		percent := backlight.Percent()
		report.Brightness = &percent
	}

	// A kiosk stopped for maintenance is working as intended.
	report.Healthy = report.Maintenance || cfg.Kiosk == nil || (report.Kiosk == "active" && report.OnScreen)

	return report, nil
}
