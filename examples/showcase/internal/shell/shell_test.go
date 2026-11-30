package shell

import (
	"errors"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/render/rendertest"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
)

func TestToleranceOfAShotIsItsOwnElseTheDefault(t *testing.T) {
	standard := rendertest.Tolerance{NoiseFloor: 1}
	own := rendertest.Tolerance{NoiseFloor: 2, MaxPixels: 3, MaxDelta: 4}
	opened := Backend{Tolerance: standard, Tolerances: map[string]rendertest.Tolerance{"buttons": own}}
	for shot, want := range map[string]rendertest.Tolerance{"buttons": own, "text": standard} {
		if got := opened.ToleranceOf(shot); got != want {
			t.Errorf("ToleranceOf(%q) = %+v, want %+v", shot, got, want)
		}
	}
}

// A window of the wgpu renderer holds a device and a library until closed.
func TestRunClosesTheBackendAfterItsWindow(t *testing.T) {
	failed := errors.New("the window failed")
	var calls []string
	opened := Backend{
		Device:    ebitenrender.NewDevice(),
		ReadInput: func() render.InputState { return render.InputState{} },
		Run: func(render.Host) error {
			calls = append(calls, "run")
			return failed
		},
		Close: func() { calls = append(calls, "close") },
	}

	err := Run(opened)

	if !errors.Is(err, failed) {
		t.Errorf("Run = %v, want the error of the window", err)
	}
	if len(calls) != 2 || calls[0] != "run" || calls[1] != "close" {
		t.Errorf("calls = %v, want run, then close", calls)
	}
}
