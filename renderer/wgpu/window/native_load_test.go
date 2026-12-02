//go:build (linux || darwin) && (amd64 || arm64)

package wgpuwindow

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/install"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

func TestLoadLibraryAsksResolveAndLoadsWhatItChose(t *testing.T) {
	tests := []struct {
		name       string
		asked      settings
		library    install.Library
		wantReq    install.Request
		wantLoaded string
	}{
		{name: "path and no-download go to Resolve", asked: settings{libraryPath: "/a.so", noDownload: true},
			library: install.Library{Path: "/a.so", Origin: install.OriginOption},
			wantReq: install.Request{Path: "/a.so", NoDownload: true}, wantLoaded: "/a.so"},
		{name: "the resolved path is loaded", asked: settings{},
			library: install.Library{Path: "/data/lib.so", Origin: install.OriginDownloaded},
			wantReq: install.Request{}, wantLoaded: "/data/lib.so"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request install.Request
			var loaded string
			resolve := func(_ context.Context, asked install.Request) (install.Library, error) {
				request = asked
				return test.library, nil
			}
			load := func(path string) (*webgpu.Library, error) { loaded = path; return nil, nil }

			_, path, err := loadLibrary(test.asked, resolve, load)

			if err != nil {
				t.Fatal(err)
			}
			if request != test.wantReq || loaded != test.wantLoaded || path != test.wantLoaded {
				t.Errorf("request %+v, loaded %q, returned %q; want %+v and %q", request, loaded, path, test.wantReq, test.wantLoaded)
			}
		})
	}
}

func TestLoadLibraryHintsAtTheFixWhenTheSearchPathHasNone(t *testing.T) {
	resolve := func(context.Context, install.Request) (install.Library, error) {
		return install.Library{Origin: install.OriginSearchPath}, nil
	}
	cause := errors.New("no such file")
	load := func(string) (*webgpu.Library, error) { return nil, cause }

	_, _, err := loadLibrary(settings{}, resolve, load)

	if !errors.Is(err, cause) {
		t.Fatalf("error %v does not wrap the loader's", err)
	}
	for _, want := range []string{"downloads are off", "NoDownload", "UITOOLKIT_WGPU_NO_DOWNLOAD=1", "LibraryPath", "UITOOLKIT_WGPU_LIB", "make wgpu-native"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestLoadLibraryReportsResolveFailuresAsTheyAre(t *testing.T) {
	failure := errors.New("sha256 mismatch")
	resolve := func(context.Context, install.Request) (install.Library, error) { return install.Library{}, failure }

	_, _, err := loadLibrary(settings{}, resolve, func(string) (*webgpu.Library, error) { return nil, nil })

	if !errors.Is(err, failure) {
		t.Errorf("error = %v", err)
	}
}
