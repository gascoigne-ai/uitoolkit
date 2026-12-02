// Command wgpu is the showcase with the wgpu renderer alone: it builds
// without cgo and without Ebitengine, and loads wgpu-native (-wgpu-lib).
//
//	CGO_ENABLED=0 go run ./examples/showcase/wgpu
//
// Its System page has the one renderer, with nothing to flip to. The program
// with a choice of renderers is examples/showcase.
package main

import (
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/wgpubackend"
)

// renderers is the table of renderers, of one row.
var renderers = []shell.Renderer{{Name: "wgpu", Open: wgpubackend.Open}}

func main() { shell.Main(renderers) }
