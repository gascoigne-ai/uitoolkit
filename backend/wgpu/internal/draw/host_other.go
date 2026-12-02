//go:build !((darwin || linux) && (amd64 || arm64))

package draw

import (
	"errors"
	"fmt"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
)

func openHost(webgpu.Device, webgpu.Queue, string) (gpu, error) {
	return nil, fmt.Errorf("wgpu-native: %w on this platform", errors.ErrUnsupported)
}
