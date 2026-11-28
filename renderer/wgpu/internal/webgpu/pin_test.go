package webgpu

import (
	"os"
	"strings"
	"testing"
)

const pinPath = "testdata/wgpu-native.pin"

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
