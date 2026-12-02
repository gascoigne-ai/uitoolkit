package wgpurender

import (
	"context"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/install"
)

// ResolveLibrary is the path of the wgpu-native a host that loads the library
// itself passes to LibraryPath. It is UITOOLKIT_WGPU_LIB if set; else the
// pinned release in the user's data directory, which it downloads and checks
// against the sha256 of the pin, with progress lines on standard output, when it
// is not there yet. UITOOLKIT_WGPU_NO_DOWNLOAD=1 turns the download off, and
// the result is then empty, the platform's name of the library, when nothing is
// installed. A platform with no pinned release is an error that is
// errors.ErrUnsupported. Give ctx a deadline: the download is not short.
func ResolveLibrary(ctx context.Context) (string, error) {
	library, err := install.Resolve(ctx, install.Request{})
	return library.Path, err
}
