package kiosk

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/systemd"
)

type Result struct {
	Changed     []string // Files written or removed.
	Session     bool     // Without a desktop session nothing is started.
	Maintenance bool     // In maintenance mode nothing is started.
}

// Apply makes the system match the configuration. Running it again changes nothing.
func Apply(cfg config.Config, configPath string) (Result, error) {
	var result Result

	// Asking systemd first stops here, before any file is written, when it cannot be used.
	wayland, err := systemd.WaylandDisplay()
	if err != nil {
		return result, err
	}
	result.Session = wayland != ""

	p, err := userPaths()
	if err != nil {
		return result, err
	}
	result.Maintenance = exists(p.maintenance)

	files, err := desiredFiles(cfg, configPath, p)
	if err != nil {
		return result, err
	}

	changed := map[string]bool{}
	for _, path := range p.managedFiles() {
		if files[path] == "" && foreign(path) {
			continue
		}

		// A service has to be stopped before its file disappears.
		name := filepath.Base(path)
		if files[path] == "" && exists(path) && filepath.Dir(path) == p.units {
			if _, err := systemd.Run("stop", name); err != nil {
				return result, err
			}
		}

		ok, err := sync(path, files[path])
		if err != nil {
			return result, err
		}
		if ok {
			result.Changed = append(result.Changed, path)
			changed[name] = true
		}
	}

	if _, err := systemd.Run("daemon-reload"); err != nil {
		return result, err
	}

	if !result.Session {
		return result, nil
	}

	if err := applyDisplay(cfg); err != nil {
		return result, err
	}

	if result.Maintenance {
		return result, nil
	}

	if _, err := systemd.Run("start", targetUnit); err != nil {
		return result, err
	}

	for _, unit := range []string{idleUnit, rebootTimerUnit, restartTimerUnit, guardTimerUnit, kioskUnit} {
		if files[p.unit(unit)] == "" {
			continue
		}
		// "start" does nothing for a running unit, so a changed one is restarted.
		action := "start"
		if changed[unit] {
			action = "restart"
		}
		if _, err := systemd.Run(action, unit); err != nil {
			return result, err
		}
	}

	if cfg.Kiosk == nil {
		return result, nil
	}

	return result, verify()
}

// SessionStart is run by the autostart entry after login.
func SessionStart(cfg config.Config) error {
	if err := systemd.ImportEnvironment(); err != nil {
		return err
	}

	// A broken screen setting must not keep the panel from starting.
	displayErr := applyDisplay(cfg)

	// Restart, so that nothing keeps the environment of a previous session.
	_, err := systemd.Run("restart", targetUnit)

	return errors.Join(displayErr, err)
}

func applyDisplay(cfg config.Config) error {
	if cfg.Display.HideKeyboard {
		// Closes a running one. It fails when there is none, which is fine.
		_ = exec.Command("pkill", "-x", "squeekboard").Run()
	}

	if cfg.Display.Resolution != "" || cfg.Display.Rotation != "" {
		if err := display.SetOutput(cfg.Display.Resolution, cfg.Display.Rotation); err != nil {
			return err
		}
	}

	if cfg.Display.Brightness == nil {
		return nil
	}

	backlight, err := display.Open()
	if err != nil {
		return err
	}

	if err := backlight.Set(*cfg.Display.Brightness); err != nil {
		return err
	}

	return RestartIdle()
}

// sync writes or removes a file and reports whether anything changed.
func sync(path, content string) (bool, error) {
	if content == "" {
		err := os.Remove(path)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return err == nil, err
	}

	current, err := os.ReadFile(path)
	if err == nil && bytes.Equal(current, []byte(content)) {
		return false, nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}

	return true, os.WriteFile(path, []byte(content), 0o644)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
