package cli

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
)

type CLI struct {
	Command    string
	Args       []string
	ConfigPath string
	JSON       bool
	Follow     bool
	Version    bool
}

const usage = `Usage: lumen [flags] <command>

Panel:
  apply                   Apply the configuration and check that it works
  status                  Show what is running
  start | stop | restart  Control the kiosk
  maintenance on|off      Leave a normal desktop, also after a reboot

Screen:
  screen on|off           Turn the backlight on or off
  brightness [0-100]      Show or set brightness until the next apply

System:
  doctor                  Check what the panel needs
  logs                    Show logs
  edit                    Edit the configuration (needs sudo)
  validate                Check the configuration file
  migrate                 Move the old manual setup aside
  remove                  Remove what apply created, before uninstalling

Flags:
`

// Number of arguments each command accepts. "session-start", "dim" and "restore"
// are used by the files that apply generates.
var commands = map[string]struct{ min, max int }{
	"apply": {}, "status": {}, "start": {}, "stop": {}, "restart": {},
	"maintenance": {1, 1}, "screen": {1, 1}, "brightness": {0, 1},
	"doctor": {}, "logs": {}, "edit": {}, "validate": {}, "migrate": {}, "remove": {},
	"session-start": {}, "dim": {}, "restore": {},
}

func ParseFlags() (CLI, error) {
	var cfg CLI

	flag.StringVar(&cfg.ConfigPath, "config", "", "Path to YAML config file (default /etc/lumen.yaml)")
	flag.StringVar(&cfg.ConfigPath, "c", "", "Shorthand for --config")

	flag.BoolVar(&cfg.JSON, "json", false, "Print status as JSON")

	flag.BoolVar(&cfg.Follow, "follow", false, "Keep showing new logs")
	flag.BoolVar(&cfg.Follow, "f", false, "Shorthand for --follow")

	flag.BoolVar(&cfg.Version, "version", false, "Show version and exit")
	flag.BoolVar(&cfg.Version, "v", false, "Shorthand for --version")

	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usage)
		flag.PrintDefaults()
	}

	words := parseWords()
	if len(words) > 0 {
		cfg.Command = words[0]
		cfg.Args = words[1:]
	}

	if strings.TrimSpace(cfg.ConfigPath) == "" {
		cfg.ConfigPath = "/etc/lumen.yaml"
	}

	if err := validateFlags(cfg); err != nil {
		return CLI{}, err
	}

	return cfg, nil
}

// The flag package stops at the first word, so parsing is repeated
// to allow flags after a command, e.g. "lumen status --json".
func parseWords() []string {
	var words []string

	flag.Parse()
	for flag.NArg() > 0 {
		words = append(words, flag.Arg(0))
		// flag.CommandLine exits on error.
		_ = flag.CommandLine.Parse(flag.Args()[1:])
	}

	return words
}

func validateFlags(c CLI) error {
	if c.Version {
		if c.Command != "" {
			return errors.New("--version cannot be used with a command")
		}
		return nil
	}

	if c.Command == "" {
		return errors.New("missing command, see: lumen --help")
	}

	allowed, ok := commands[c.Command]
	if !ok {
		return fmt.Errorf("unknown command: %s, see: lumen --help", c.Command)
	}
	if len(c.Args) < allowed.min || len(c.Args) > allowed.max {
		return fmt.Errorf("wrong number of arguments for %s, see: lumen --help", c.Command)
	}

	switch c.Command {
	case "maintenance", "screen":
		if c.Args[0] != "on" && c.Args[0] != "off" {
			return fmt.Errorf("%s needs on or off", c.Command)
		}
	case "brightness":
		if len(c.Args) == 1 {
			if n, err := strconv.Atoi(c.Args[0]); err != nil || n < 0 || n > 100 {
				return errors.New("brightness must be between 0 and 100")
			}
		}
	}

	if c.JSON && c.Command != "status" {
		return errors.New("--json can be used only with status")
	}
	if c.Follow && c.Command != "logs" {
		return errors.New("--follow can be used only with logs")
	}

	return nil
}
