package display

import (
	"fmt"
	"os"

	"github.com/Miklakapi/lumen/internal/systemd"
)

// CatchNextTouch covers the screen with an invisible layer that takes one touch and
// disappears, so that waking the panel does not press anything on the page.
func CatchNextTouch() error {
	// slurp is made for selecting a point, here both of its colors are transparent.
	cmd, err := systemd.WaylandCommand("slurp", "-p", "-b", "00000000", "-c", "00000000")
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr

	// It is not waited for, so that swayidle can react to the touch.
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("display: slurp: %w", err)
	}

	return nil
}
