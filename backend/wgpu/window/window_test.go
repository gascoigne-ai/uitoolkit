package wgpuwindow

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

func TestOptionsFoldIntoTheSettingsOfTheHost(t *testing.T) {
	config := window.NewConfig(window.Title("demo"))
	tests := []struct {
		name        string
		opts        []Option
		libraryPath string
		noDownload  bool
	}{
		{"none", nil, "", false},
		{"LibraryPath", []Option{LibraryPath("lib/wgpu")}, "lib/wgpu", false},
		{"NoDownload", []Option{NoDownload()}, "", true},
		{"a library path does not turn NoDownload on", []Option{LibraryPath("x")}, "x", false},
		{"a later LibraryPath wins", []Option{LibraryPath("a"), LibraryPath("b")}, "b", false},
		{"both", []Option{NoDownload(), LibraryPath("lib/wgpu")}, "lib/wgpu", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := hostSettings(config, test.opts)

			if got.LibraryPath != test.libraryPath || got.NoDownload != test.noDownload || got.Config.Title() != "demo" {
				t.Errorf("settings %q, no download %v, title %q; want %q, %v, \"demo\"",
					got.LibraryPath, got.NoDownload, got.Config.Title(), test.libraryPath, test.noDownload)
			}
		})
	}
}
