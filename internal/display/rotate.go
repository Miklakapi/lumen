package display

import (
	"encoding/json"
	"fmt"

	"github.com/Miklakapi/lumen/internal/systemd"
)

type output struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Transform string `json:"transform"`
}

// Rotate turns the panel's screen. It does nothing when it is already turned.
func Rotate(rotation string) error {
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
		if !o.Enabled || o.Transform == rotation {
			continue
		}

		cmd, err := systemd.WaylandCommand("wlr-randr", "--output", o.Name, "--transform", rotation)
		if err != nil {
			return err
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("display: rotate %s: %w", o.Name, err)
		}
	}

	return nil
}
