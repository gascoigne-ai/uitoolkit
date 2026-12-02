//go:build !((darwin || linux) && (amd64 || arm64))

package wgpurender

import (
	"errors"
	"fmt"
)

func openHost(NativeDevice, NativeQueue, string) (gpu, error) {
	return nil, fmt.Errorf("wgpu-native: %w on this platform", errors.ErrUnsupported)
}
