package shell

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sandboxPrefix = "showcase-shell-test-"

// TestMain points HOME and the XDG directories into a directory of the tests,
// so none reads or writes the files of the user who runs it. The tests need no
// loop of Ebitengine: they draw nothing.
func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", sandboxPrefix)
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		path := filepath.Join(root, strings.ToLower(name))
		if err := errors.Join(os.MkdirAll(path, 0o700), os.Setenv(name, path)); err != nil {
			log.Fatal(err)
		}
	}
	code := suite.Run()
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := os.RemoveAll(root); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

func TestTestsRunWithSandboxedUserDirectories(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		if value := os.Getenv(name); !strings.Contains(value, sandboxPrefix) {
			t.Errorf("%s = %q, want a directory of the test sandbox", name, value)
		}
	}
}
