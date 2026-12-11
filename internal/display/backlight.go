package display

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Miklakapi/lumen/internal/systemd"
)

const backlightRoot = "/sys/class/backlight"

type Backlight struct {
	path    string
	current int
	max     int
}

// Open finds the only backlight of the panel.
func Open() (Backlight, error) {
	paths, err := filepath.Glob(filepath.Join(backlightRoot, "*"))
	if err != nil {
		return Backlight{}, err
	}
	if len(paths) != 1 {
		return Backlight{}, fmt.Errorf("display: expected one backlight in %s, found %d", backlightRoot, len(paths))
	}

	b := Backlight{path: filepath.Join(paths[0], "brightness")}

	if b.max, err = readNumber(filepath.Join(paths[0], "max_brightness")); err != nil {
		return Backlight{}, err
	}
	if b.current, err = readNumber(b.path); err != nil {
		return Backlight{}, err
	}

	return b, nil
}

func (b Backlight) Percent() int {
	return (b.current*100 + b.max/2) / b.max
}

// Writable reports whether brightness can be changed without sudo.
func (b Backlight) Writable() error {
	file, err := os.OpenFile(b.path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return file.Close()
}

// Set changes the brightness and forgets any value saved by Dim.
func (b Backlight) Set(percent int) error {
	if err := b.write(b.raw(percent)); err != nil {
		return err
	}
	return forget()
}

// Dim lowers the brightness and remembers the previous one for Restore.
func (b Backlight) Dim(percent int) error {
	if b.current <= b.raw(percent) {
		return nil
	}

	if err := os.WriteFile(savedPath(), []byte(strconv.Itoa(b.current)), 0o600); err != nil {
		return err
	}

	return b.write(b.raw(percent))
}

// Dimmed reports whether Dim has lowered the brightness and Restore has not brought it back.
func Dimmed() bool {
	_, err := os.Stat(savedPath())
	return err == nil
}

// Restore brings back the brightness from before Dim.
func (b Backlight) Restore() error {
	value, err := readNumber(savedPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	if err := b.write(value); err != nil {
		return err
	}

	return forget()
}

func (b Backlight) raw(percent int) int {
	value := (b.max*percent + 50) / 100
	// A small percent must not turn the screen off.
	if percent > 0 && value == 0 {
		return 1
	}
	return value
}

func (b Backlight) write(value int) error {
	if err := os.WriteFile(b.path, []byte(strconv.Itoa(value)), 0o644); err != nil {
		return fmt.Errorf("display: set brightness (is the user in the video group?): %w", err)
	}
	return nil
}

// The saved value is kept in memory, so a reboot starts with a clean state.
// A variable, so tests can use a temporary file.
var savedPath = func() string {
	return filepath.Join(systemd.RuntimeDir(), "lumen.brightness")
}

func forget() error {
	err := os.Remove(savedPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func readNumber(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("display: %w", err)
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}
