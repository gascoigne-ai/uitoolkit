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
