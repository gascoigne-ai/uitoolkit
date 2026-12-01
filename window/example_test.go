package window_test

import (
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// fakeRunner is a renderer that can show a title and nothing else.
type fakeRunner struct{ config window.Config }

func (runner *fakeRunner) Run(host render.Host) error {
	if err := runner.config.Check("the fake renderer"); err != nil {
		return err
	}
	fmt.Println("running", runner.config.Title())
	return nil
}

func (runner *fakeRunner) Close() {}

func ExampleRunner() {
	var runner window.Runner = &fakeRunner{window.NewConfig(window.Title("Demo"))}
	fmt.Println(runner.Run(nil))
	runner = &fakeRunner{window.NewConfig(window.Fullscreen())}
	fmt.Println(runner.Run(nil))
	// Output:
	// running Demo
	// <nil>
	// window: Fullscreen is not supported by the fake renderer
}
