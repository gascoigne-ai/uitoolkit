//go:build !((linux || darwin) && (amd64 || arm64))

package host

import (
	"errors"
	"fmt"
	"runtime"
)

// systemName is the system, for what Check says it lacks.
const systemName = runtime.GOOS

// openSystem opens the window of the system.
func openSystem(Settings) (*Loop, error) {
	return nil, fmt.Errorf("a window on %s/%s is not supported yet: %w", runtime.GOOS, runtime.GOARCH, errors.ErrUnsupported)
}
