package main

import (
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"slices"
	"strings"
	"testing"
)

func TestRendererTable(t *testing.T) {
	tests := []struct {
		name, renderer, wantError string
	}{
		{"ebiten opens", "ebiten", ""},
		{"unknown name lists the names in order", "metal", `unknown renderer "metal": the renderers are wgpu, ebiten`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opened, err := openRenderer(test.renderer, "")
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("error = %v, want %q", err, test.wantError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if opened.Device == nil || opened.ReadInput == nil || opened.Window == nil {
				t.Fatalf("backend is incomplete: %+v", opened)
			}
		})
	}
	names := make([]string, len(renderers))
	for i, row := range renderers {
		names[i] = row.Name
	}
	if unique := slices.Compact(slices.Sorted(slices.Values(names))); len(unique) != len(names) || len(names) == 0 {
		t.Errorf("renderer names = %v, want unique and not empty", names)
	}
}

// Ebitengine runs one game for the life of the process, and the System page
// restarts the program to go back to it.
func TestEbitenRunsOncePerProcessAndTheOtherRowsDoNot(t *testing.T) {
	for _, row := range renderers {
		want := shell.RunsMany
		if row.Name == "ebiten" {
			want = shell.RunsOncePerProcess
		}
		if row.Runs != want {
			t.Errorf("%s runs %v, want %v", row.Name, row.Runs, want)
		}
	}
}
