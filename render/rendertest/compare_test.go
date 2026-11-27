package rendertest_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render/rendertest"
)

func TestCompare(t *testing.T) {
	type pixel struct {
		x, y int
		clr  color.RGBA
	}
	cases := []struct {
		name       string
		got        []pixel
		wantPixels int
		wantWorst  uint8
		wantFirst  image.Point
	}{
		{name: "identical"},
		{name: "one pixel off by 9", got: []pixel{{1, 1, color.RGBA{B: 9}}}, wantPixels: 1, wantWorst: 9, wantFirst: image.Pt(1, 1)},
		{name: "a difference in alpha alone counts", got: []pixel{{0, 1, color.RGBA{A: 4}}}, wantPixels: 1, wantWorst: 4, wantFirst: image.Pt(0, 1)},
		{name: "the first is first in row order", got: []pixel{{0, 1, color.RGBA{B: 9}}, {2, 0, color.RGBA{G: 3}}},
			wantPixels: 2, wantWorst: 9, wantFirst: image.Pt(2, 0)},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			want := image.NewRGBA(image.Rect(0, 0, 3, 2))
			got := image.NewRGBA(want.Bounds())
			for _, changed := range testCase.got {
				got.SetRGBA(changed.x, changed.y, changed.clr)
			}
			found, err := rendertest.Compare(got, want)
			if err != nil {
				t.Fatal(err)
			}
			if found.Pixels != testCase.wantPixels || found.Worst != testCase.wantWorst || found.First != testCase.wantFirst {
				t.Errorf("difference = %d pixels, worst %d, first %v; want %d, %d, %v",
					found.Pixels, found.Worst, found.First, testCase.wantPixels, testCase.wantWorst, testCase.wantFirst)
			}
			if found.Diff == nil || found.Diff.Bounds() != want.Bounds() {
				t.Fatalf("Diff = %v, want an image of bounds %v", found.Diff, want.Bounds())
			}
			for y := range 2 {
				for x := range 3 {
					expected := color.RGBA{A: 255}
					if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
						expected = color.RGBA{R: 255, A: 255}
					}
					if pixel := found.Diff.RGBAAt(x, y); pixel != expected {
						t.Errorf("Diff at %d,%d = %v, want %v", x, y, pixel, expected)
					}
				}
			}
		})
	}
}

func TestCompareRefusesDifferentBounds(t *testing.T) {
	_, err := rendertest.Compare(image.NewRGBA(image.Rect(0, 0, 3, 2)), image.NewRGBA(image.Rect(0, 0, 2, 3)))
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("(0,0)-(2,3)")) {
		t.Errorf("error = %v, want one naming both bounds", err)
	}
}

func TestDifferenceWithin(t *testing.T) {
	found := rendertest.Difference{Pixels: 2, Worst: 9}
	cases := []struct {
		name      string
		found     rendertest.Difference
		tolerance rendertest.Tolerance
		want      bool
	}{
		{"nothing differs", rendertest.Difference{}, rendertest.Tolerance{}, true},
		{"exact", found, rendertest.Tolerance{}, false},
		{"enough of both", found, rendertest.Tolerance{MaxDelta: 9, MaxPixels: 2}, true},
		{"too small a delta", found, rendertest.Tolerance{MaxDelta: 8, MaxPixels: 2}, false},
		{"too few pixels", found, rendertest.Tolerance{MaxDelta: 9, MaxPixels: 1}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.found.Within(testCase.tolerance); got != testCase.want {
				t.Errorf("Within(%+v) = %v, want %v", testCase.tolerance, got, testCase.want)
			}
		})
	}
}
