// Command wgpu-window is a small interface in a window of the wgpu renderer:
// a text field, a button and its click count. It builds without cgo and
// without Ebitengine, for Linux (X11, XWayland under Wayland) and macOS. From
// the repository root:
//
//	CGO_ENABLED=0 go run ./examples/wgpu-window
//
// The first run downloads the pinned wgpu-native into the user's data
// directory and checks its sha256. -wgpu-lib (or UITOOLKIT_WGPU_LIB) names a
// library to load instead, and UITOOLKIT_WGPU_NO_DOWNLOAD=1 turns the download
// off.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/keyrepeat"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window"
	"github.com/gascoigne-ai/uitoolkit/window"
)

const libraryVariable = "UITOOLKIT_WGPU_LIB"

func main() {
	log.SetFlags(0)
	// run stays on the main goroutine: AppKit windows are used from the main
	// thread only.
	if err := run(os.Args[1:], os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

// parse returns the wgpu-native library: -wgpu-lib, else the variable, else
// empty, which leaves the choice to the window: the installed or downloaded
// release.
func parse(arguments []string, messages io.Writer) (string, error) {
	flags := flag.NewFlagSet("wgpu-window", flag.ContinueOnError)
	flags.SetOutput(messages)
	library := flags.String("wgpu-lib", os.Getenv(libraryVariable),
		"the wgpu-native shared library; the default is "+libraryVariable+", then the pinned release, which is downloaded once (UITOOLKIT_WGPU_NO_DOWNLOAD=1 turns that off)")
	if err := flags.Parse(arguments); err != nil {
		return "", err
	}
	return *library, nil
}

func run(arguments []string, messages io.Writer) error {
	library, err := parse(arguments, messages)
	if err != nil {
		return err
	}
	delay, interval := keyrepeat.New().Timing()
	opened, err := wgpuwindow.New(
		window.NewConfig(window.Title("wgpu window"), window.Size(480, 220), window.Resizable()),
		wgpuwindow.LibraryPath(library))
	if err != nil {
		return fmt.Errorf("open the window: %w", err)
	}
	defer opened.Close()
	shown, err := newApp(opened.Device(), opened.ReadInput, core.Repeat{Delay: delay, Interval: interval})
	if err != nil {
		return err
	}
	return opened.Run(shown)
}
