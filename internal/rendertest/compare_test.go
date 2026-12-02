package rendertest_test

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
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
		// wantDeltas counts the differing pixels by gap; the rest are equal.
		wantDeltas map[int]int
	}{
		{name: "identical"},
		{name: "one pixel off by 9", got: []pixel{{1, 1, color.RGBA{B: 9}}}, wantPixels: 1, wantWorst: 9, wantFirst: image.Pt(1, 1),
			wantDeltas: map[int]int{9: 1}},
		{name: "a difference in alpha alone counts", got: []pixel{{0, 1, color.RGBA{A: 4}}}, wantPixels: 1, wantWorst: 4, wantFirst: image.Pt(0, 1),
			wantDeltas: map[int]int{4: 1}},
		{name: "the first is first in row order", got: []pixel{{0, 1, color.RGBA{B: 9}}, {2, 0, color.RGBA{G: 3}}},
			wantPixels: 2, wantWorst: 9, wantFirst: image.Pt(2, 0), wantDeltas: map[int]int{3: 1, 9: 1}},
		{name: "pixels are counted by their worst gap", got: []pixel{{0, 0, color.RGBA{R: 2, B: 9}}, {1, 0, color.RGBA{G: 3}}, {2, 1, color.RGBA{R: 3, A: 1}}},
			wantPixels: 3, wantWorst: 9, wantFirst: image.Pt(0, 0), wantDeltas: map[int]int{3: 2, 9: 1}},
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
			var wantDeltas [256]int
			wantDeltas[0] = 3*2 - testCase.wantPixels
			for gap, count := range testCase.wantDeltas {
				wantDeltas[gap] = count
			}
			for gap, count := range found.Deltas {
				if count != wantDeltas[gap] {
					t.Errorf("Deltas[%d] = %d, want %d", gap, count, wantDeltas[gap])
				}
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

// deltas counts pixels by gap, as Compare fills Difference.Deltas.
func deltas(counts map[int]int) (filled [256]int) {
	for gap, count := range counts {
		filled[gap] = count
	}
	return filled
}

func TestDifferenceBeyond(t *testing.T) {
	counted := rendertest.Difference{Pixels: 3, Worst: 9, Deltas: deltas(map[int]int{0: 5, 3: 2, 9: 1})}
	cases := []struct {
		name  string
		found rendertest.Difference
		floor uint8
		want  int
	}{
		{"floor 0 is every differing pixel", counted, 0, 3},
		{"floor 0 is Pixels without Deltas", rendertest.Difference{Pixels: 2, Worst: 9}, 0, 2},
		{"a floor below every gap drops none", counted, 2, 3},
		{"a floor at a gap drops its pixels", counted, 3, 1},
		{"a floor at the worst gap drops all", counted, 9, 0},
		{"the highest floor drops all", counted, 255, 0},
		{"no fewer than none", rendertest.Difference{Pixels: 1, Worst: 3, Deltas: deltas(map[int]int{3: 2})}, 3, 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.found.Beyond(testCase.floor); got != testCase.want {
				t.Errorf("Beyond(%d) = %d, want %d", testCase.floor, got, testCase.want)
			}
		})
	}
}

// With no noise floor the decision is the one made before there was a floor.
func TestNoFloorDecidesAsBefore(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	picture := func() *image.RGBA {
		drawn := image.NewRGBA(image.Rect(0, 0, 3, 2))
		for i := range drawn.Pix {
			if random.IntN(4) == 0 {
				drawn.Pix[i] = uint8(random.IntN(13))
			}
		}
		return drawn
	}
	var forgiven, refused int
	for range 2000 {
		found, err := rendertest.Compare(picture(), picture())
		if err != nil {
			t.Fatal(err)
		}
		tolerance := rendertest.Tolerance{MaxDelta: uint8(random.IntN(14)), MaxPixels: random.IntN(8)}
		before := found.Pixels == 0 || (found.Pixels <= tolerance.MaxPixels && found.Worst <= tolerance.MaxDelta)
		if got := found.Within(tolerance); got != before {
			t.Fatalf("Within(%+v) = %v, want %v for %d pixels, worst %d", tolerance, got, before, found.Pixels, found.Worst)
		}
		if before {
			forgiven++
		} else {
			refused++
		}
	}
	if forgiven == 0 || refused == 0 {
		t.Fatalf("%d forgiven and %d refused: the pairs must give both", forgiven, refused)
	}
}

func TestDifferenceWithin(t *testing.T) {
	found := rendertest.Difference{Pixels: 2, Worst: 9}
	noise := rendertest.Difference{Pixels: 2, Worst: 3, Deltas: deltas(map[int]int{3: 2})}
	mixed := rendertest.Difference{Pixels: 3, Worst: 9, Deltas: deltas(map[int]int{3: 2, 9: 1})}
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
		{"only noise needs no limits", noise, rendertest.Tolerance{NoiseFloor: 3}, true},
		{"noise is not counted against MaxPixels", mixed, rendertest.Tolerance{NoiseFloor: 3, MaxDelta: 9, MaxPixels: 1}, true},
		{"a pixel above the floor needs MaxPixels", mixed, rendertest.Tolerance{NoiseFloor: 3, MaxDelta: 9}, false},
		{"a pixel above the floor is held to MaxDelta", mixed, rendertest.Tolerance{NoiseFloor: 3, MaxDelta: 8, MaxPixels: 1}, false},
		{"a MaxDelta below the floor forgives no counted pixel", mixed, rendertest.Tolerance{NoiseFloor: 3, MaxDelta: 2, MaxPixels: 3}, false},
		{"the highest floor forgives all", mixed, rendertest.Tolerance{NoiseFloor: 255}, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.found.Within(testCase.tolerance); got != testCase.want {
				t.Errorf("Within(%+v) = %v, want %v", testCase.tolerance, got, testCase.want)
			}
		})
	}
}
