package webgpu

import (
	"os"
	"strings"
	"testing"
)

func TestTestsRunWithSandboxedUserDirectories(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		if value := os.Getenv(name); !strings.Contains(value, sandboxPrefix) {
			t.Errorf("%s = %q, want a directory of the test sandbox", name, value)
		}
	}
}

// The tests run offline: nothing under them downloads wgpu-native.
func TestTestsRunWithDownloadsOff(t *testing.T) {
	if got := os.Getenv("UITOOLKIT_WGPU_NO_DOWNLOAD"); got != "1" {
		t.Errorf("UITOOLKIT_WGPU_NO_DOWNLOAD = %q, want 1", got)
	}
}
