package systemd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Run executes "systemctl --user" and returns its output.
func Run(args ...string) (string, error) {
	if os.Getuid() == 0 {
		return "", errors.New("systemd: run lumen as the panel user, not as root")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...)

	// SSH and system services may not have these, so they are always set from the user ID.
	cmd.Env = append(os.Environ(),
		"XDG_RUNTIME_DIR="+RuntimeDir(),
		"DBUS_SESSION_BUS_ADDRESS=unix:path="+RuntimeDir()+"/bus",
	)

	var stderr strings.Builder
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("systemd: systemctl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}

	return string(output), nil
}

// RuntimeDir is a per user directory in memory, emptied on reboot.
func RuntimeDir() string {
	return fmt.Sprintf("/run/user/%d", os.Getuid())
}
