package main

import (
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// renderers are the choices of the -renderer flag, in the order the errors
// list them. A new renderer is a new row.
var renderers = []shell.Renderer{
	{Name: "ebiten", Open: openEbiten},
	{Name: "wgpu", Open: openWgpu},
}

func openRenderer(name, wgpuLibrary string) (shell.Backend, error) {
	return shell.Open(renderers, name, wgpuLibrary)
}

func openEbiten(string) (shell.Backend, error) {
	config := window.NewConfig(
		window.Title(shell.WindowTitle),
		window.Size(shell.WindowW, shell.WindowH),
		window.Resizable(),
	)
	opened := ebitenrender.NewWindow(config)
	return shell.Backend{
		Device:    ebitenrender.NewDevice(),
		ReadInput: ebitenrender.ReadInput,
		Run:       opened.Run,
		Close:     opened.Close,
	}, nil
}
