package wgpubackend

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
)

// A shot without an entry would be held to the exact golden of another
// renderer, and an entry without a shot to nothing.
func TestEveryShotHasAWgpuTolerance(t *testing.T) {
	var names []string
	for _, shot := range shell.Shots() {
		names = append(names, shot.Name)
		if _, ok := tolerances[shot.Name]; !ok {
			t.Errorf("no tolerance for %s", shot.Name)
		}
	}
	if len(names) == 0 {
		t.Fatal("no shots")
	}
	for name := range tolerances {
		if !slices.Contains(names, name) {
			t.Errorf("a tolerance for %s, which is no shot", name)
		}
	}
}

// The pixel limits carry the margin the user approved (2026-12-11) over what
// was measured, rounded up, so runner noise of a few pixels does not fail CI;
// the worst step has none.
func TestALimitAllowsTheApprovedMarginOverTheMeasurement(t *testing.T) {
	tests := []struct {
		measured, worst, wantPixels int
	}{
		{100, 50, 105},
		{351, 59, 369},
		{0, 30, 0},
	}
	for _, test := range tests {
		got := upTo(test.measured, uint8(test.worst))
		if got.MaxPixels != test.wantPixels || int(got.MaxDelta) != test.worst || got.NoiseFloor != NoiseFloor {
			t.Errorf("upTo(%d, %d) = %+v, want %d pixels, worst %d", test.measured, test.worst, got, test.wantPixels, test.worst)
		}
	}
}
