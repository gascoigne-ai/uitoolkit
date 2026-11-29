//go:build !(linux && (amd64 || arm64))

package window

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

// holdServer has no server to hold on a system with no window yet.
func holdServer() (release func()) { return func() {} }
