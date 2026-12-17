package kiosk

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Miklakapi/byteflow"

	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/systemd"
)

const cgroupRoot = "/sys/fs/cgroup"

// What the guard remembers between runs, so it needs no daemon.
type guardState struct {
	Exceeded  time.Time `json:"exceeded,omitzero"`  // When the memory went over the limit.
	Restarted time.Time `json:"restarted,omitzero"` // When the guard last restarted the kiosk.
}

// Guard restarts the browser once it has kept too much memory for too long.
// A timer runs it, and every run makes one decision.
func Guard(cfg config.Config) error {
	g := cfg.Guard
	if g == nil {
		return nil
	}

	p, err := userPaths()
	if err != nil {
		return err
	}
	if exists(p.maintenance) {
		return nil
	}

	used, err := kioskMemory()
	if err != nil {
		return err
	}

	state := readGuardState(p.guard)
	now := time.Now()

	if used < byteflow.Size(g.Limit) {
		state.Exceeded = time.Time{}
		return writeGuardState(p.guard, state)
	}

	if state.Exceeded.IsZero() {
		state.Exceeded = now
		return writeGuardState(p.guard, state)
	}

	// Restarting a lit screen would be seen, so it waits for the dimming.
	waiting := now.Sub(state.Exceeded) < g.For ||
		now.Sub(state.Restarted) < g.Cooldown ||
		(cfg.Idle != nil && !display.Dimmed())
	if waiting {
		return nil
	}

	slog.Info("restarting the kiosk, it uses too much memory",
		"memory", used, "limit", byteflow.Size(g.Limit), "over_for", now.Sub(state.Exceeded).Round(time.Second))

	// Saved first, so a restart that fails is not repeated before the cooldown ends.
	if err := writeGuardState(p.guard, guardState{Restarted: now}); err != nil {
		return err
	}

	return Start("restart", cfg)
}

// kioskMemory is the proportional memory of the browser processes, in RAM and in swap,
// so swapping does not hide a leak. Memory shared between them is counted once,
// which the RSS of each process would not do.
// The memory controller of cgroups is not delegated to user services, so this sums by hand.
func kioskMemory() (byteflow.Size, error) {
	unit, err := systemd.Show(kioskUnit)
	if err != nil {
		return 0, err
	}
	group := unit["ControlGroup"]
	if group == "" {
		return 0, nil
	}

	procs, err := os.ReadFile(filepath.Join(cgroupRoot, group, "cgroup.procs"))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	var total byteflow.Size
	for _, pid := range strings.Fields(string(procs)) {
		total += proportionalMemory(pid)
	}

	return total, nil
}

// proportionalMemory is zero for a process that ended in the meantime.
func proportionalMemory(pid string) byteflow.Size {
	data, err := os.ReadFile(filepath.Join("/proc", pid, "smaps_rollup"))
	if err != nil {
		return 0
	}

	return parseSmapsRollup(string(data))
}

func parseSmapsRollup(data string) byteflow.Size {
	var total byteflow.Size
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && (fields[0] == "Pss:" || fields[0] == "SwapPss:") {
			kibibytes, _ := strconv.ParseInt(fields[1], 10, 64)
			total += byteflow.Size(kibibytes) * byteflow.KiB
		}
	}

	return total
}

// A missing or broken file means nothing is remembered.
func readGuardState(path string) guardState {
	var state guardState

	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &state)
	}

	return state
}

func writeGuardState(path string, state guardState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
