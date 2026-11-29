//go:build !((darwin || linux) && (amd64 || arm64))

package webgpu

import (
	"errors"
	"fmt"
)

// Library is a loaded wgpu-native. There is none on this platform.
type Library struct{}

// Load returns an error that is errors.ErrUnsupported: the bindings are for
// darwin and linux on amd64 and arm64. The rest of a program that imports the
// package still builds.
func Load(path string) (*Library, error) {
	return nil, fmt.Errorf("load wgpu-native %s: %w on this platform", path, errors.ErrUnsupported)
}

// LoadLoaded returns an error that is errors.ErrUnsupported, as Load does.
func LoadLoaded(path string) (*Library, error) { return Load(path) }
