package kiosk

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/Miklakapi/lumen/internal/systemd"
)

// Remove deletes everything Lumen created for the user.
func Remove() (removed []string, err error) {
	p, err := userPaths()
	if err != nil {
		return nil, err
	}

	if exists(p.unit(targetUnit)) {
		// Services follow the target, because they are PartOf it.
		if _, err := systemd.Run("stop", targetUnit); err != nil {
			return nil, err
		}
	}

	state := []string{p.maintenance, p.guard}
	for _, path := range append(p.managedFiles(), state...) {
		if !slices.Contains(state, path) && foreign(path) {
			continue
		}

		err := os.Remove(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return removed, err
		}
		removed = append(removed, path)
	}

	// The directory is only removed when empty.
	_ = os.Remove(filepath.Dir(p.maintenance))

	_, err = systemd.Run("daemon-reload")

	return removed, err
}
