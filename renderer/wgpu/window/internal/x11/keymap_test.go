package x11

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// recordedRows reads a keyboard mapping TestRecordKeysyms wrote under Xvfb
// 21 with xkeyboard-config 2.49. keysyms-93-unbound.txt is from the same
// server after x11test Bind(93, 0), recorded by the same test.
func recordedRows(t testing.TB, name string) (first, width int, rows []uint64) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	header := strings.Fields(lines[0])
	first, firstErr := strconv.Atoi(header[1])
	width, widthErr := strconv.Atoi(header[3])
	if firstErr != nil || widthErr != nil {
		t.Fatal(firstErr, widthErr)
	}
	for _, line := range lines[1:] {
		for _, field := range strings.Fields(line)[1:] {
			keysym, err := strconv.ParseUint(field, 16, 64)
			if err != nil {
				t.Fatal(err)
			}
			rows = append(rows, keysym)
		}
	}
	return first, width, rows
}

func TestKeysymsOfARecordedMapping(t *testing.T) {
	for name, want := range map[string][2]uint64{
		"keysyms-xkeyboard-config-2.49.txt": {0xffd5, 0x1008ffa9},
		"keysyms-93-unbound.txt":            {},
	} {
		got, ok := keysymsOf(recordedRows(t, name))

		if !ok || got[93] != want {
			t.Errorf("%s: keycode 93 has %x, ok %v, want %x", name, got[93], ok, want)
		}
	}
}

func TestKeysymsOfOneKeysymAKeycode(t *testing.T) {
	got, ok := keysymsOf(8, 1, []uint64{1, 2})

	if !ok || got[8] != [2]uint64{1, 0} || got[9] != [2]uint64{2, 0} {
		t.Errorf("rows 8 and 9 are %x and %x, ok %v", got[8], got[9], ok)
	}
}

func TestKeysymsOfRefusesRowsThatDoNotFit(t *testing.T) {
	for name, given := range map[string]struct {
		first, width int
		rows         []uint64
	}{
		"a first keycode below 8": {7, 1, []uint64{1}},
		"past keycode 255":        {255, 1, []uint64{1, 2}},
		"a huge first keycode":    {1 << 40, 1, []uint64{1}},
		"no keysyms a keycode":    {8, 0, []uint64{1}},
		"part of a row":           {8, 2, []uint64{1, 2, 3}},
	} {
		if _, ok := keysymsOf(given.first, given.width, given.rows); ok {
			t.Errorf("%s: accepted", name)
		}
	}
}

func FuzzKeysymsOf(f *testing.F) {
	f.Add(8, 7, 21)
	f.Add(255, 1, 2)
	f.Add(-1, -1, 0)
	f.Fuzz(func(t *testing.T, first, width, length int) {
		keysymsOf(first, width, make([]uint64, min(max(length, 0), 1<<12)))
	})
}
