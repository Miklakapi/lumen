package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/lumen/internal/cli"
	"github.com/Miklakapi/lumen/internal/config"
	"github.com/Miklakapi/lumen/internal/display"
	"github.com/Miklakapi/lumen/internal/kiosk"
	"github.com/Miklakapi/lumen/internal/version"
)

// Exit codes are used by scripts and monitoring, keep them stable.
const (
	exitError     = 1
	exitUsage     = 2
	exitUnhealthy = 3
	exitNoSession = 4
)

func main() {
	flags, err := cli.ParseFlags()
	if err != nil {
		reportError(err)
		os.Exit(exitUsage)
	}

	if flags.Version {
		fmt.Println(version.VersionString())
		return
	}

	os.Exit(start(flags))
}

// start runs the command and returns the exit code.
func start(flags cli.CLI) int {
	closeLogging := setupLogging(flags)
	defer closeLogging()

	err := run(flags)
	if err == nil {
		return 0
	}
	reportError(err)

	switch {
	case errors.Is(err, kiosk.ErrUnhealthy):
		return exitUnhealthy
	case errors.Is(err, kiosk.ErrNoSession):
		return exitNoSession
	default:
		return exitError
	}
}

func run(flags cli.CLI) error {
	// These commands work without a valid configuration.
	switch flags.Command {
	case "stop":
		return kiosk.Stop()
	case "screen":
		return switchScreen(flags.Args[0] == "on")
	case "brightness":
		return brightness(flags.Args)
	case "restore":
		return screen(true)
	case "doctor":
		return doctor(flags.ConfigPath)
	case "logs":
		return logs(flags.Follow)
	case "edit":
		return edit(flags.ConfigPath)
	case "remove":
		return remove()
	}

	cfg, err := config.Load(flags.ConfigPath)
	if err != nil {
		return err
	}

	switch flags.Command {
	case "apply":
		return apply(cfg, flags.ConfigPath)
	case "status":
		return status(cfg, flags.JSON)
	case "start", "restart":
		return kiosk.Start(flags.Command, cfg)
	case "maintenance":
		return kiosk.Maintenance(flags.Args[0] == "on", cfg, flags.ConfigPath)
	case "session-start":
		slog.Info("panel started", "version", version.VersionString())
		return kiosk.SessionStart(cfg)
	case "guard":
		return kiosk.Guard(cfg)
	case "dim":
		if cfg.Idle == nil {
			return nil
		}
		return dim(cfg.Idle.Brightness)
	}

	// "validate": loading the configuration was all there is to do.
	return nil
}

func apply(cfg config.Config, configPath string) error {
	result, err := kiosk.Apply(cfg, configPath)
	for _, path := range result.Changed {
		fmt.Println("changed:", path)
	}
	if err != nil {
		return err
	}

	switch {
	case !result.Session:
		fmt.Println("no desktop session, the panel starts at the next login")
	case result.Maintenance:
		fmt.Println("maintenance mode is on, nothing was started")
	default:
		fmt.Println("ok")
	}

	return nil
}

func status(cfg config.Config, asJSON bool) error {
	report, err := kiosk.Status(cfg)
	if err != nil {
		return err
	}

	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return err
		}
	} else {
		brightness := "unknown"
		if report.Brightness != nil {
			brightness = strconv.Itoa(*report.Brightness) + "%"
		}
		fmt.Println("session:    ", yesNo(report.Session))
		fmt.Println("maintenance:", yesNo(report.Maintenance))
		fmt.Println("kiosk:      ", report.Kiosk, report.URL)
		fmt.Println("on screen:  ", yesNo(report.OnScreen))
		fmt.Println("idle:       ", report.Idle)
		fmt.Println("brightness: ", brightness)
		fmt.Println("reboot:     ", report.Reboot)
		fmt.Println("restart:    ", report.Restart)
	}

	if !report.Healthy {
		return kiosk.ErrUnhealthy
	}

	return nil
}

func dim(percent int) error {
	backlight, err := display.Open()
	if err != nil {
		return err
	}

	if err := backlight.Dim(percent); err != nil {
		return err
	}

	return display.CatchNextTouch()
}

// switchScreen is what a person runs, "restore" is what swayidle runs after a touch.
func switchScreen(on bool) error {
	if err := screen(on); err != nil || !on {
		return err
	}

	return kiosk.RestartIdle()
}

func screen(on bool) error {
	backlight, err := display.Open()
	if err != nil {
		return err
	}

	if !on {
		return backlight.Dim(0)
	}

	if err := backlight.Restore(); err != nil {
		return err
	}

	// Nothing was saved, e.g. the screen was set to 0 by hand.
	if backlight, err = display.Open(); err != nil || backlight.Percent() > 0 {
		return err
	}

	return backlight.Set(100)
}

func brightness(args []string) error {
	backlight, err := display.Open()
	if err != nil {
		return err
	}

	if len(args) == 0 {
		fmt.Println(backlight.Percent())
		return nil
	}

	// Already checked by the cli package.
	percent, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}

	if err := backlight.Set(percent); err != nil {
		return err
	}

	return kiosk.RestartIdle()
}

func doctor(configPath string) error {
	failed := false
	for _, check := range kiosk.Doctor(configPath) {
		if check.Err != nil {
			failed = true
			fmt.Printf("fail  %s: %v\n", check.Name, check.Err)
			continue
		}
		fmt.Println("ok   ", check.Name)
	}

	if failed {
		return errors.New("doctor found problems")
	}

	return nil
}

// User services log to the system journal, which the panel user can read
// as a member of the adm or systemd-journal group.
func logs(follow bool) error {
	args := []string{"--no-pager", "--lines", "100"}
	for _, unit := range []string{"lumen-kiosk.service", "lumen-kiosk-restart.service", "lumen-guard.service", "lumen-idle.service", "lumen-reboot.service"} {
		args = append(args, "--user-unit", unit)
	}
	if follow {
		args = append(args, "--follow")
	}

	return runInTerminal("journalctl", args...)
}

func edit(configPath string) error {
	words := strings.Fields(config.Editor(configPath))
	if err := runInTerminal(words[0], append(words[1:], configPath)...); err != nil {
		return err
	}

	if _, err := config.Load(configPath); err != nil {
		return err
	}

	fmt.Println("configuration is valid, run: lumen apply")
	return nil
}

func remove() error {
	removed, err := kiosk.Remove()
	for _, path := range removed {
		fmt.Println("removed:", path)
	}
	return err
}

func runInTerminal(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

// Logs go to the journal, and to Loki unless a person ran the command in a terminal.
// The services and timers that apply creates are not run in one.
// The returned function sends the logs that still wait for Loki.
func setupLogging(flags cli.CLI) (closeLogging func()) {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stderr, nil)}
	closeLogging = func() {}

	var lokiErr error
	if log := config.Log(flags.ConfigPath); log != nil && log.Loki != nil && !inTerminal() {
		var level slog.Level
		_ = level.UnmarshalText([]byte(log.Level)) // Log returns only known levels.

		loki, err := lokislog.New(*log.Loki, "lumen", level)
		if err == nil {
			handlers = append(handlers, loki)
			closeLogging = loki.Close
		}
		lokiErr = err
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)).With("command", flags.Command))

	if lokiErr != nil {
		slog.Error("logs are not sent to Loki", "error", lokiErr)
	}

	return closeLogging
}

func inTerminal() bool {
	info, err := os.Stderr.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func reportError(err error) {
	if inTerminal() {
		fmt.Fprintln(os.Stderr, err)
	} else {
		slog.Error("command failed", "error", err)
	}
}
