//go:build !wgpu

package main

import (
	"errors"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// openWgpu says the renderer is not in this binary.
func openWgpu(window.Config, string) (shell.Backend, error) {
	return shell.Backend{}, errors.New(`renderer "wgpu" not built: build with -tags wgpu`)
}
