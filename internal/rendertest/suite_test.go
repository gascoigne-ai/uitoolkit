package rendertest

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// opaquePicture is a golden-sized picture of the backdrop with one mark.
func opaquePicture() *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, sceneW, sceneH))
	draw.Draw(picture, picture.Bounds(), image.NewUniform(backdrop), image.Point{}, draw.Src)
	picture.SetRGBA(5, 7, color.RGBA{200, 100, 3, 255})
	return picture
}

func pngOf(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func assertError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want one with %q", parts)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error = %q, want %q in it", err, part)
		}
	}
}

func TestGoldenRoundTrip(t *testing.T) {
	t.Run("an opaque picture comes back byte for byte", func(t *testing.T) {
		picture := opaquePicture()
		data, err := encodeGolden(picture)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := decodeGolden("mark", data)
		if err != nil {
			t.Fatal(err)
		}
		if decoded == nil || decoded.Rect != picture.Rect || !bytes.Equal(decoded.Pix, picture.Pix) {
			t.Errorf("decoded %v differs from what was encoded", decoded)
		}
	})
	t.Run("a PNG with an alpha channel is read", func(t *testing.T) {
		straight := image.NewNRGBA(image.Rect(0, 0, sceneW, sceneH))
		straight.SetNRGBA(1, 1, color.NRGBA{200, 100, 40, 128})
		decoded, err := decodeGolden("alpha", pngOf(t, straight))
		if err != nil {
			t.Fatal(err)
		}
		if decoded == nil || decoded.RGBAAt(1, 1) != (color.RGBA{100, 50, 20, 128}) {
			t.Errorf("pixel is not premultiplied: %v", decoded)
		}
	})
	whole := pngOf(t, opaquePicture())
	refused := []struct {
		name string
		data []byte
		want string
	}{
		{"another size", pngOf(t, image.NewRGBA(image.Rect(0, 0, 64, 64))), "64x64"},
		{"gray", pngOf(t, image.NewGray(image.Rect(0, 0, sceneW, sceneH))), "color model"},
		{"paletted", pngOf(t, image.NewPaletted(image.Rect(0, 0, sceneW, sceneH), color.Palette{backdrop})), "color model"},
		{"16 bits a channel", pngOf(t, image.NewRGBA64(image.Rect(0, 0, sceneW, sceneH))), "color model"},
		{"garbage", []byte("not a picture"), "invalid"},
		{"cut short", whole[:len(whole)/2], "not enough pixel data"},
		{"empty", nil, "EOF"},
	}
	for _, testCase := range refused {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeGolden("bad", testCase.data)
			assertError(t, err, "bad.png", testCase.want)
		})
	}
}

func TestWriteGoldenRefusals(t *testing.T) {
	plain := opaquePicture()
	plain.SetRGBA(5, 7, backdrop)
	seeThrough := opaquePicture()
	seeThrough.SetRGBA(0, 0, color.RGBA{1, 1, 1, 254})
	cases := []struct {
		name    string
		picture *image.RGBA
		want    string
	}{
		{"a picture that is not opaque", seeThrough, "not opaque"},
		{"the backdrop alone", plain, "only the backdrop"},
		{"another size", image.NewRGBA(image.Rect(0, 0, 4, 4)), "4x4"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			assertError(t, writeGolden(dir, "mark", testCase.picture), "mark", testCase.want)
			if _, err := os.Stat(filepath.Join(dir, "mark.png")); err == nil {
				t.Error("the refused golden was written")
			}
		})
	}
	t.Run("a good picture is written, its directory made", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "golden")
		if err := writeGolden(dir, "mark", opaquePicture()); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "mark.png"))
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := decodeGolden("mark", data)
		if err != nil || decoded == nil || !bytes.Equal(decoded.Pix, opaquePicture().Pix) {
			t.Errorf("the file does not hold the picture: %v", err)
		}
	})
	t.Run("goldens are not written with a tolerance", func(t *testing.T) {
		_, _, err := planSuite(scenes, Tolerance{MaxDelta: 1}, []SuiteOption{WriteGoldens(t.TempDir())})
		assertError(t, err, "tolerance")
	})
	t.Run("goldens are not written with a noise floor", func(t *testing.T) {
		_, _, err := planSuite(scenes, Tolerance{NoiseFloor: 2}, []SuiteOption{WriteGoldens(t.TempDir())})
		assertError(t, err, "tolerance")
	})
}

