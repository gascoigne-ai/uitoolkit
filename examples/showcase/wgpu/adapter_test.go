package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
)

// The Vulkan loader is told which drivers it may load by this variable (loader
// 1.3.234 or later; an older one ignores it). On Linux the tests allow Mesa's
// software driver alone, which the tolerances are measured on: a window takes
// the adapter wgpu-native prefers, which on a host with a GPU is that one.
const (
	driversVariable = "VK_LOADER_DRIVERS_SELECT"
	softwareDriver  = "*lvp*"
	noDriver        = "*no-such-driver*"
)

// noDriverVariable has the test below, in the process it starts, allow the
// loader no driver; windowRefused is what that process says when it gets none.
const (
	noDriverVariable = "UITOOLKIT_TEST_NO_VULKAN_DRIVER"
	windowRefused    = "no window without a driver"
)

// The test used to read back the variable TestMain had set, so it passed under
// a loader that ignores it, with the goldens drawn on the GPU. That the loader
// obeys shows in a process allowed no driver: it opens no window.
func TestTheGoldensDrawOnTheSoftwareDriver(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Metal has no software driver")
	}
	if os.Getenv(noDriverVariable) != "" {
		openWithoutADriver(t)
		return
	}
	if got := os.Getenv(driversVariable); got != softwareDriver {
		t.Errorf("%s = %q, want %q", driversVariable, got, softwareDriver)
	}
	// Skips or fails where no window opens at all.
	openedHidden(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	child.Env = append(os.Environ(), noDriverVariable+"=1")
	output, err := child.CombinedOutput()
	if err != nil || !strings.Contains(string(output), windowRefused) {
		t.Errorf("the Vulkan loader does not obey %s (is it older than 1.3.234?): %v\n%.1500s",
			driversVariable, err, output)
	}
}

func openWithoutADriver(t *testing.T) {
	t.Helper()
	var opened shell.Backend
	var err error
	onMain(func() { opened, err = shell.Open(renderers, "wgpu", os.Getenv(shell.LibraryVariable)) })
	if err == nil {
		onMain(opened.Window.Close)
		t.Fatal("a window opened with the loader allowed no driver")
	}
	t.Logf("%s: %v", windowRefused, err)
}
