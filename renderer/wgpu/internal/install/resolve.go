package install

import (
	"context"
	"fmt"
	"os"
	"time"
)

// Origin says which rule of Resolve chose the library.
type Origin uint8

const (
	// OriginOption is the path the program gave.
	OriginOption Origin = iota
	// OriginEnvironment is the path of LibraryVariable.
	OriginEnvironment
	// OriginInstalled is the pinned release found in the data directory.
	OriginInstalled
	// OriginDownloaded is the pinned release this call installed.
	OriginDownloaded
	// OriginSearchPath is no path at all: downloads are off and nothing is
	// installed, so the library is looked for by name on the system's search
	// path.
	OriginSearchPath
)

var originNames = [...]string{"option", "environment", "installed", "downloaded", "search path"}

// String is the name of the rule.
func (origin Origin) String() string { return originNames[origin] }

// Library is the wgpu-native Resolve chose. Path is empty if and only if
// Origin is OriginSearchPath.
type Library struct {
	Path   string
	Origin Origin
}

// Request is what the program asked for.
type Request struct {
	// Path is a library to load as it is; empty leaves the choice to Resolve.
	Path string
	// NoDownload keeps Resolve from downloading, as NoDownloadVariable does.
	NoDownload bool
}

const (
	// LibraryVariable names a library file to load in place of the pinned one.
	LibraryVariable = "UITOOLKIT_WGPU_LIB"
	// NoDownloadVariable set to exactly 1 turns the download off, for builds
	// and tests that must not touch the network.
	NoDownloadVariable = "UITOOLKIT_WGPU_NO_DOWNLOAD"
	// InstallTimeout is how long a caller lets a download take.
	InstallTimeout = 10 * time.Minute
)

// Resolve chooses the wgpu-native to load, in this order: the Request's path;
// LibraryVariable; the pinned release installed in the data directory; with
// downloads off (Request or NoDownloadVariable) the system's search path;
// otherwise the pinned release, downloaded now. An explicit path is never
// checked here, so a wrong one is the loader's error. A platform with no
// pinned release is an error unless a path was given.
func Resolve(ctx context.Context, request Request) (Library, error) {
	return resolve(ctx, request, os.Getenv, Default)
}

func resolve(ctx context.Context, request Request, getenv func(string) string, newInstaller func() (Installer, error)) (Library, error) {
	if request.Path != "" {
		return Library{Path: request.Path, Origin: OriginOption}, nil
	}
	if path := getenv(LibraryVariable); path != "" {
		return Library{Path: path, Origin: OriginEnvironment}, nil
	}
	installer, err := newInstaller()
	if err != nil {
		return Library{}, err
	}
	if _, err := installer.target(); err != nil {
		return Library{}, err
	}
	path, installed, err := installer.Installed()
	if err != nil {
		return Library{}, err
	}
	if installed {
		return Library{Path: path, Origin: OriginInstalled}, nil
	}
	if request.NoDownload || getenv(NoDownloadVariable) == "1" {
		return Library{Origin: OriginSearchPath}, nil
	}
	path, err = installer.Ensure(ctx)
	if err != nil {
		return Library{}, fmt.Errorf("wgpu-native is not installed and could not be downloaded (set %s=1 to use the system's copy): %w", NoDownloadVariable, err)
	}
	return Library{Path: path, Origin: OriginDownloaded}, nil
}
