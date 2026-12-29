package kiosk

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/systemd"
)

var ErrNoSession = errors.New("kiosk: there is no desktop session")

// Start runs "start" or "restart" on the kiosk and checks the result.
func Start(action string, cfg config.Config) error {
	if cfg.Kiosk == nil {
		return errors.New("kiosk: there is no kiosk section in the configuration")
	}

	p, err := userPaths()
	if err != nil {
		return err
	}
	if exists(p.maintenance) {
		return errors.New("kiosk: maintenance mode is on, run: lumen maintenance off")
	}
	if !exists(p.unit(kioskUnit)) {
		return errors.New("kiosk: not installed yet, run: lumen apply")
	}

	wayland, err := systemd.WaylandDisplay()
	if err != nil {
		return err
	}
	if wayland == "" {
		return ErrNoSession
	}

	if _, err := systemd.Run("start", targetUnit); err != nil {
		return err
	}
	if _, err := systemd.Run(action, kioskUnit); err != nil {
		return err
	}

	return verify()
}

// RestartIdle starts counting the idle time again. swayidle does not know the brightness,
// so a screen lit up without a touch would never be dimmed again.
func RestartIdle() error {
	p, err := userPaths()
	if err != nil {
		return err
	}
	if !exists(p.unit(idleUnit)) {
		return nil
	}

	_, err = systemd.Run("try-restart", idleUnit)

	return err
}

// Stop closes the browser until the next start or login.
func Stop() error {
	_, err := systemd.Run("stop", kioskUnit)
	return err
}

// Maintenance leaves a normal desktop. It survives a reboot.
func Maintenance(on bool, cfg config.Config, configPath string) error {
	p, err := userPaths()
	if err != nil {
		return err
	}

	if !on {
		if err := os.Remove(p.maintenance); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		_, err := Apply(cfg, configPath)
		return err
	}

	if err := os.MkdirAll(filepath.Dir(p.maintenance), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p.maintenance, nil, 0o644); err != nil {
		return err
	}

	for _, unit := range []string{kioskUnit, idleUnit} {
		if exists(p.unit(unit)) {
			if _, err := systemd.Run("stop", unit); err != nil {
				return err
			}
		}
	}

	backlight, err := display.Open()
	if err != nil {
		return err
	}

	return backlight.Restore()
}
