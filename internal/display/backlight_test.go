package display

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeBacklight uses temporary files in place of /sys and /run.
func fakeBacklight(t *testing.T, current, max int) Backlight {
	t.Helper()
	dir := t.TempDir()

	original := savedPath
	savedPath = func() string { return filepath.Join(dir, "saved") }
	t.Cleanup(func() { savedPath = original })

	return Backlight{path: filepath.Join(dir, "brightness"), current: current, max: max}
}

// reload reads the value back, like the next lumen command would.
func reload(t *testing.T, b Backlight) Backlight {
	t.Helper()
	value, err := readNumber(b.path)
	if err != nil {
		t.Fatal(err)
	}
	b.current = value
	return b
}

func TestPercentToRaw(t *testing.T) {
	tests := []struct{ max, percent, raw int }{
		{31, 0, 0},
		{31, 1, 1}, // Must not turn the screen off.
		{31, 50, 16},
		{31, 100, 31},
		{255, 50, 128},
	}

	for _, test := range tests {
		b := Backlight{max: test.max}
		if raw := b.raw(test.percent); raw != test.raw {
			t.Errorf("%d%% of %d = %d, want %d", test.percent, test.max, raw, test.raw)
		}
	}
}

func TestDimAndRestore(t *testing.T) {
	b := fakeBacklight(t, 19, 31)

	if err := b.Dim(0); err != nil {
		t.Fatal(err)
	}
	b = reload(t, b)

	// A second dim must not overwrite the saved value with the dimmed one.
	if err := b.Dim(0); err != nil {
		t.Fatal(err)
	}
	if err := b.Restore(); err != nil {
		t.Fatal(err)
	}

	if b = reload(t, b); b.current != 19 {
		t.Errorf("restored %d, want 19", b.current)
	}
	if _, err := os.Stat(savedPath()); !os.IsNotExist(err) {
		t.Errorf("saved value was not removed")
	}
}

func TestSetForgetsSavedValue(t *testing.T) {
	b := fakeBacklight(t, 19, 31)

	if err := b.Dim(0); err != nil {
		t.Fatal(err)
	}
	if err := b.Set(100); err != nil {
		t.Fatal(err)
	}
	if err := b.Restore(); err != nil {
		t.Fatal(err)
	}

	if b = reload(t, b); b.current != 31 {
		t.Errorf("brightness is %d, want 31", b.current)
	}
}
