package install

import (
	"fmt"
	"strings"
	"testing"
)

func TestProgressSaysOneLinePerTenthOfASizedDownload(t *testing.T) {
	var lines []string
	progress := &progressWriter{say: func(format string, arguments ...any) { lines = append(lines, fmt.Sprintf(format, arguments...)) }, total: 1000}
	for range 100 {
		progress.Write(make([]byte, 10))
	}
	if len(lines) != 10 || lines[0] != "10% of 0.0 MB" || lines[9] != "100% of 0.0 MB" {
		t.Errorf("lines = %q", lines)
	}
}

func TestProgressWithoutALengthSaysEvery8MiB(t *testing.T) {
	var lines []string
	progress := &progressWriter{say: func(format string, arguments ...any) { lines = append(lines, fmt.Sprintf(format, arguments...)) }, total: -1}
	for range 5 {
		progress.Write(make([]byte, 4<<20))
	}
	if got := strings.Join(lines, ","); got != "8 MiB,16 MiB" {
		t.Errorf("lines = %s", got)
	}
}
