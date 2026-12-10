package kiosk

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/systemd"
)

type Check struct {
	Name string
	Err  error
}

// Doctor checks what the panel needs. It never changes anything.
func Doctor(configPath string) []Check {
	var checks []Check
	add := func(name string, err error) {
		checks = append(checks, Check{name, err})
	}

	cfg, err := config.Load(configPath)
	add("configuration "+configPath, err)
	if err != nil {
		return checks
	}

	_, err = findFirefox()
	add("firefox", err)
	for _, name := range []string{"swayidle", "wlr-randr", "wlrctl"} {
		_, err := exec.LookPath(name)
		add(name, err)
	}

	wayland, err := systemd.WaylandDisplay()
	if err == nil && wayland == "" {
		err = errors.New("log in to the desktop on the panel")
	}
	add("desktop session", err)

	backlight, err := display.Open()
	if err == nil {
		err = backlight.Writable()
	}
	add("backlight", err)

	add("automatic login", checkAutologin())

	p, err := userPaths()
	if err != nil {
		add("home directory", err)
		return checks
	}

	err = nil
	if old := conflicts(cfg, p); len(old) > 0 {
		err = errors.New(strings.Join(old, ", ") + ", run: lumen migrate")
	}
	add("no old setup", err)

	add("system matches configuration", checkFiles(cfg, configPath, p))

	return checks
}

// Raspberry Pi OS logs in through lightdm. Other login managers are not checked.
func checkAutologin() error {
	data, err := os.ReadFile("/etc/lightdm/lightdm.conf")
	if err != nil {
		return nil
	}
	if !bytes.Contains(data, []byte("\nautologin-user=")) {
		return errors.New("turn it on with: sudo raspi-config")
	}
	return nil
}

func checkFiles(cfg config.Config, configPath string, p paths) error {
	files, err := desiredFiles(cfg, configPath, p)
	if err != nil {
		return err
	}

	for _, path := range p.managedFiles() {
		current, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if string(current) != files[path] {
			return errors.New("run: lumen apply")
		}
	}

	return nil
}
