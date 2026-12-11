package kiosk

import (
	"os/exec"
	"testing"
)

// A mistake here does not fail loudly, the service just gets a different value.
func TestUnitArgument(t *testing.T) {
	tests := []struct{ value, want string }{
		{"http://panel.local:8123", `"http://panel.local:8123"`},
		{"http://x/?q=a%20b", `"http://x/?q=a%%20b"`},
		{"http://x/$HOME", `"http://x/$$HOME"`},
		{`say "hi" \o/`, `"say \"hi\" \\o/"`},
	}

	for _, test := range tests {
		if got := unitArgument(test.value); got != test.want {
			t.Errorf("unitArgument(%q) = %s, want %s", test.value, got, test.want)
		}
	}
}

func TestShellArgument(t *testing.T) {
	for _, value := range []string{"/etc/lumen.yaml", "/tmp/my panel.yaml", "it's $HOME `id`; true"} {
		// The shell has to see exactly the original value.
		got, err := exec.Command("sh", "-c", "printf %s "+shellArgument(value)).Output()
		if err != nil || string(got) != value {
			t.Errorf("%q became %q (%v)", value, got, err)
		}
	}
}
