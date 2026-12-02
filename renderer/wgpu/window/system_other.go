//go:build !((linux || darwin) && (amd64 || arm64))

package wgpuwindow

import (
	"errors"
	"fmt"
	"runtime"
)

// openSystem opens the window of the system.
func openSystem(settings) (*Window, error) {
	return nil, fmt.Errorf("a window on %s/%s is not supported yet: %w", runtime.GOOS, runtime.GOARCH, errors.ErrUnsupported)
}
