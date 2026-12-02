package draw

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// noiseFloor is the channel gap that counts as how a blend rounds.
const noiseFloor = 2

// drawnAndGolden is what device draws of a scene, and the scene's golden.
func drawnAndGolden(t *testing.T, device render.Device, name string) (got, want *image.RGBA) {
	t.Helper()
	drawn := t.TempDir()
	rendertest.RunSuite(t, device, rendertest.Tolerance{}, rendertest.Only(name), rendertest.WriteGoldens(drawn))
	return readPicture(t, filepath.Join(drawn, name+".png")), goldenOf(t, name)
}

func goldenOf(t *testing.T, name string) *image.RGBA {
	t.Helper()
	return readPicture(t, filepath.Join("..", "..", "..", "..", "internal", "rendertest", "testdata", "golden", name+".png"))
}

// pathScenes are the scenes whose paths have sloped or curved edges, which may
// be further from their goldens than the noise floor.
var pathScenes = map[string]bool{
	"fill-path": true, "stroke-path-caps": true, "stroke-path-joins": true, "offscreen": true, "sub-pictures": true,
}

// onEdge reports whether a neighbour of the pixel differs from it by more than
// the noise floor.
func onEdge(picture *image.RGBA, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if at := image.Pt(x+dx, y+dy); at.In(picture.Rect) && gap(picture.RGBAAt(x, y), picture.RGBAAt(at.X, at.Y)) > noiseFloor {
				return true
			}
		}
	}
	return false
}

func gap(a, b color.RGBA) int {
	widest := 0
	for _, pair := range [4][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
		widest = max(widest, int(max(pair[0], pair[1])-min(pair[0], pair[1])))
	}
	return widest
}

// differsOnlyOnPathEdges holds a scene to its golden within the noise floor,
// all but the anti-aliased edges of its paths, if it has any: a pixel next to a
// change of color in the picture and in the golden alike. Inside a shape, and
// where one of the two has an edge and the other none (a shape, a hole or a
// seam too many or too few), no pixel may differ. A scene's limits, which count
// pixels anywhere, could not tell a wrong inside from a rough edge.
func differsOnlyOnPathEdges(t *testing.T, device render.Device, name string) {
	t.Helper()
	got, want := drawnAndGolden(t, device, name)
	failures := 0
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			if gap(got.RGBAAt(x, y), want.RGBAAt(x, y)) <= noiseFloor || pathScenes[name] && onEdge(got, x, y) && onEdge(want, x, y) {
				continue
			}
			if failures++; failures <= 5 {
				t.Errorf("%s: pixel %d,%d is %v, the golden %v, off the edge of a path", name, x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
			}
		}
	}
	if failures > 5 {
		t.Errorf("%s: %d such pixels in all", name, failures)
	}
}

// logDifferences logs how far each of the scenes device draws is from its
// golden, and keeps the pictures and where they differ (go test -artifacts).
func logDifferences(t *testing.T, device render.Device, names []string) {
	t.Helper()
	drawn := t.ArtifactDir()
	rendertest.RunSuite(t, device, rendertest.Tolerance{}, rendertest.Only(names...), rendertest.WriteGoldens(drawn))
	for _, name := range names {
		found, err := rendertest.Compare(readPicture(t, filepath.Join(drawn, name+".png")), goldenOf(t, name))
		if err != nil {
			t.Fatal(err)
		}
		writePicture(t, filepath.Join(drawn, name+".diff.png"), found.Diff)
		t.Logf("%-18s %5d pixels differ, %4d beyond %d, worst %d, first %v",
			name, found.Pixels, found.Beyond(noiseFloor), noiseFloor, found.Worst, found.First)
	}
}

func writePicture(t *testing.T, path string, picture *image.RGBA) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(file, picture), file.Close()); err != nil {
		t.Fatal(err)
	}
}

func readPicture(t *testing.T, path string) *image.RGBA {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(decoded.Bounds())
	draw.Draw(picture, picture.Rect, decoded, picture.Rect.Min, draw.Src)
	return picture
}
