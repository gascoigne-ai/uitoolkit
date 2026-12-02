// Command showcase shows every widget of the toolkit, built in Go and from
// markup, with a choice of theme, contrast and scale. F3 shows the frame
// time and the draw counts. The renderer is chosen at run time:
//
//	go run ./examples/showcase                  (wgpu, the default)
//	go run ./examples/showcase -renderer=ebiten
//
// The binary has both renderers. The wgpu renderer loads wgpu-native at run
// time (-wgpu-lib, or the pinned release downloaded once). Package
// examples/showcase/wgpu is the same program with that renderer alone, built without cgo and without Ebitengine. The user
// interface is package sections, which needs no display.
//
// The System page shows the report of the system and flips the renderer
// without leaving the program: the window closes and the other one opens, with
// the theme, the scale and the typed text kept. Ebitengine runs one game for
// the life of a process, so the way back to it, once it has run, starts the
// program again with -renderer set (the other arguments stay) and the state is
// lost; wgpu to Ebitengine works in process when Ebitengine has not run yet.
// Without the tag the wgpu chip is off and says how to build it. Switching has
// not been run on macOS.
package main

import "github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"

func main() { shell.Main(renderers) }
