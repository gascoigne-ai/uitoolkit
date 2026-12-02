//go:build linux && (amd64 || arm64)

package inputparity

import (
	"os"
	"strings"
	"testing"
)

// openServer is the one way to the calls that type and click, so what it
// refuses nothing can be sent to.
func TestNoServerThatIsNotPrivateIsOpened(t *testing.T) {
	display, optIn := os.Getenv("DISPLAY"), os.Getenv(privateDisplayVariable)
	refused := func(t *testing.T) {
		t.Helper()
		opened, err := openServer()
		if err == nil {
			opened.close()
			t.Fatal("the server was opened")
		}
	}
	for name, value := range map[string]string{"nothing opted in": "", "another display opted in": display + "0"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(privateDisplayVariable, value)
			refused(t)
		})
	}

	// The marks are put on a real server, so this runs on the private one only.
	if display == "" || optIn != display {
		t.Skipf("%s does not name the display: run make test", privateDisplayVariable)
	}
	for name, mark := range map[string]func(*server) (unmark func()){
		"a client that manages the windows": (*server).actAsWindowManager,
		"the mark of a window manager":      (*server).markWindowManager,
	} {
		t.Run(name, func(t *testing.T) {
			own, err := openServer()
			if err != nil {
				t.Fatal(err)
			}
			defer own.close()
			unmark := mark(own)
			defer unmark()
			refused(t)
		})
	}
	t.Run("and the private server is opened again", func(t *testing.T) {
		opened, err := openServer()
		if err != nil {
			t.Fatal(err)
		}
		opened.close()
	})
}

// The test loads wgpu-native and Mesa for its probe window, which write caches
// under the home directory.
func TestTestsRunWithSandboxedUserDirectories(t *testing.T) {
	for _, name := range userDirectories {
		if value := os.Getenv(name); !strings.Contains(value, sandboxPrefix) {
			t.Errorf("%s = %q, want a directory of the test sandbox", name, value)
		}
	}
}

// The tests run offline: a missing wgpu-native skips or fails them, and is
// never downloaded.
func TestTestsRunWithDownloadsOff(t *testing.T) {
	if got := os.Getenv("UITOOLKIT_WGPU_NO_DOWNLOAD"); got != "1" {
		t.Errorf("UITOOLKIT_WGPU_NO_DOWNLOAD = %q, want 1", got)
	}
}
