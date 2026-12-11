package display

import (
	"slices"
	"testing"
)

func TestOutputArgs(t *testing.T) {
	screen := output{Transform: "normal", Modes: []mode{
		{Width: 1280, Height: 720, Refresh: 60},
		{Width: 1920, Height: 1080, Refresh: 59.94, Current: true},
	}}

	tests := []struct {
		resolution, rotation string
		want                 []string
	}{
		{"", "", nil},
		{"1920x1080", "normal", nil},
		{"1920x1080@60", "", nil},
		{"1280x720", "", []string{"--mode", "1280x720"}},
		{"1920x1080@30", "90", []string{"--mode", "1920x1080@30Hz", "--transform", "90"}},
	}

	for _, test := range tests {
		if got := outputArgs(screen, test.resolution, test.rotation); !slices.Equal(got, test.want) {
			t.Errorf("%q %q: got %q, want %q", test.resolution, test.rotation, got, test.want)
		}
	}
}
