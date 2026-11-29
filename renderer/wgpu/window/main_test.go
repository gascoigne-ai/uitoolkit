package window

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
)

const sandboxPrefix = "wgpuwindow-test-"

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
	release := holdServer()
	code := suite.Run()
	release()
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
