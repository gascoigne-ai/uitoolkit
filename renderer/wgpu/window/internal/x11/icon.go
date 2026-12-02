package x11

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
)

const (
	// maxIconSide is the largest side of an icon. GLFW sets no limit; this one
	// keeps the arithmetic of the sizes from overflowing and is far beyond what
	// a window manager shows.
	maxIconSide = 1024
	// maxIconLongs is the most longs of all the images together: 8 MiB on the
	// wire, at 4 bytes an item, half of what BIG-REQUESTS allows. A larger
	// request fails with BadLength, which the error handler ignores, so the
	// icon would silently vanish: it is refused here instead.
	maxIconLongs = 1 << 21
)

// iconProperty is the value of _NET_WM_ICON, a property of type CARDINAL and
// format 32, for images: for each, in the order given, one long of the width,
// one of the height, then a long per pixel, row by row from the top. A long is
// 8 bytes on the 64-bit systems this runs on, little endian, and holds the
// pixel in its low 32 bits as 0xAARRGGBB.
//
// The alpha is straight, not premultiplied: the specification says nothing,
// and GLFW and the window managers treat it so. No images give no value and no
// error, which is no property. An image X cannot hold (nil, a side outside 1
// to maxIconSide, more than maxIconLongs longs in all) is an error, never a
// panic.
func iconProperty(images []image.Image) ([]byte, error) {
	if len(images) == 0 {
		return nil, nil
	}
	longs := 0
	for index, icon := range images {
		if icon == nil {
			return nil, fmt.Errorf("icon %d is nil", index)
		}
		size := icon.Bounds().Size()
		if size.X < 1 || size.X > maxIconSide || size.Y < 1 || size.Y > maxIconSide {
			return nil, fmt.Errorf("icon %d: a size of %dx%d: each side is 1 to %d", index, size.X, size.Y, maxIconSide)
		}
		longs += 2 + size.X*size.Y
		if longs > maxIconLongs {
			return nil, fmt.Errorf("icon %d: the icons hold more than %d longs", index, maxIconLongs)
		}
	}
	value := make([]byte, 0, longs*sizeofLong)
	for _, icon := range images {
		bounds := icon.Bounds()
		value = binary.LittleEndian.AppendUint64(value, uint64(bounds.Dx()))
		value = binary.LittleEndian.AppendUint64(value, uint64(bounds.Dy()))
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := color.NRGBAModel.Convert(icon.At(x, y)).(color.NRGBA)
				argb := uint64(pixel.A)<<24 | uint64(pixel.R)<<16 | uint64(pixel.G)<<8 | uint64(pixel.B)
				value = binary.LittleEndian.AppendUint64(value, argb)
			}
		}
	}
	return value, nil
}
