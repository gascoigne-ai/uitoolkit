// Command hello is the smallest app on the toolkit: a text field, a button and
// a counter, in an Ebitengine window. The wgpu equivalent without cgo is
// examples/wgpu-window.
package main

import (
	"log"

	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/window"
)

func main() {
	shown, err := newApp(ebitenrender.NewDevice(), ebitenrender.ReadInput)
	if err != nil {
		log.Fatal(err)
	}
	opened := ebitenrender.NewWindow(window.NewConfig(window.Title("Hello"), window.Size(320, 160), window.Resizable()))
	if err := opened.Run(shown); err != nil {
		log.Fatal(err)
	}
}
