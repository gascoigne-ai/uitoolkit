package main

import (
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/wgpubackend"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// renderers are the choices of the -renderer flag, in the order the errors
// list them; the first is the default, as it is the one that rests when the
// window shows nothing new. A new renderer is a new row.
var renderers = []shell.Renderer{
	{Name: "wgpu", Open: wgpubackend.Open},
	{Name: "ebiten", Open: openEbiten, Runs: shell.RunsOncePerProcess},
}

func openRenderer(name, wgpuLibrary string) (shell.Backend, error) {
	return shell.Open(renderers, name, wgpuLibrary)
}

func openEbiten(config window.Config, _ string) (shell.Backend, error) {
	win := ebitenrender.NewWindow(config)
	return shell.Backend{
		Window:    win,
		Device:    ebitenrender.NewDevice(),
		ReadInput: ebitenrender.ReadInput,
		Graphics:  win.ReadGraphics,
	}, nil
}
