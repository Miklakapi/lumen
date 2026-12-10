package systemd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ImportEnvironment passes the desktop session variables to systemd,
// so that services started later can open windows on the panel.
func ImportEnvironment() error {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return errors.New("systemd: WAYLAND_DISPLAY is not set, run this inside the desktop session")
	}

	args := []string{"import-environment"}
	for _, name := range []string{"WAYLAND_DISPLAY", "XDG_CURRENT_DESKTOP", "XDG_SESSION_TYPE"} {
		if os.Getenv(name) != "" {
			args = append(args, name)
		}
	}

	_, err := Run(args...)
	return err
}

// WaylandDisplay returns the display of the running desktop session,
// or an empty string when there is no session.
func WaylandDisplay() (string, error) {
	output, err := Run("show-environment")
	if err != nil {
		return "", err
	}

	display := properties(output)["WAYLAND_DISPLAY"]
	if display == "" {
		return "", nil
	}

	socket := display
	if !filepath.IsAbs(socket) {
		socket = filepath.Join(RuntimeDir(), socket)
	}

	// systemd keeps the variable after logout, but the socket disappears.
	if _, err := os.Stat(socket); err != nil {
		return "", nil
	}

	return display, nil
}

// WaylandCommand prepares a program that talks to the desktop, e.g. wlr-randr.
func WaylandCommand(name string, args ...string) (*exec.Cmd, error) {
	display, err := WaylandDisplay()
	if err != nil {
		return nil, err
	}
	if display == "" {
		return nil, errors.New("systemd: there is no desktop session")
	}

	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "XDG_RUNTIME_DIR="+RuntimeDir(), "WAYLAND_DISPLAY="+display)

	return cmd, nil
}

// Show returns properties of a unit, e.g. ActiveState.
func Show(unit string) (map[string]string, error) {
	output, err := Run("show", unit)
	if err != nil {
		return nil, err
	}
	return properties(output), nil
}

func properties(output string) map[string]string {
	values := map[string]string{}
	for line := range strings.SplitSeq(output, "\n") {
		if name, value, ok := strings.Cut(line, "="); ok {
			values[name] = value
		}
	}
	return values
}
