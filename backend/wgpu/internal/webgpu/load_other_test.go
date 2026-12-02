//go:build !((darwin || linux) && (amd64 || arm64))

package webgpu

import (
	"errors"
	"testing"
)

func TestLoadIsUnsupportedHere(t *testing.T) {
	library, err := Load("")

	if library != nil || !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("Load = %v, %v; want %v", library, err, errors.ErrUnsupported)
	}
}
