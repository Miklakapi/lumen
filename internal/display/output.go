package display

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Miklakapi/lumen/internal/systemd"
)

type output struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Transform string `json:"transform"`
	Modes     []mode `json:"modes"`
}

type mode struct {
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Refresh float64 `json:"refresh"`
	Current bool    `json:"current"`
}

// SetOutput changes the resolution and rotation of the panel's screen.
// An empty value is left as it is.
func SetOutput(resolution, rotation string) error {
	cmd, err := systemd.WaylandCommand("wlr-randr", "--json")
	if err != nil {
		return err
	}
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("display: wlr-randr: %w", err)
	}

	var outputs []output
	if err := json.Unmarshal(data, &outputs); err != nil {
		return fmt.Errorf("display: wlr-randr: %w", err)
	}

	for _, o := range outputs {
		args := outputArgs(o, resolution, rotation)
		if !o.Enabled || len(args) == 0 {
			continue
		}

		cmd, err := systemd.WaylandCommand("wlr-randr", append([]string{"--output", o.Name}, args...)...)
		if err != nil {
			return err
		}
		if message, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("display: set %s: %w: %s", o.Name, err, strings.TrimSpace(string(message)))
		}
	}

	return nil
}

// outputArgs returns only what differs from the current state of the screen.
func outputArgs(o output, resolution, rotation string) []string {
	var args []string

	if resolution != "" && !o.uses(resolution) {
		// wlr-randr wants the unit after the refresh rate.
		if strings.Contains(resolution, "@") {
			resolution += "Hz"
		}
		args = append(args, "--mode", resolution)
	}

	if rotation != "" && rotation != o.Transform {
		args = append(args, "--transform", rotation)
	}

	return args
}

func (o output) uses(resolution string) bool {
	size, refresh, hasRefresh := strings.Cut(resolution, "@")

	for _, m := range o.Modes {
		if !m.Current {
			continue
		}
		if size != fmt.Sprintf("%dx%d", m.Width, m.Height) {
			return false
		}
		if !hasRefresh {
			return true
		}
		// Screens report values like 59.94 for 60.
		wanted, err := strconv.ParseFloat(refresh, 64)
		return err == nil && math.Abs(m.Refresh-wanted) < 0.5
	}

	return false
}
