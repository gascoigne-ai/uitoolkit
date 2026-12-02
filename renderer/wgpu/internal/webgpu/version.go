package webgpu

import "fmt"

// PinnedVersion is the release of wgpu-native whose structs the package
// mirrors: the version of ../install/wgpu-native.pin.
const PinnedVersion = "v29.0.1.1"

// versionString is a version as wgpuGetVersion packs it, a byte a part.
func versionString(packed uint32) string {
	return fmt.Sprintf("v%d.%d.%d.%d", packed>>24, packed>>16&0xff, packed>>8&0xff, packed&0xff)
}
