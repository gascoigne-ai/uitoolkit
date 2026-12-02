package x11

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"
	"testing"
)

// longs reads value as the C longs of a property of format 32.
func longs(t *testing.T, value []byte) []uint64 {
	t.Helper()
	if len(value)%sizeofLong != 0 {
		t.Fatalf("the value is %d bytes, not a whole number of longs", len(value))
	}
	var read []uint64
	for ; len(value) > 0; value = value[sizeofLong:] {
		read = append(read, binary.LittleEndian.Uint64(value))
	}
	return read
}

func TestIconPropertyIsTheSizeThenARGBRows(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	icon.SetNRGBA(0, 0, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	icon.SetNRGBA(1, 0, color.NRGBA{R: 4, G: 5, B: 6, A: 255})
	icon.SetNRGBA(0, 1, color.NRGBA{R: 7, G: 8, B: 9, A: 255})
	icon.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 11, B: 12, A: 255})

	value, err := iconProperty([]image.Image{icon})

	if err != nil {
		t.Fatal(err)
	}
	if len(value) != 6*sizeofLong {
		t.Errorf("the value is %d bytes, want 6 longs of %d", len(value), sizeofLong)
	}
	want := []uint64{2, 2, 0xff010203, 0xff040506, 0xff070809, 0xff0a0b0c}
	if got := longs(t, value); !slices.Equal(got, want) {
		t.Errorf("the value is %#x, want %#x", got, want)
	}
}

func TestIconPropertyKeepsAlphaStraight(t *testing.T) {
	pixel := func(icon draw.Image, value color.Color) image.Image {
		icon.Set(0, 0, value)
		return icon
	}
	rect := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		icon image.Image
		want uint64
	}{
		{"a straight pixel of almost no alpha", pixel(image.NewNRGBA(rect), color.NRGBA{R: 200, G: 100, B: 50, A: 1}), 0x01c86432},
		{"a premultiplied pixel is made straight", pixel(image.NewRGBA(rect), color.RGBA{R: 100, A: 128}), 0x80c70000},
		{"opaque white", pixel(image.NewNRGBA(rect), color.NRGBA{R: 255, G: 255, B: 255, A: 255}), 0xffffffff},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := iconProperty([]image.Image{test.icon})

			if err != nil {
				t.Fatal(err)
			}
			if got := longs(t, value); len(got) != 3 || got[2] != test.want {
				t.Errorf("the value is %#x, want one pixel of %#x", got, test.want)
			}
		})
	}
}

func TestIconPropertyHoldsEverySizeInOrder(t *testing.T) {
	small, large := image.NewNRGBA(image.Rect(0, 0, 16, 16)), image.NewNRGBA(image.Rect(0, 0, 32, 32))

	value, err := iconProperty([]image.Image{small, large})

	if err != nil {
		t.Fatal(err)
	}
	got := longs(t, value)
	if len(got) != 2+256+2+1024 {
		t.Fatalf("the value is %d longs, want %d", len(got), 2+256+2+1024)
	}
	if got[0] != 16 || got[1] != 16 || got[2+256] != 32 || got[2+256+1] != 32 {
		t.Errorf("the sizes are %v and %v at 0 and 258, want 16x16 then 32x32", got[:2], got[258:260])
	}

	value, err = iconProperty([]image.Image{large, small})

	if err != nil {
		t.Fatal(err)
	}
	if got := longs(t, value); got[0] != 32 {
		t.Errorf("the first size is %d, want the order given, 32 first", got[0])
	}
}

func TestIconPropertyReadsFromTheBoundsMin(t *testing.T) {
	whole := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	whole.SetNRGBA(2, 3, color.NRGBA{R: 9, A: 255})
	offset := image.NewNRGBA(image.Rect(5, 7, 7, 8))
	offset.SetNRGBA(5, 7, color.NRGBA{R: 1, A: 255})
	offset.SetNRGBA(6, 7, color.NRGBA{R: 2, A: 255})

	tests := []struct {
		name string
		icon image.Image
		want []uint64
	}{
		{"an image away from the origin", offset, []uint64{2, 1, 0xff010000, 0xff020000}},
		{"a sub image", whole.SubImage(image.Rect(2, 3, 4, 4)), []uint64{2, 1, 0xff090000, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := iconProperty([]image.Image{test.icon})

			if err != nil {
				t.Fatal(err)
			}
			if got := longs(t, value); !slices.Equal(got, test.want) {
				t.Errorf("the value is %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestNoIconSetsNoProperty(t *testing.T) {
	for name, images := range map[string][]image.Image{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			value, err := iconProperty(images)

			if value != nil || err != nil {
				t.Errorf("iconProperty returned %v, %v, want neither", value, err)
			}
		})
	}
}

func TestIconPropertyRefusesWhatXCannotHold(t *testing.T) {
	fine := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	tests := []struct {
		name     string
		images   []image.Image
		contains string
	}{
		{"a nil image", []image.Image{fine, nil}, "icon 1 is nil"},
		{"no pixels", []image.Image{image.NewNRGBA(image.Rect(0, 0, 0, 16))}, "icon 0: a size of 0x16"},
		{"a side past the limit", []image.Image{fine, image.NewNRGBA(image.Rect(0, 0, maxIconSide+1, 1))},
			"icon 1: a size of 1025x1"},
		{"more pixels than the request holds", []image.Image{
			image.NewNRGBA(image.Rect(0, 0, 1024, 1024)), image.NewNRGBA(image.Rect(0, 0, 1024, 1024)),
			image.NewNRGBA(image.Rect(0, 0, 1024, 1024))}, "icon"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := iconProperty(test.images)

			if err == nil || value != nil || !strings.Contains(err.Error(), test.contains) {
				t.Errorf("iconProperty returned %d bytes, %v, want no value and an error that says %q", len(value), err, test.contains)
			}
		})
	}
}
