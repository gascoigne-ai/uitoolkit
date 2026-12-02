package rendertest

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// files are the font of the text scenes and the goldens. They are embedded so
// that a renderer in any module runs the suite without knowing where this
// package lies; a directory the caller passes in was rejected for that reason.
// Revisit past about 2 MB, or if a renderer needs goldens of its own. The
// pattern is the whole of testdata, so that the package builds before the
// first golden is written.
//
//go:embed testdata
var files embed.FS

const (
	fontFile  = "testdata/LiberationSans-Regular.ttf"
	goldenDir = "testdata/golden"
)

// suiteConfig is what the options of one run set.
type suiteConfig struct {
	// only names the scenes to run; empty runs all of them. It is a slice
	// searched in full because the suite is a handful of scenes.
	only []string
	// writeDir, when set, makes the run write goldens there and compare
	// nothing.
	writeDir string
}

// SuiteOption changes one run of RunSuite.
type SuiteOption func(*suiteConfig)

// Only runs the named scenes alone, in the order of the suite, so that a
// renderer being written is held to the scenes it can draw. A name no scene
// has fails the run. Only with no name keeps every scene.
func Only(names ...string) SuiteOption {
	return func(config *suiteConfig) { config.only = names }
}

// WriteGoldens makes the run write what it draws to dir, one <scene>.png each,
// instead of comparing it. Only the reference renderer does this, with a zero
// tolerance; any other tolerance fails the run.
func WriteGoldens(dir string) SuiteOption {
	return func(config *suiteConfig) { config.writeDir = dir }
}

// RunSuite draws the scenes of the suite with the renderer behind device, each
// in a subtest named after the scene, and compares each picture with its
// golden. A renderer passes when every picture is within tolerance, which it
// declares itself. A renderer needs NewFontSource, NewOffscreen, Clear,
// ReadPixels and FillRect before it can pass any scene; Only picks the scenes
// it is ready for.
//
// The scenes run one after another on one surface, never in parallel. A
// failing scene writes <scene>.got.png and <scene>.diff.png to its artifact
// directory, which go test -artifacts keeps.
//
// The reference is the Ebitengine renderer at a zero tolerance, and the
// goldens are what it draws on Linux amd64 in the image CI uses, under Xvfb
// and Mesa; other machines round differently. After a change of a scene,
// regenerate them there, from the root of the repository, with
//
//	xvfb-run -a go test -race ./renderer/ebiten/... -update
//
// and look at every picture that changed.
func RunSuite(t *testing.T, device render.Device, tolerance Tolerance, opts ...SuiteOption) {
	t.Helper()
	config, selected, err := planSuite(scenes, tolerance, opts)
	if err != nil {
		t.Fatal(err)
	}
	font, err := loadFont(device)
	if err != nil {
		t.Fatal(err)
	}
	surface := device.NewOffscreen(sceneW, sceneH)
	t.Cleanup(surface.Release)
	on := stage{device: device, font: font}
	for _, listed := range selected {
		t.Run(listed.name, func(t *testing.T) {
			got := paintScene(on, surface, listed)
			checkOrWriteGolden(t, config.writeDir, listed.name, got, tolerance)
		})
	}
}

