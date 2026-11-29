//go:build !((darwin || linux) && (amd64 || arm64))

package main

import (
	"errors"
	"fmt"
	"image"
)

func draw(string, int) (*image.RGBA, error) {
	return nil, fmt.Errorf("wgpu-native: %w on this platform", errors.ErrUnsupported)
}
