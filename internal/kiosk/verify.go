package kiosk

import (
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/Miklakapi/lumen/internal/systemd"
)

var ErrUnhealthy = errors.New("kiosk is not working")

const (
	startTimeout = 40 * time.Second
	stableFor    = 5 * time.Second
)

// verify waits until Firefox is on the screen and does not crash right away.
func verify() error {
	if _, err := exec.LookPath("wlrctl"); err != nil {
		return errors.New("kiosk: wlrctl is not installed, cannot check the screen")
	}

	deadline := time.Now().Add(startTimeout)
	for time.Now().Before(deadline) {
		before, ok, err := check()
		if err != nil {
			return err
		}

		if ok {
			time.Sleep(stableFor)
			after, ok, err := check()
			if err != nil {
				return err
			}
			if ok && after == before {
				return nil
			}
		}

		time.Sleep(time.Second)
	}

	return fmt.Errorf("%w: no fullscreen Firefox window after %s, see: lumen logs (is another Firefox already open?)", ErrUnhealthy, startTimeout)
}

// check returns the restart count and whether the service runs and has a window.
func check() (restarts string, ok bool, err error) {
	unit, err := systemd.Show(kioskUnit)
	if err != nil {
		return "", false, err
	}

	return unit["NRestarts"], unit["ActiveState"] == "active" && onScreen(), nil
}

func onScreen() bool {
	cmd, err := systemd.WaylandCommand("wlrctl", "toplevel", "find", "app_id:firefox", "state:fullscreen")
	if err != nil {
		return false
	}
	return cmd.Run() == nil
}