// checkOrWriteGolden writes got as the golden picture of the scene name when
// writeDir is set, and otherwise compares it with the golden picture.
func checkOrWriteGolden(t *testing.T, writeDir, name string, got *image.RGBA, tolerance Tolerance) {
	t.Helper()
	if writeDir != "" {
		if err := writeGolden(writeDir, name, got); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := loadGolden(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkScene(name, got, want, tolerance, t.ArtifactDir()); err != nil {
		t.Error(err)
	}
}

// planSuite applies opts and picks the scenes of all to run.
func planSuite(all []scene, tolerance Tolerance, opts []SuiteOption) (suiteConfig, []scene, error) {
	var config suiteConfig
	for _, option := range opts {
		option(&config)
	}
	if config.writeDir != "" && tolerance != (Tolerance{}) {
		return config, nil, fmt.Errorf("goldens are written by the reference renderer only, whose tolerance is zero, not %+v", tolerance)
	}
	if len(config.only) == 0 {
		return config, all, nil
	}
	for _, name := range config.only {
		if !slices.ContainsFunc(all, func(listed scene) bool { return listed.name == name }) {
			return config, nil, fmt.Errorf("no scene %q", name)
		}
	}
	var selected []scene
	for _, listed := range all {
		if slices.Contains(config.only, listed.name) {
			selected = append(selected, listed)
		}
	}
	return config, selected, nil
}

func loadFont(device render.Device) (render.FontSource, error) {
	data, err := files.ReadFile(fontFile)
	if err != nil {
		return nil, fmt.Errorf("read the font of the suite: %w", err)
	}
	font, err := device.NewFontSource(data)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", fontFile, err)
	}
	return font, nil
}

// paintScene draws one scene over the backdrop and returns the picture.
func paintScene(on stage, surface render.Offscreen, painted scene) *image.RGBA {
	surface.Clear()
	surface.FillRect(render.Box{X1: sceneW, Y1: sceneH}, backdrop)
	painted.draw(on, surface)
	return surface.ReadPixels()
}

// goldenPath is where the golden of a scene lies in this package.
func goldenPath(name string) string { return goldenDir + "/" + name + ".png" }

// loadGolden reads the golden of a scene as it was when the package was built.
func loadGolden(name string) (*image.RGBA, error) {
	data, err := files.ReadFile(goldenPath(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no golden %s: regenerate in the CI container (see the doc comment)", goldenPath(name))
	}
	if err != nil {
		return nil, fmt.Errorf("read golden %s: %w", goldenPath(name), err)
	}
	return decodeGolden(name, data)
}

// decodeGolden reads the PNG of a golden. The size is checked before any pixel
// is decoded, so that a wrong file cannot ask for a huge picture.
func decodeGolden(name string, data []byte) (*image.RGBA, error) {
	header, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("golden %s: %w", goldenPath(name), err)
	}
	if header.Width != sceneW || header.Height != sceneH {
		return nil, fmt.Errorf("golden %s: the size is %dx%d, want %dx%d",
			goldenPath(name), header.Width, header.Height, sceneW, sceneH)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("golden %s: %w", goldenPath(name), err)
	}
	switch picture := decoded.(type) {
	case *image.RGBA:
		return picture, nil
	case *image.NRGBA:
		premultiplied := image.NewRGBA(picture.Rect)
		draw.Draw(premultiplied, premultiplied.Rect, picture, picture.Rect.Min, draw.Src)
		return premultiplied, nil
	}
	return nil, fmt.Errorf("golden %s: the color model of %T is not 8-bit RGB or RGBA", goldenPath(name), decoded)
}

func encodeGolden(picture *image.RGBA) ([]byte, error) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		return nil, fmt.Errorf("encode a picture: %w", err)
	}
	return encoded.Bytes(), nil
}

// checkGolden refuses a picture that cannot be a golden. An opaque picture
// reads back from a PNG byte for byte, and a scene that shows nothing would
// pass a renderer that draws nothing.
func checkGolden(picture *image.RGBA) error {
	if size := picture.Rect.Size(); size != image.Pt(sceneW, sceneH) {
		return fmt.Errorf("the size is %dx%d, want %dx%d", size.X, size.Y, sceneW, sceneH)
	}
	if !picture.Opaque() {
		return errors.New("the picture is not opaque")
	}
	for y := range sceneH {
		for x := range sceneW {
			if picture.RGBAAt(x, y) != backdrop {
				return nil
			}
		}
	}
	return errors.New("the picture shows only the backdrop")
}

func writeGolden(dir, name string, picture *image.RGBA) error {
	if err := checkGolden(picture); err != nil {
		return fmt.Errorf("golden of %s: %w", name, err)
	}
	return writePicture(filepath.Join(dir, name+".png"), picture)
}

// writePicture writes picture to path as a PNG, making its directory.
func writePicture(path string, picture *image.RGBA) error {
	data, err := encodeGolden(picture)
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// checkScene compares the picture of a scene with its golden. Beyond the
// tolerance it keeps the picture and the difference in artifactDir and returns
// an error that says how far off it is.
func checkScene(name string, got, want *image.RGBA, tolerance Tolerance, artifactDir string) error {
	found, err := Compare(got, want)
	if err != nil {
		return err
	}
	if found.Within(tolerance) {
		return nil
	}
	gotPath := filepath.Join(artifactDir, name+".got.png")
	diffPath := filepath.Join(artifactDir, name+".diff.png")
	if err := errors.Join(writePicture(gotPath, got), writePicture(diffPath, found.Diff)); err != nil {
		return err
	}
	return fmt.Errorf("%d pixels differ, %d beyond the noise floor %d, worst channel delta %d, first at %v; see %s and %s (go test -artifacts keeps them)",
		found.Pixels, found.Beyond(tolerance.NoiseFloor), tolerance.NoiseFloor, found.Worst, found.First, gotPath, diffPath)
}
