package webgputest

import (
	"os"
	"testing"
)

// The tests of the renderer run offline: a library that is not installed must
// fail them as a missing one, never fetch it.
func TestSandboxTurnsDownloadsOff(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", NoDownloadVariable} {
		t.Setenv(name, "before") // restores the environment when the test ends
	}

	remove, err := Sandbox("webgputest-")
	if err != nil {
		t.Fatal(err)
	}
	defer remove()

	if got := os.Getenv(NoDownloadVariable); got != "1" {
		t.Errorf("%s = %q, want 1", NoDownloadVariable, got)
	}
}
