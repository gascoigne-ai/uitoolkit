package main

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
)

// The tests run inside Ebitengine's loop, which on macOS is not the thread a
// window is made on, so only Linux can be asked to open one here; the tests of
// the wgpu-only program open it on both.
func TestWgpuRowIsAlwaysBuilt(t *testing.T) {
	// A library that is not there must skip, not download into the real home.
	t.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1")
	opened, err := openRenderer("wgpu", os.Getenv(shell.LibraryVariable))

	if err != nil {
		if strings.Contains(err.Error(), "not built") {
			t.Fatalf("the wgpu row has nothing to open: %v", err)
		}
		if os.Getenv("UITOOLKIT_WGPU_REQUIRED") == "1" && runtime.GOOS == "linux" {
			t.Fatalf("UITOOLKIT_WGPU_REQUIRED=1: %v", err)
		}
		t.Skipf("the row is built, and its window did not open here: %v", err)
	}
	defer opened.Window.Close()
	if opened.Device == nil || opened.ReadInput == nil || opened.Window == nil {
		t.Fatalf("backend is incomplete: %+v", opened)
	}
}
