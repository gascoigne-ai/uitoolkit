package core

import "testing"

// A compact control is a click target, so the rule never goes under 24 px: at
// the smallest line (13) a line plus 4 units is only 21. A theme that pins the
// size still gets what it asks for.
func TestCompactIsAtLeastTheMinimumTarget(t *testing.T) {
	pinned, err := Metrics{}.Pin("compactH", 20)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		line    int
		metrics Metrics
		want    int
	}{
		{"smallest line", 13, Metrics{}, 24},
		{"one under the minimum", 15, Metrics{}, 24},
		{"default line", 17, Metrics{}, 25},
		{"large line", 28, Metrics{}, 36},
		{"pinned by a theme", 13, pinned, 20},
	}
	for _, test := range tests {
		sizes := SizesFor(test.line, test.line, test.metrics)
		if sizes.Compact != test.want {
			t.Errorf("%s: compact %d, want %d", test.name, sizes.Compact, test.want)
		}
		if want := sizes.Compact + 2*sizes.NearGap; sizes.IconBtnW != want {
			t.Errorf("%s: icon button %d, want %d: it follows compact", test.name, sizes.IconBtnW, want)
		}
	}
}
