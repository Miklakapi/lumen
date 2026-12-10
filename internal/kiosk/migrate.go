package kiosk

import (
	"os"
	"path/filepath"

	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/systemd"
)

const oldTimer = "restart-firefox-kiosk.timer"

// conflicts lists files of the manual setup that would do the same job as Lumen.
func conflicts(cfg config.Config, p paths) []string {
	var found []string
	add := func(wanted bool, path string) {
		if wanted && exists(path) {
			found = append(found, path)
		}
	}

	add(cfg.Kiosk != nil, filepath.Join(p.autostart, "firefox-kiosk.desktop"))
	add(cfg.Idle != nil, filepath.Join(p.autostart, "screen-idle.desktop"))
	add(cfg.Reboot != nil, p.unit(oldTimer))

	return found
}

// Migrate moves the files of the manual setup aside and returns the backup directory.
func Migrate() (moved []string, backup string, err error) {
	p, err := userPaths()
	if err != nil {
		return nil, "", err
	}
	backup = filepath.Join(p.home, ".local", "state", "lumen", "old-setup")

	if exists(p.unit(oldTimer)) {
		if _, err := systemd.Run("disable", "--now", oldTimer); err != nil {
			return nil, backup, err
		}
	}

	for _, path := range []string{
		filepath.Join(p.autostart, "firefox-kiosk.desktop"),
		filepath.Join(p.autostart, "screen-idle.desktop"),
		p.unit(oldTimer),
		p.unit("restart-firefox-kiosk.service"),
		filepath.Join(p.home, ".screen-idle.sh"),
		filepath.Join(p.home, ".reboot-system.sh"),
	} {
		if !exists(path) {
			continue
		}
		if err := os.MkdirAll(backup, 0o700); err != nil {
			return moved, backup, err
		}
		if err := os.Rename(path, filepath.Join(backup, filepath.Base(path))); err != nil {
			return moved, backup, err
		}
		moved = append(moved, path)
	}

	if len(moved) > 0 {
		_, err = systemd.Run("daemon-reload")
	}

	return moved, backup, err
}
