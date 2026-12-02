package wgpuwindow

import (
	"math"
	"os"
	"strings"
	"testing"
)

// testdata/resources-xrdb.txt is the output of `xrdb -query` under Xvfb 21.1.22
// (xvfb-run -s -noreset), which prints the RESOURCE_MANAGER property as it is,
// after `printf "Xft.dpi: 144\nXft.antialias: 1\nXft.hintstyle:
// hintslight\nXcursor.theme: Adwaita\n" | xrdb -nocpp -merge`.
func recordedResources(t testing.TB) string {
	t.Helper()
	data, err := os.ReadFile("testdata/resources-xrdb.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParseXftDPI(t *testing.T) {
	tests := []struct {
		name      string
		resources string
		want      float64
	}{
		{"recorded from an X server", recordedResources(t), 1.5},
		{"nothing set", "", 1},
		{"no Xft.dpi", "Xft.antialias:\t1\n", 1},
		{"a fraction", "Xft.dpi:\t120\n", 1.25},
		{"no newline at the end", "Xft.dpi: 192", 2},
		{"the capitalized class", "Xft.Dpi:\t192\n", 1},
		{"a later line wins", "Xft.dpi:\t96\nXft.dpi:\t192\n", 2},
		{"space before the colon", "Xft.dpi :\t192\n", 2},
		{"a comment", "!Xft.dpi:\t192\n", 1},
		{"another resource that ends in it", "my.Xft.dpi:\t192\n", 1},
		{"not a number", "Xft.dpi:\tlarge\n", 1},
		{"trailing space, which Ebitengine does not read either", "Xft.dpi:\t192 \n", 1},
		{"zero", "Xft.dpi:\t0\n", 1},
		{"negative", "Xft.dpi:\t-96\n", 1},
		{"not finite", "Xft.dpi:\tInf\n", 1},
		{"not a number at all", "Xft.dpi:\tNaN\n", 1},
		{"too small", "Xft.dpi:\t12\n", 1},
		{"too large", "Xft.dpi:\t1000000\n", 1},
		{"past what is read", strings.Repeat("a:b\n", maxResources) + "Xft.dpi:\t192\n", 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := scaleOfResources(test.resources); got != test.want {
				t.Errorf("scale %v, want %v", got, test.want)
			}
		})
	}
}

func FuzzParseXftDPI(f *testing.F) {
	f.Add(recordedResources(f))
	f.Add("Xft.dpi: 1e308\n:\n\x00Xft.dpi:")
	f.Fuzz(func(t *testing.T, resources string) {
		scale := scaleOfResources(resources)
		if math.IsNaN(scale) || scale < minScale || scale > maxScale {
			t.Errorf("scale %v of %q", scale, resources)
		}
	})
}
