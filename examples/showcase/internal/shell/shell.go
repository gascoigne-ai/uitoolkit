// Package shell is what the showcase programs share around their renderers:
// the table of renderers, the host that runs the sections in one, and the
// golden shots. It imports no renderer, so that a program with the wgpu
// renderer alone builds without Ebitengine.
package shell

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// The window the showcase opens, in device-independent pixels. The goldens
// are drawn at the same size.
const (
	WindowW     = 1024
	WindowH     = 720
	WindowTitle = "Toolkit showcase"
)

// WindowConfig is the window every renderer row opens: the showcase's size and
// title, resizable.
func WindowConfig() window.Config {
	return window.NewConfig(window.Title(WindowTitle), window.Size(WindowW, WindowH), window.Resizable())
}

// Backend is what one renderer gives the showcase: the device that makes its
// pictures, its input, its window loop and what its goldens may differ by.
type Backend struct {
	Device    render.Device
	ReadInput func() render.InputState
	// Window shows the window the renderer opened and releases what it opened;
	// it is the one the showcase's Run runs in.
	Window window.Runner
	// Tolerance is what a golden may differ by, and Tolerances holds the
	// shots, by name, that have a limit of their own.
	Tolerance  rendertest.Tolerance
	Tolerances map[string]rendertest.Tolerance
	// Graphics is the graphics side of the running window, for the System
	// page; nil when the renderer tells none.
	Graphics func() render.Graphics
	// GPU is the adapter the renderer draws with as a line of text; nil when
	// the renderer does not tell.
	GPU func() string
}

// ToleranceOf is what the golden of the shot of that name may differ by.
func (b Backend) ToleranceOf(shot string) rendertest.Tolerance {
	if own, ok := b.Tolerances[shot]; ok {
		return own
	}
	return b.Tolerance
}

// LibraryVariable names the wgpu-native a program loads unless -wgpu-lib says
// otherwise.
const LibraryVariable = "UITOOLKIT_WGPU_LIB"

// Renderer is one row of a program's table of renderers. Open is given the
// wgpu-native to load, empty for the platform's name of it, which the other
// renderers have no use for. A row the binary lacks has Missing, the reason in
// a few words, and no Open: the System page shows the reason and Open of the
// table returns it.
type Renderer struct {
	Name    string
	Open    func(config window.Config, wgpuLibrary string) (Backend, error)
	Runs    RunLimit
	Missing string
}

// RunLimit is how often a renderer can run a window in one process.
type RunLimit uint8

const (
	// RunsMany renderers open a window again after they closed one.
	RunsMany RunLimit = iota
	// RunsOncePerProcess renderers cannot: Ebitengine runs one game for the
	// life of the process. Going back to one that ran restarts the program.
	RunsOncePerProcess
)

// Open opens the renderer of the table that has name.
func Open(renderers []Renderer, name, wgpuLibrary string) (Backend, error) {
	names := make([]string, len(renderers))
	for i, row := range renderers {
		if row.Name == name && row.Missing != "" {
			return Backend{}, fmt.Errorf("renderer %q %s", name, row.Missing)
		}
		if row.Name == name {
			return row.Open(WindowConfig(), wgpuLibrary)
		}
		names[i] = row.Name
	}
	return Backend{}, fmt.Errorf("unknown renderer %q: the renderers are %s", name, strings.Join(names, ", "))
}

// Main is the program of a table of renderers: it reads the flags, opens the
// renderer they name and runs the showcase in it. The System page can flip to
// another renderer of the table without leaving the process, except to one
// that ran once already (see RunLimit), which restarts the program with
// -renderer set.
func Main(renderers []Renderer) {
	log.SetFlags(0)
	names := make([]string, len(renderers))
	for i, row := range renderers {
		names[i] = row.Name
	}
	name := flag.String("renderer", names[0], "the renderer to draw with: "+strings.Join(names, " or "))
	library := flag.String("wgpu-lib", os.Getenv(LibraryVariable),
		"the wgpu-native library; empty is the pinned release, downloaded once into the user's data directory unless UITOOLKIT_WGPU_NO_DOWNLOAD=1 (default $"+LibraryVariable+")")
	flag.Parse()
	opened, err := Open(renderers, *name, *library)
	if err != nil {
		log.Fatal(err)
	}
	sess := newSession(renderers, slices.Index(names, *name), *library, newDesktopReader())
	if err := sess.run(opened); err != nil {
		log.Fatal(err)
	}
}
