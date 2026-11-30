//go:build !wgpu

package main

import (
	"errors"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
)

// openWgpu says the renderer is not in this binary.
func openWgpu(string) (shell.Backend, error) {
	return shell.Backend{}, errors.New(`renderer "wgpu" not built: build with -tags wgpu`)
}
