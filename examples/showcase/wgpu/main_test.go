package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
)

// requiredVariable set to 1 turns a window that does not open, for want of
// wgpu-native or a display, from a skip into a failure.
const requiredVariable = "UITOOLKIT_WGPU_REQUIRED"

// mainThread is what the tests have the main goroutine run. On macOS a window
// is made and used on the main thread, which package wgpuwindow keeps the main
// goroutine on.
var mainThread = make(chan func())

// onMain runs run on the main goroutine. run returns what went wrong: a
// t.Fatal there would end the goroutine that serves the others.
func onMain(run func()) {
	done := make(chan struct{})
	mainThread <- func() {
		defer close(done)
		run()
	}
	<-done
}

// sandbox points HOME and the XDG directories into root, so no test reads or
// writes the files of the user who runs it.
func sandbox(root string) error {
	var failed []error
	for name, dir := range map[string]string{
		"HOME":            "home",
		"XDG_CONFIG_HOME": "config",
		"XDG_DATA_HOME":   "data",
		"XDG_CACHE_HOME":  "cache",
		"XDG_STATE_HOME":  "state",
	} {
		path := filepath.Join(root, dir)
		failed = append(failed, os.MkdirAll(path, 0o700), os.Setenv(name, path))
	}
	// Offline: a missing wgpu-native is not downloaded.
	failed = append(failed, os.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1"))
	return errors.Join(failed...)
}

func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", "showcase-wgpu-test-")
	if err != nil {
		log.Fatal(err)
	}
	if err := sandbox(root); err != nil {
		log.Fatal(err)
	}
	// Before the first window: the loader reads it as wgpu-native starts.
	if runtime.GOOS == "linux" {
		drivers := softwareDriver
		if os.Getenv(noDriverVariable) != "" {
			drivers = noDriver
		}
		if err := os.Setenv(driversVariable, drivers); err != nil {
			log.Fatal(err)
		}
	}
	release := holdServer()
	finished := make(chan int)
	go func() { finished <- suite.Run() }()
	for {
		select {
		case run := <-mainThread:
			run()
		case code := <-finished:
			release()
			// os.Exit skips deferred calls, so the sandbox is removed here.
			if err := os.RemoveAll(root); err != nil {
				log.Print(err)
			}
			os.Exit(code)
		}
	}
}

// openedHidden is the wgpu backend of the program, its window never shown:
// Run is what shows it. Without wgpu-native or a display the test skips,
// unless they are required.
func openedHidden(t *testing.T) shell.Backend {
	t.Helper()
	var opened shell.Backend
	var err error
	onMain(func() { opened, err = shell.Open(renderers, "wgpu", os.Getenv(shell.LibraryVariable)) })
	if err != nil {
		if os.Getenv(requiredVariable) == "1" {
			t.Fatalf("%s=1: %v", requiredVariable, err)
		}
		t.Skipf("no window (run make wgpu-native, on Linux under xvfb-run): %v", err)
	}
	t.Cleanup(func() { onMain(opened.Window.Close) })
	return opened
}

// The tests run offline: a missing wgpu-native skips or fails them, and is
// never downloaded.
func TestTestsRunWithDownloadsOff(t *testing.T) {
	if got := os.Getenv("UITOOLKIT_WGPU_NO_DOWNLOAD"); got != "1" {
		t.Errorf("UITOOLKIT_WGPU_NO_DOWNLOAD = %q, want 1", got)
	}
}
