package webgpu

import (
	"os"
	"strings"
	"testing"
)

const pinPath = "../install/wgpu-native.pin"

// pinnedVersion reads the version line of the pin file.
func pinnedVersion(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(pinPath)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(data)) {
		if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "version" {
			return fields[1]
		}
	}
	t.Fatalf("%s has no version line", pinPath)
	return ""
}

func TestPinnedVersionIsThePinFiles(t *testing.T) {
	if got, want := PinnedVersion, pinnedVersion(t); got != want {
		t.Errorf("PinnedVersion is %q, the pin file says %q", got, want)
	}
}