func TestOnlyRejectsAnUnknownName(t *testing.T) {
	listed := []scene{{name: "first"}, {name: "second"}, {name: "third"}}
	names := func(selected []scene) []string {
		var found []string
		for _, one := range selected {
			found = append(found, one.name)
		}
		return found
	}
	_, _, err := planSuite(listed, Tolerance{}, []SuiteOption{Only("first", "fourth")})
	assertError(t, err, `"fourth"`)
	cases := []struct {
		name    string
		options []SuiteOption
		want    []string
	}{
		{"no option keeps all", nil, []string{"first", "second", "third"}},
		{"the run order is the suite's", []SuiteOption{Only("third", "first")}, []string{"first", "third"}},
		{"a later Only wins", []SuiteOption{Only("first"), Only("second")}, []string{"second"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, selected, err := planSuite(listed, Tolerance{}, testCase.options)
			if err != nil {
				t.Fatal(err)
			}
			if got := names(selected); !slices.Equal(got, testCase.want) {
				t.Errorf("selected %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCheckSceneReportsAndKeepsTheFailure(t *testing.T) {
	got := opaquePicture()
	got.SetRGBA(9, 4, color.RGBA{32, 32, 43, 255})
	t.Run("within the tolerance nothing is written", func(t *testing.T) {
		dir := t.TempDir()
		if err := checkScene("mark", got, opaquePicture(), Tolerance{MaxDelta: 7, MaxPixels: 1}, dir); err != nil {
			t.Fatal(err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("wrote %v", entries)
		}
	})
	t.Run("within the noise floor nothing is written", func(t *testing.T) {
		dir := t.TempDir()
		if err := checkScene("mark", got, opaquePicture(), Tolerance{NoiseFloor: 7}, dir); err != nil {
			t.Fatal(err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("wrote %v", entries)
		}
	})
	t.Run("beyond it", func(t *testing.T) {
		dir := t.TempDir()
		err := checkScene("mark", got, opaquePicture(), Tolerance{}, dir)
		assertError(t, err, "1 pixels differ", "1 beyond the noise floor 0", "delta 7", "(9,4)", "mark.got.png", "mark.diff.png")
		for _, name := range []string{"mark.got.png", "mark.diff.png"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Error(err)
			}
		}
	})
}

func TestAMissingGoldenSaysHowToMakeIt(t *testing.T) {
	_, err := loadGolden("no-such-scene")
	assertError(t, err, "no golden testdata/golden/no-such-scene.png: regenerate in the CI container (see the doc comment)")
}

func TestEveryGoldenHasAScene(t *testing.T) {
	entries, err := fs.ReadDir(files, "testdata/golden")
	if err != nil {
		t.Skipf("no goldens: %v", err)
	}
	for _, entry := range entries {
		name, isPNG := strings.CutSuffix(entry.Name(), ".png")
		if !isPNG || !slices.ContainsFunc(scenes, func(listed scene) bool { return listed.name == name }) {
			t.Errorf("testdata/golden/%s belongs to no scene", entry.Name())
		}
	}
}

func TestEverySceneHasAGolden(t *testing.T) {
	if len(scenes) == 0 {
		t.Fatal("the suite has no scenes")
	}
	for _, listed := range scenes {
		picture, err := loadGolden(listed.name)
		if err != nil {
			t.Error(err)
			continue
		}
		if err := checkGolden(picture); err != nil {
			t.Errorf("golden of %q: %v", listed.name, err)
		}
	}
}
