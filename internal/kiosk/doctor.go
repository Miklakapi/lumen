package kiosk

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strconv"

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

	if log := cfg.Log; log != nil && log.Loki != nil && log.Loki.BasicAuth != nil {
		add("configuration is private", checkPrivate(configPath))
	}

	_, err = findFirefox()
	add("firefox", err)
	for _, name := range []string{"swayidle", "slurp", "wlr-randr", "wlrctl"} {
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
		if err = backlight.Writable(); errors.Is(err, fs.ErrPermission) {
			err = backlightAccess(err)
		}
	}
	add("backlight", err)

	add("automatic login", checkAutologin())

	p, err := userPaths()
	if err != nil {
		add("home directory", err)
		return checks
	}

	add("system matches configuration", checkFiles(cfg, configPath, p))

	return checks
}

// The brightness file is normally writable by the video group.
func backlightAccess(cause error) error {
	group, err := user.LookupGroup("video")
	if err != nil {
		return fmt.Errorf("%w (there is no video group)", cause)
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return cause
	}
	groups, err := os.Getgroups()
	if err != nil {
		return cause
	}

	if !slices.Contains(groups, gid) {
		return fmt.Errorf("%w (run: sudo usermod -aG video $USER, then log in again)", cause)
	}

	return fmt.Errorf("%w (the video group cannot write it, a udev rule is needed)", cause)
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

// The password of Loki is in the file, which the panel user has to read.
func checkPrivate(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0o004 != 0 {
		return fmt.Errorf("everyone can read the password, run: sudo chown root:$USER %s && sudo chmod 640 %s", path, path)
	}
	return nil
}

func checkFiles(cfg config.Config, configPath string, p paths) error {
	files, err := desiredFiles(cfg, configPath, p)
	if err != nil {
		return err
	}

	for _, path := range p.managedFiles() {
		if files[path] == "" && foreign(path) {
			continue
		}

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
