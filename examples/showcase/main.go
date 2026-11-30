// Command showcase shows every widget of the toolkit, built in Go and from
// markup, with a choice of theme, contrast and scale. F3 shows the frame
// time and the draw counts. The renderer is chosen at run time:
//
//	go run ./examples/showcase -renderer=ebiten
//	go run -tags wgpu ./examples/showcase -renderer=wgpu
//
// The wgpu renderer is in a binary built with the wgpu tag, and loads
// wgpu-native (-wgpu-lib). Package examples/showcase/wgpu is the same program
// with that renderer alone, built without cgo and without Ebitengine. The user
// interface is package sections, which needs no display.
package main

import "github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"

func main() { shell.Main(renderers) }
