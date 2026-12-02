package wgpurender

import (
	"context"
	"errors"
	"testing"
)

func TestResolveLibraryHonoursTheEnvironment(t *testing.T) {
	t.Setenv("UITOOLKIT_WGPU_LIB", "/opt/wgpu/libwgpu_native.so")

	got, err := ResolveLibrary(context.Background())

	if err != nil || got != "/opt/wgpu/libwgpu_native.so" {
		t.Errorf("ResolveLibrary = %q, %v, want the path of UITOOLKIT_WGPU_LIB", got, err)
	}
}

func TestResolveLibraryWithDownloadsOffAndNothingInstalledIsTheSearchPath(t *testing.T) {
	t.Setenv("UITOOLKIT_WGPU_LIB", "")
	t.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1")
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	got, err := ResolveLibrary(context.Background())

	if errors.Is(err, errors.ErrUnsupported) {
		t.Skip("no wgpu-native release is pinned for this platform")
	}
	if err != nil || got != "" {
		t.Errorf("ResolveLibrary = %q, %v, want empty (the platform's name) and no error", got, err)
	}
}
