package webgpu

import (
	"log"
	"os"
	"path/filepath"
	"testing"
)

// sandboxPrefix starts the name of the directory the tests live in.
const sandboxPrefix = "webgpu-test-"

// sandbox points HOME and the XDG home directories into root, so no test reads
// or writes the files of the user who runs it. The system directories
// (XDG_DATA_DIRS) stay: the Vulkan loader finds its drivers through them.
func sandbox(root string) error {
	for name, dir := range map[string]string{
		"HOME":            "home",
		"XDG_CONFIG_HOME": "config",
		"XDG_DATA_HOME":   "data",
		"XDG_CACHE_HOME":  "cache",
	} {
		path := filepath.Join(root, dir)
		if err := os.MkdirAll(path, 0o700); err != nil {
			return err
		}
		if err := os.Setenv(name, path); err != nil {
			return err
		}
	}
	// The tests run offline. This package does not import the installer, but
	// its subprocesses and the sibling suites read the same variable.
	return os.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1")
}

func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", sandboxPrefix)
	if err != nil {
		log.Fatal(err)
	}
	if err := sandbox(root); err != nil {
		log.Fatal(err)
	}
	code := suite.Run()
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := os.RemoveAll(root); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}
