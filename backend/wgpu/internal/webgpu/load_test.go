//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadReportsWhatIsMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "libwgpu_native.none")
	// A real library that lacks the symbols: the C library.
	other := map[string]string{"darwin": "/usr/lib/libSystem.B.dylib", "linux": "libc.so.6"}[runtime.GOOS]
	tests := []struct {
		name string
		path string
		want string
	}{
		{"no such file", missing, missing},
		{"a library without the symbols", other, "wgpuGetVersion"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			library, err := Load(test.path)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Load(%q) = %v, %v; want an error naming %q", test.path, library, err, test.want)
			}
		})
	}
}

func TestLibraryIsThePinnedVersion(t *testing.T) {
	library := openTestLibrary(t)

	if got, want := library.Version(), pinnedVersion(t); got != want {
		t.Errorf("the library is %q, the pin is %q", got, want)
	}
}
