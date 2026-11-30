package main

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/render"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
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
	return shell.Backend{
		Device:    ebitenrender.NewDevice(),
		ReadInput: ebitenrender.ReadInput,
		Run: func(host render.Host) error {
			ebiten.SetWindowSize(shell.WindowW, shell.WindowH)
			ebiten.SetWindowTitle(shell.WindowTitle)
			ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
			return ebitenrender.Run(host, nil)
		},
		Close: func() {},
	}, nil
}
