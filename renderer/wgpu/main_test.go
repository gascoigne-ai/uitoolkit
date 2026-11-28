package wgpurender

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
)

const sandboxPrefix = "wgpurender-test-"

func TestMain(suite *testing.M) {
	remove, err := webgputest.Sandbox(sandboxPrefix)
	if err != nil {
		log.Fatal(err)
	}
	code := suite.Run()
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
