//go:build !((linux || darwin) && (amd64 || arm64))

package wgpuwindow

import (
	"errors"
	"strings"
	"testing"
)

func TestNewSaysTheSystemIsNotSupportedYet(t *testing.T) {
	made, err := New()

	if made != nil || !errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "not supported yet") {
		t.Errorf("New returned %v, %v, want that the system is not supported yet", made, err)
	}
}

// runSuite runs the tests.
func runSuite(suite *testing.M) int { return suite.Run() }
