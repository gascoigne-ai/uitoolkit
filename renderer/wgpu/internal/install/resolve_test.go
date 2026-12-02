package install

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// resolver is what a test of resolve needs: an environment and an Installer
// over a fake release.
type resolver struct {
	fake *release
	env  map[string]string
}

func newResolver(t *testing.T, env map[string]string) *resolver {
	t.Helper()
	return &resolver{fake: newRelease(t, buildZip(t, libraryBytes, nil), nil), env: env}
}

func (r *resolver) resolve(t *testing.T, request Request) (Library, error) {
	t.Helper()
	return resolve(context.Background(), request,
		func(name string) string { return r.env[name] },
		func() (Installer, error) { return r.fake.installer, nil })
}

func TestResolveOrder(t *testing.T) {
	tests := []struct {
		name       string
		request    Request
		env        map[string]string
		preinstall bool
		unpinned   bool
		wantOrigin Origin
		wantPath   func(*release) string
		wantReqs   int32
		wantErr    bool
	}{
		{name: "option beats everything", request: Request{Path: "/opt/lib.so"}, env: map[string]string{LibraryVariable: "/env/lib.so"},
			preinstall: true, wantOrigin: OriginOption, wantPath: func(*release) string { return "/opt/lib.so" }},
		{name: "environment", env: map[string]string{LibraryVariable: "/env/lib.so"}, preinstall: true,
			wantOrigin: OriginEnvironment, wantPath: func(*release) string { return "/env/lib.so" }},
		{name: "environment on an unpinned platform", env: map[string]string{LibraryVariable: "/env/lib.so"}, unpinned: true,
			wantOrigin: OriginEnvironment, wantPath: func(*release) string { return "/env/lib.so" }},
		{name: "unpinned platform", unpinned: true, wantErr: true},
		{name: "installed", preinstall: true, wantOrigin: OriginInstalled, wantPath: func(fake *release) string { return fake.library() }},
		{name: "installed beats no-download", request: Request{NoDownload: true}, preinstall: true,
			wantOrigin: OriginInstalled, wantPath: func(fake *release) string { return fake.library() }},
		{name: "option no-download", request: Request{NoDownload: true}, wantOrigin: OriginSearchPath, wantPath: func(*release) string { return "" }},
		{name: "environment no-download", env: map[string]string{NoDownloadVariable: "1"}, wantOrigin: OriginSearchPath, wantPath: func(*release) string { return "" }},
		{name: "no-download other than 1 downloads", env: map[string]string{NoDownloadVariable: "true"},
			wantOrigin: OriginDownloaded, wantPath: func(fake *release) string { return fake.library() }, wantReqs: 1},
		{name: "empty library variable is unset", env: map[string]string{LibraryVariable: ""},
			wantOrigin: OriginDownloaded, wantPath: func(fake *release) string { return fake.library() }, wantReqs: 1},
		{name: "download", wantOrigin: OriginDownloaded, wantPath: func(fake *release) string { return fake.library() }, wantReqs: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r := newResolver(t, test.env)
			if test.unpinned {
				r.fake.installer.OS = "windows"
			}
			if test.preinstall {
				if _, err := r.fake.installer.Ensure(context.Background()); err != nil {
					t.Fatal(err)
				}
				r.fake.requests.Store(0)
			}
			library, err := r.resolve(t, test.request)
			if test.wantErr {
				if !errors.Is(err, errors.ErrUnsupported) {
					t.Fatalf("error = %v, want ErrUnsupported", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if library.Origin != test.wantOrigin || library.Path != test.wantPath(r.fake) {
				t.Errorf("Resolve = %+v, want origin %v path %q", library, test.wantOrigin, test.wantPath(r.fake))
			}
			if (library.Path == "") != (library.Origin == OriginSearchPath) {
				t.Errorf("Path %q and Origin %v break the invariant", library.Path, library.Origin)
			}
			if r.fake.requests.Load() != test.wantReqs {
				t.Errorf("%d requests, want %d", r.fake.requests.Load(), test.wantReqs)
			}
		})
	}
}

func TestResolveDoesNotFallBackWhenTheDownloadFails(t *testing.T) {
	r := newResolver(t, nil)
	r.fake.installer.Pin.Digests[testArchive] = Digest{1}
	library, err := r.resolve(t, Request{})
	if err == nil {
		t.Fatalf("Resolve = %+v, want an error", library)
	}
}

func TestResolveReportsAnInstallerThatCannotBeMade(t *testing.T) {
	_, err := resolve(context.Background(), Request{}, func(string) string { return "" },
		func() (Installer, error) { return Installer{}, errors.New("no home") })
	if err == nil || !strings.Contains(err.Error(), "no home") {
		t.Errorf("error = %v", err)
	}
}

func TestOriginNames(t *testing.T) {
	for origin, want := range map[Origin]string{OriginOption: "option", OriginEnvironment: "environment",
		OriginInstalled: "installed", OriginDownloaded: "downloaded", OriginSearchPath: "search path"} {
		if got := origin.String(); got != want {
			t.Errorf("%d = %q, want %q", origin, got, want)
		}
	}
}

// installPackage is the one import outside the standard library that a command
// of this directory may have: the package itself.
const installPackage = "github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/install"

// The package runs at start-up with the network, so what it may import is
// short: the standard library.
func TestInstallImportsOnlyStandardLibrary(t *testing.T) {
	entries, err := filepath.Glob("*.go")
	if err != nil || len(entries) == 0 {
		t.Fatalf("no Go files: %v", err)
	}
	command, err := filepath.Glob("cmd/*/*.go")
	if err != nil || len(command) == 0 {
		t.Fatalf("no Go files of the commands: %v", err)
	}
	entries = append(entries, command...)
	for _, path := range entries {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if imported == installPackage {
				continue
			}
			if first, _, _ := strings.Cut(imported, "/"); strings.Contains(first, ".") {
				t.Errorf("%s imports %s", path, imported)
			}
		}
	}
}
