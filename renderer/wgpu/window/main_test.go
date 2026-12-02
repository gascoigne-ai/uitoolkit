package wgpuwindow

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
)

const sandboxPrefix = "wgpuwindow-test-"

// userInputMethodVariables are what Xlib reads to choose the input method and
// its Compose table: a server and a file of the user's desktop.
var userInputMethodVariables = []string{"XMODIFIERS", "XCOMPOSEFILE", "XCOMPOSECACHE"}

func TestMain(suite *testing.M) {
	remove, err := webgputest.Sandbox(sandboxPrefix)
	if err != nil {
		log.Fatal(err)
	}
	// The live tests type through the input method of Xlib, which composes in a
	// UTF-8 locale only. It is read when Xlib is first loaded.
	if err := os.Setenv("LC_ALL", "C.UTF-8"); err != nil {
		log.Fatal(err)
	}
	// They choose the input method when a window opens. The user's server is not
	// on the test's display, and their Compose file is theirs; unset, Xlib
	// composes with its own input method and the locale's Compose table.
	for _, name := range userInputMethodVariables {
		if err := os.Unsetenv(name); err != nil {
			log.Fatal(err)
		}
	}
	code := runSuite(suite)
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := remove(); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

func TestTestsRunWithSandboxedUserDirectories(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		if value := os.Getenv(name); !strings.Contains(value, sandboxPrefix) {
			t.Errorf("%s = %q, want a directory of the test sandbox", name, value)
		}
	}
}

// The dead key test typed a bare "e" on a desktop whose environment named an
// input method server (XMODIFIERS=@im=fcitx), which is not on the display of
// xvfb-run, so no input method opened, and a Compose file that did not exist
// (XCOMPOSEFILE), which left the built-in input method with no sequences.
func TestTestsRunWithTheBuiltInInputMethod(t *testing.T) {
	for _, name := range userInputMethodVariables {
		if value, set := os.LookupEnv(name); set {
			t.Errorf("%s = %q, want it unset", name, value)
		}
	}
}
