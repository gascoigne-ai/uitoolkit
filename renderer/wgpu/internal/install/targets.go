package install

// target is a platform a release of wgpu-native is pinned for.
type target struct {
	os, arch string
	// archive is the name of the zip on the release page, library the file
	// inside it as lib/<library>.
	archive, library string
}

// targets is the platforms the renderer runs on. A row needs a digest in the
// pin file (TestEveryTargetIsPinned); the fetch command uses the same table.
var targets = []target{
	{"linux", "amd64", "wgpu-linux-x86_64-release.zip", "libwgpu_native.so"},
	{"linux", "arm64", "wgpu-linux-aarch64-release.zip", "libwgpu_native.so"},
	{"darwin", "arm64", "wgpu-macos-aarch64-release.zip", "libwgpu_native.dylib"},
}
