package wgpurender

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// These tests run on the fake port: what the atlas holds, writes and releases
// shows without a GPU.

func monoSource(t testing.TB) *text.FontSource {
	t.Helper()
	source, err := text.NewFontSource(gomono.TTF)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

// glyphRects are the slots that the instances of a submission sample, each with
// its texture.
func glyphRects(fake *fakeGPU, work submission) []texels {
	var found []texels
	for _, encoded := range work.passes {
		first := encoded.first
		for _, run := range encoded.runs {
			for _, one := range work.instances[first : first+run.count] {
				if one.kind.shape() == shapeGlyph {
					at := image.Rect(0, 0, int(one.params[2]), int(one.params[3])).Add(image.Pt(int(one.params[0]), int(one.params[1])))
					found = append(found, texels{fake.made[fake.binds[run.bind]].texture, at})
				}
			}
			first += run.count
		}
	}
	return found
}

// texels is a rectangle of one texture.
type texels struct {
	texture webgpu.Texture
	at      image.Rectangle
}

func written(fake *fakeGPU) []texels {
	var found []texels
	for _, write := range fake.writes {
		found = append(found, texels{write.texture, write.region})
	}
	return found
}

func overlap(one, other texels) bool {
	return one.texture == other.texture && one.at.Overlaps(other.at)
}

// liveTextures is how many textures that were made to be written are not
// released.
func liveTextures(fake *fakeGPU) int { return len(fake.made) - releasedTextures(fake) }

func TestShelvesKeepSlotsApartAndInsideThePage(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	page := &atlasPage{}
	var slots []image.Rectangle
	for failures := 0; failures < 200; {
		size := image.Pt(1+random.IntN(60), 1+random.IntN(40))
		at, ok := page.place(size)
		if !ok {
			failures++
			continue
		}
		if at.Size() != size || !at.In(image.Rect(0, 0, pageSide, pageSide)) {
			t.Fatalf("a slot at %v for %v", at, size)
		}
		slots = append(slots, at)
	}

	if len(slots) < 1000 {
		t.Fatalf("%d slots placed in a page", len(slots))
	}
	for i, one := range slots {
		if slices.ContainsFunc(slots[i+1:], one.Overlaps) {
			t.Fatalf("slot %v lies on another", one)
		}
		held := slices.ContainsFunc(page.shelves, func(row shelf) bool {
			return row.top == one.Min.Y && one.Dy() <= row.height && row.height-one.Dy() < shelfStep && row.height%shelfStep == 0
		})
		if !held {
			t.Fatalf("slot %v lies on no shelf of its height", one)
		}
	}
}

func TestAtlasHitWritesAndAllocatesNothing(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(256, 64)
	face := render.Face{Source: monoSource(t), Size: 13}

	offscreen.DrawText(face, "Hello, world", 2, 2, red)

	// H e l o , w r d, and l and o at more than one place across a pixel.
	writes, made := len(fake.writes), len(fake.made)
	if writes < 8 || writes > 11 || made != 1 {
		t.Fatalf("%d writes and %d textures for the first draw", writes, made)
	}
	offscreen.DrawText(face, "Hello, world", 2, 2, red)
	if len(fake.writes) != writes || len(fake.made) != made {
		t.Errorf("a second draw made %d writes and %d textures", len(fake.writes)-writes, len(fake.made)-made)
	}
	offscreen.ReadPixels()
	if got := len(onlySubmission(t, fake).instances); got != 2*11 {
		t.Errorf("%d instances for two draws of 11 glyphs with ink", got)
	}
	// Warm: what a frame records fits in what the last one left.
	for range 300 {
		offscreen.DrawText(face, "Hello, world", 2, 2, red)
	}
	offscreen.ReadPixels()
	if got := testing.AllocsPerRun(200, func() { offscreen.DrawText(face, "Hello, world", 2, 2, red) }); got != 0 {
		t.Errorf("%v allocations a hit, want none", got)
	}
}

// A mask is made of the font, the size, the glyph and where the outline lies
// in it, and of nothing else.
func TestAtlasKeysOnWhatAMaskIsMadeOf(t *testing.T) {
	source, again := monoSource(t), monoSource(t)
	tests := []struct {
		name    string
		face    render.Face
		content string
		left    float64
		clr     color.RGBA
		writes  int
	}{
		{"the same", render.Face{Source: source, Size: 13}, "o", 4, red, 0},
		{"another color", render.Face{Source: source, Size: 13}, "o", 4, blue, 0},
		{"another place", render.Face{Source: source, Size: 13}, "o", 40, red, 0},
		{"another place between pixels", render.Face{Source: source, Size: 13}, "o", 4.3, red, 0},
		// The second o lies elsewhere in its pixel than the first.
		{"another bin", render.Face{Source: source, Size: 13}, "oo", 4, red, 1},
		{"another size", render.Face{Source: source, Size: 14}, "o", 4, red, 1},
		{"another source of the same font", render.Face{Source: again, Size: 13}, "o", 4, red, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := fakeDevice()
			offscreen := device.NewOffscreen(128, 32)
			offscreen.DrawText(render.Face{Source: source, Size: 13}, "o", 4, 2, red)
			if len(fake.writes) != 1 {
				t.Fatalf("%d writes for one glyph", len(fake.writes))
			}

			offscreen.DrawText(test.face, test.content, test.left, 2, test.clr)

			if got := len(fake.writes) - 1; got != test.writes {
				t.Errorf("%d writes more, want %d", got, test.writes)
			}
		})
	}
}

// code is deterministic lines of ASCII, as a code view shows them, with tabs
// already spaces as core hands text to a canvas.
func code(count int) []string {
	words := []string{"func", "(c *canvas)", "return", "if err != nil {", "}", "for i := range", "x, y", ":=", "[]byte{0x1f}",
		"// the quick brown fox jumps over the lazy dog", "\"%d: %v\\n\"", "<-done", "&Device{}", "|| !ok", "QUERY_MAX", "@#$^~`?"}
	random := rand.New(rand.NewPCG(7, 11))
	lines := make([]string, count)
	for i := range lines {
		var line strings.Builder
		line.WriteString(strings.Repeat("    ", random.IntN(4)))
		for range 2 + random.IntN(5) {
			fmt.Fprintf(&line, "%s %d ", words[random.IntN(len(words))], random.IntN(1000))
		}
		lines[i] = line.String()
	}
	return lines
}

// A code view scrolled through a long file, at each scale a window has, and then
// zoomed through many sizes, holds the atlas, its textures and the shaped
// lines within their bounds. It stands in for the scroll of the showcase, whose
// widgets need a window this renderer cannot open yet.
func TestCodeViewScrollKeepsTheAtlasBounded(t *testing.T) {
	const rowsShown, step, framesAScale = 40, 3, 500
	device, fake := fakeDevice()
	source := monoSource(t)
	lines := code(40_000)
	size := image.Pt(1600, 1200)
	faded := color.RGBA{50, 50, 50, 128}
	pageTextures := 0
	frame := func(face render.Face, first int) {
		t.Helper()
		main, err := device.beginFrame(mainView, webgpu.TextureFormatBGRA8Unorm, size)
		if err != nil {
			t.Fatal(err)
		}
		height := math.Ceil(face.Metrics().Ascent + face.Metrics().Descent)
		for row := range rowsShown {
			line := lines[(first+row)%len(lines)]
			// The two passes of core.Ctx.Text.
			main.DrawText(face, line, 8, 4+float64(row)*height, opaque)
			main.DrawText(face, line, 8, 4+float64(row)*height, faded)
		}
		endMain(t, device)

		pageTextures = max(pageTextures, liveTextures(fake))
		switch {
		case device.atlas.pagesOf(pageKept) > maxKeptPages:
			t.Fatalf("%v: kept pages %d > %d", face.Size, device.atlas.pagesOf(pageKept), maxKeptPages)
		// The end of a frame releases its overflow, so this is not whether it
		// made any: the count of textures released below is.
		case device.atlas.pagesOf(pageOverflow) != 0:
			t.Fatalf("%v: %d overflow pages after a frame", face.Size, device.atlas.pagesOf(pageOverflow))
		case liveTextures(fake) > maxKeptPages:
			t.Fatalf("%v: %d textures live", face.Size, liveTextures(fake))
		case len(device.deferred) != 0:
			t.Fatalf("%v: %d releases deferred after a frame", face.Size, len(device.deferred))
		// A slot of an atlas holds at least a shelf's height of texels, twice
		// over for a mask's two columns.
		case len(device.atlas.slots) > maxKeptPages*pageSide*pageSide/(2*shelfStep):
			t.Fatalf("%v: %d slots", face.Size, len(device.atlas.slots))
		case len(device.lines.lines) > maxCachedLines || device.lines.glyphs > maxCachedGlyphs:
			t.Fatalf("%v: %d lines of %d glyphs kept", face.Size, len(device.lines.lines), device.lines.glyphs)
		case device.atlas.dropped != 0:
			t.Fatalf("%v: %d glyphs dropped", face.Size, device.atlas.dropped)
		}
	}
	// The fake keeps all it is told, which here is too much to keep.
	forget := func() { fake.submitted, fake.writes = nil, nil }

	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		face := render.Face{Source: source, Size: 13 * scale}
		for i := range framesAScale {
			frame(face, i*step)
			if len(fake.submitted) != 1 || len(glyphRects(fake, fake.submitted[0])) < rowsShown*20 {
				t.Fatalf("%v: a frame drew no code", face.Size)
			}
			forget()
		}
		// Warm: a view already shown is drawn again from what is held.
		slots := len(device.atlas.slots)
		frame(face, (framesAScale-1)*step)
		if len(fake.writes) != 0 || len(device.atlas.slots) != slots {
			t.Errorf("%v: a warm frame made %d writes and %d slots", face.Size, len(fake.writes), len(device.atlas.slots)-slots)
		}
		forget()
	}

	// A kept page is released only with the whole atlas, so a texture released
	// was an overflow page. A steady scroll makes none.
	if got := releasedTextures(fake); got != 0 {
		t.Errorf("the scroll made %d overflow pages", got)
	}
	released := releasedTextures(fake)
	evicted, largest := 0, 0
	for i := range 200 {
		face := render.Face{Source: source, Size: 10 + float64(i)/2}
		before := len(device.atlas.slots)
		frame(face, i*step)
		if len(device.atlas.slots) < before {
			evicted++
		}
		largest = max(largest, len(device.atlas.slots))
		forget()
	}
	if evicted == 0 {
		t.Error("the zoom evicted nothing, so it proved nothing")
	}
	t.Logf("at most %d textures live after a frame; the zoom through 200 sizes ended %d frames with fewer slots than they began, held at most %d slots and made %d overflow pages",
		pageTextures, evicted, largest, releasedTextures(fake)-released)
}

// bigGlyph draws the i-th of many large glyphs, no two of one size, of which a
// page holds four.
func bigGlyph(canvas render.Canvas, source *text.FontSource, i int) {
	canvas.DrawText(render.Face{Source: source, Size: 660 + float64(i)/4}, "M", 0, 0, red)
}

const glyphsAPage = 4

// A write lands before the next submit, so a write over texels that an instance
// recorded since the last one samples would change a glyph already drawn.
func TestAtlasNeverRewritesTexelsRecordedThisFrame(t *testing.T) {
	device, fake := fakeDevice()
	source := monoSource(t)
	offscreen := device.NewOffscreen(1024, 1024)
	// An earlier frame fills the kept pages; the next one only hits half of
	// what they hold.
	const kept, hit = maxKeptPages * glyphsAPage, maxKeptPages * glyphsAPage / 2
	for i := range kept {
		bigGlyph(offscreen, source, i)
	}
	offscreen.ReadPixels()
	if device.atlas.pagesOf(pageKept) != maxKeptPages || device.atlas.pagesOf(pageOverflow) != 0 {
		t.Fatalf("%d kept and %d overflow pages after a full atlas", device.atlas.pagesOf(pageKept), device.atlas.pagesOf(pageOverflow))
	}
	fake.submitted, fake.writes = nil, nil

	for i := range hit {
		bigGlyph(offscreen, source, i)
	}
	if len(fake.writes) != 0 {
		t.Fatalf("%d writes for glyphs already held", len(fake.writes))
	}
	const fresh = 3 * kept
	for i := range fresh {
		bigGlyph(offscreen, source, kept+i)
	}
	if device.atlas.pagesOf(pageOverflow) == 0 || device.atlas.pagesOf(pageKept) != maxKeptPages {
		t.Fatalf("%d kept and %d overflow pages; the frame has to need more than it keeps", device.atlas.pagesOf(pageKept), device.atlas.pagesOf(pageOverflow))
	}
	offscreen.ReadPixels()

	recorded := glyphRects(fake, fake.submitted[0])
	if len(recorded) != hit+fresh {
		t.Fatalf("%d glyphs recorded, want %d", len(recorded), hit+fresh)
	}
	writes := written(fake)
	for i, one := range writes {
		for _, other := range writes[i+1:] {
			if overlap(one, other) {
				t.Fatalf("two writes of one frame lie on each other: %v and %v", one, other)
			}
		}
		for _, held := range recorded[:hit] {
			if overlap(one, held) {
				t.Fatalf("a write over %v, which a glyph recorded before it samples", held)
			}
		}
	}
}

func TestAtlasEvictsTheLeastRecentlyUsedPage(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	// A quarter of a page each, so a page holds four.
	quarter := image.Pt(pageSide/2, pageSide/2)
	key := func(i int) glyphKey { return glyphKey{id: text.GlyphID(i)} }
	hold := func(i int) *atlasPage {
		t.Helper()
		page, at, ok := device.placeGlyph(quarter)
		if !ok {
			t.Fatal("not placed")
		}
		device.atlas.keep(key(i), glyphSlot{kind: slotAtlas, page: page, at: at})
		return page
	}
	var pages []*atlasPage
	for i := range maxKeptPages * 4 {
		pages = append(pages, hold(i))
		offscreen.ReadPixels()
	}
	if device.atlas.pagesOf(pageKept) != maxKeptPages || pages[0] != pages[3] || pages[0] == pages[4] {
		t.Fatalf("%d pages kept for %d quarters", device.atlas.pagesOf(pageKept), maxKeptPages*4)
	}
	// A hit on a glyph of the first page makes the second the oldest.
	if _, ok := device.slotOf(key(0), quarter); !ok {
		t.Fatal("the first glyph is gone")
	}
	offscreen.ReadPixels()

	got := hold(100)

	if got != pages[4] {
		t.Errorf("the glyph went to another page than the least recently used")
	}
	for i := range maxKeptPages * 4 {
		if _, held := device.atlas.slots[key(i)]; held != (i < 4 || i >= 8) {
			t.Errorf("glyph %d held: %t", i, held)
		}
	}
}

// A page is emptied only when the epoch has not drawn with it. When every page
// holds a glyph that each frame draws, a new glyph goes to an overflow page,
// which does not outlive the frame: unless a page is emptied then, the glyph is
// made anew, with a page for it, in every frame after.
func TestAFullAtlasThatEveryFrameTouchesSettles(t *testing.T) {
	device, fake := fakeDevice()
	source := monoSource(t)
	offscreen := device.NewOffscreen(1024, 1024)
	for i := range maxKeptPages * glyphsAPage {
		bigGlyph(offscreen, source, i)
	}
	offscreen.ReadPixels()
	// One glyph of each page, and one the atlas has no room for.
	frame := func() {
		for page := range maxKeptPages {
			bigGlyph(offscreen, source, page*glyphsAPage)
		}
		bigGlyph(offscreen, source, 80)
		offscreen.ReadPixels()
	}
	for range maxKeptPages + 1 {
		frame()
	}
	writes, made := len(fake.writes), len(fake.made)

	for range 5 {
		frame()
	}

	if len(fake.writes) != writes || len(fake.made) != made {
		t.Errorf("five frames of the same glyphs made %d writes and %d textures", len(fake.writes)-writes, len(fake.made)-made)
	}
}

func TestOverflowPagesGoWhenTheEpochEnds(t *testing.T) {
	source := monoSource(t)
	broken := errors.New("validation failed")
	tests := []struct {
		name   string
		inside bool
		end    func(t *testing.T, device *Device, fake *fakeGPU, offscreen render.Offscreen)
		ends   bool
		// released is whether the textures are released at once.
		released bool
	}{
		{"end of a frame", true, func(t *testing.T, device *Device, _ *fakeGPU, _ render.Offscreen) { endMain(t, device) }, true, true},
		{"a frame that fails to end", true, func(t *testing.T, device *Device, fake *fakeGPU, _ render.Offscreen) {
			fake.submitErr = broken
			if err := device.endFrame(); !errors.Is(err, broken) {
				t.Fatalf("endFrame: %v", err)
			}
		}, true, false},
		{"a read outside a frame", false, func(_ *testing.T, _ *Device, _ *fakeGPU, offscreen render.Offscreen) { offscreen.ReadPixels() }, true, true},
		// The main pass of the frame is still to be submitted.
		{"a read inside a frame", true, func(_ *testing.T, _ *Device, _ *fakeGPU, offscreen render.Offscreen) { offscreen.ReadPixels() }, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := fakeDevice()
			offscreen := device.NewOffscreen(1024, 1024)
			if test.inside {
				beginMain(t, device)
			}
			for i := range (maxKeptPages + 2) * glyphsAPage {
				bigGlyph(offscreen, source, i)
			}
			overflow := device.atlas.pagesOf(pageOverflow)
			if overflow == 0 {
				t.Fatal("no overflow page")
			}
			slots := len(device.atlas.slots)

			test.end(t, device, fake, offscreen)

			if test.ends {
				if device.atlas.pagesOf(pageOverflow) != 0 || len(device.atlas.slots) >= slots {
					t.Errorf("%d overflow pages and %d of %d slots left", device.atlas.pagesOf(pageOverflow), len(device.atlas.slots), slots)
				}
			} else if device.atlas.pagesOf(pageOverflow) != overflow || len(device.atlas.slots) != slots {
				t.Errorf("%d overflow pages and %d slots, want %d and %d", device.atlas.pagesOf(pageOverflow), len(device.atlas.slots), overflow, slots)
			}
			want := 0
			if test.released {
				want = overflow
			}
			if got := releasedTextures(fake); got != want {
				t.Errorf("%d textures released, want %d", got, want)
			}
		})
	}
}

// A frame of more large glyphs than the pages it may have drops the rest.
func TestAFrameOverItsOverflowDrawsNoMoreGlyphs(t *testing.T) {
	device, fake := fakeDevice()
	source := monoSource(t)
	offscreen := device.NewOffscreen(1024, 1024)
	const pages = maxKeptPages + maxOverflowTexels/(pageSide*pageSide)
	const count = pages*glyphsAPage + 8
	for i := range count {
		bigGlyph(offscreen, source, i)
	}

	if got := len(device.atlas.pages); got != pages {
		t.Errorf("%d pages, want %d", got, pages)
	}
	if drawn, dropped := len(device.frame.offscreenInstances), device.atlas.dropped; drawn != pages*glyphsAPage || dropped != 8 {
		t.Errorf("%d glyphs drawn and %d dropped of %d", drawn, dropped, count)
	}
	offscreen.ReadPixels()
	bigGlyph(offscreen, source, count)
	if got := len(device.frame.offscreenInstances); got != 1 || liveTextures(fake) != maxKeptPages {
		t.Errorf("the next frame drew %d glyphs with %d textures live", got, liveTextures(fake))
	}
}

func TestGlyphsOffTheClipAreNotRasterised(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 32)
	face := render.Face{Source: monoSource(t), Size: 13}
	long := "abcdefghijklmnopqrstuvwxyz"

	offscreen.Sub(image.Rect(0, 0, 20, 32)).DrawText(face, long, 0, 2, red)
	offscreen.DrawText(face, long, 0, 100, red)
	offscreen.DrawText(face, long, -1000, 2, red)
	offscreen.DrawText(face, long, math.NaN(), 2, red)
	offscreen.DrawText(face, long, 0, math.Inf(1), red)
	offscreen.DrawText(face, long, 0, 2, color.RGBA{})

	// Gomono is 7.8 px wide at 13: three glyphs reach into 20 px.
	if got := len(device.frame.offscreenInstances); got < 3 || got > 4 {
		t.Errorf("%d glyphs recorded, want those in the clip alone", got)
	}
	if len(fake.writes) != len(device.frame.offscreenInstances) || len(device.atlas.slots) != len(fake.writes) {
		t.Errorf("%d writes and %d slots for %d glyphs shown", len(fake.writes), len(device.atlas.slots), len(device.frame.offscreenInstances))
	}
}

func TestGlyphsPastTheLargestMaskAreDrawnAsPaths(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 64)
	face := render.Face{Source: monoSource(t), Size: 900}

	offscreen.DrawText(face, "M", -100, -500, red)
	offscreen.DrawText(face, "M", -100, -500, blue)

	if len(device.atlas.pages) != 0 || len(device.paths.masks) != 1 || len(fake.writes) != 1 {
		t.Fatalf("%d pages, %d path masks, %d writes; want a path mask alone", len(device.atlas.pages), len(device.paths.masks), len(fake.writes))
	}
	offscreen.ReadPixels()
	instances := onlySubmission(t, fake).instances
	if len(instances) != 2 || instances[0].kind.shape() != shapePathMask {
		t.Errorf("instances %v, want two of the path", instances)
	}
	// The path is cut to the target.
	if got := fake.writes[0].region; !got.In(image.Rect(0, 0, 64, 64)) {
		t.Errorf("a mask of %v for a target of 64 by 64", got)
	}
}

// For a font with bitmap strikes the box of a glyph may be that of a strike,
// which need not hold the outline. The glyph is then drawn as a path, so that
// nothing of it is cut off. No test font has strikes: the box here is made.
func TestAGlyphThatDoesNotFitItsBoxIsDrawnAsAPath(t *testing.T) {
	source := monoSource(t)
	const size = 40
	glyph := source.AppendGlyphs(nil, "H", size)[0]
	narrow := glyph
	narrow.Mask.Max = narrow.Mask.Min.Add(image.Pt(narrow.Mask.Dx()/2, narrow.Mask.Dy()))
	drawn := func(one text.Glyph) (*image.RGBA, *Device) {
		device, target := modelOffscreen(64, 64)
		target.(*offscreen).drawGlyph(source, size, one, 4, 4, red)
		return target.ReadPixels(), device
	}

	whole, fitting := drawn(glyph)
	got, device := drawn(narrow)

	if len(fitting.paths.masks) != 0 || len(device.atlas.pages) != 0 || len(device.paths.masks) != 1 {
		t.Fatalf("%d paths for the glyph that fits; %d pages and %d paths for the other", len(fitting.paths.masks), len(device.atlas.pages), len(device.paths.masks))
	}
	right := 4 + narrow.Mask.Max.X
	beyond, off := 0, 0
	for y := range 64 {
		for x := range 64 {
			one, other := int(got.RGBAAt(x, y).A), int(whole.RGBAAt(x, y).A)
			if x >= right && one > 128 {
				beyond++
			}
			// The two cover alike but for their anti-aliasing.
			if one-other > 64 || other-one > 64 {
				off++
			}
		}
	}
	if beyond < 20 || off != 0 {
		t.Errorf("%d pixels right of the box and %d unlike the glyph in its own box", beyond, off)
	}
}

// A path has cubic curves alone: a quadratic one is the cubic whose control
// points lie two thirds of the way from each end to its control point.
func TestAnOutlineBecomesThePathOfTheSameCurves(t *testing.T) {
	outline := []text.OutlineSegment{
		{Op: text.OutlineMove, Args: [3][2]float32{{0, 0}}},
		{Op: text.OutlineQuad, Args: [3][2]float32{{30, 0}, {30, 30}}},
		{Op: text.OutlineLine, Args: [3][2]float32{{12, 30}}},
		{Op: text.OutlineQuad, Args: [3][2]float32{{0, 30}, {0, 18}}},
		{Op: text.OutlineCube, Args: [3][2]float32{{1, 2}, {3, 4}, {5, 6}}},
		{Op: text.OutlineQuad, Args: [3][2]float32{{8, 6}, {8, 9}}},
		{Op: text.OutlineQuad, Args: [3][2]float32{{8, 12}, {5, 12}}},
	}

	got := outlinePath(outline, 100, 200.5).Segments()

	want := &render.Path{}
	want.MoveTo(100, 200.5)
	want.CubicTo(120, 200.5, 130, 210.5, 130, 230.5)
	want.LineTo(112, 230.5)
	want.CubicTo(104, 230.5, 100, 226.5, 100, 218.5)
	want.CubicTo(101, 202.5, 103, 204.5, 105, 206.5)
	want.CubicTo(107, 206.5, 108, 207.5, 108, 209.5)
	want.CubicTo(108, 211.5, 107, 212.5, 105, 212.5)
	if !slices.Equal(got, want.Segments()) {
		t.Errorf("segments %v\nwant %v", got, want.Segments())
	}
}

// A glyph with a box and no outline is looked into once, and what is held of
// such glyphs is bounded.
func TestGlyphsWithoutAMaskOfTheirOwnAreRememberedAndBounded(t *testing.T) {
	device, fake := fakeDevice()
	source := monoSource(t)
	target := device.NewOffscreen(32, 32)
	space := source.AppendGlyphs(nil, " ", 13)[0]
	space.Mask = image.Rect(1, 1, 9, 9)
	draw := func(size float64) {
		target.(*offscreen).drawGlyph(source, size, space, 0, 0, red)
	}

	draw(13)
	draw(13)

	if len(device.atlas.slots) != 1 || len(fake.writes) != 0 || len(device.frame.offscreenInstances) != 0 {
		t.Fatalf("%d slots, %d writes, %d instances", len(device.atlas.slots), len(fake.writes), len(device.frame.offscreenInstances))
	}
	if got := device.atlas.slots[glyphKey{source: source, size: 13, id: space.ID, pen: space.Pen}].kind; got != slotNoInk {
		t.Errorf("a slot of kind %d, want no ink", got)
	}
	most := 0
	for i := range 3 * maxUnplacedSlots {
		draw(13 + float64(i)/1024)
		most = max(most, len(device.atlas.slots))
	}
	if most > maxUnplacedSlots {
		t.Errorf("%d slots held, want at most %d", most, maxUnplacedSlots)
	}
}

func TestDeviceLossDropsTheAtlas(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 32)
	face := render.Face{Source: monoSource(t), Size: 13}
	offscreen.DrawText(face, "lost", 2, 2, red)
	if len(device.atlas.pages) != 1 {
		t.Fatalf("%d pages before the loss", len(device.atlas.pages))
	}
	fake.submitErr = webgpu.DeviceError{Lost: true, Code: 1}
	expectPanic(t, errDeviceLost.Error(), func() { offscreen.ReadPixels() })

	if len(device.atlas.pages) != 0 || len(device.atlas.slots) != 0 || releasedTextures(fake) != 1 {
		t.Errorf("%d pages, %d slots, %d textures released", len(device.atlas.pages), len(device.atlas.slots), releasedTextures(fake))
	}
	writes := len(fake.writes)
	offscreen.DrawText(face, "gone", 2, 2, red)
	if len(fake.writes) != writes || len(device.frame.offscreenInstances) != 0 || len(device.atlas.pages) != 0 {
		t.Error("text was drawn on a lost device")
	}
}

// losingGPU loses its device when a texture to be written is made.
type losingGPU struct{ *fakeGPU }

func (losingGPU) newTexture(int, int, webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	return 0, 0, webgpu.DeviceError{Lost: true, Code: 1}
}

func TestALossWhileAPageIsMadeDrawsNothing(t *testing.T) {
	fake := newFakeGPU()
	device := newDeviceOn(losingGPU{fake}, deviceOptions{})
	offscreen := device.NewOffscreen(64, 32)

	offscreen.DrawText(render.Face{Source: monoSource(t), Size: 13}, "lost", 2, 2, red)

	if !device.lost || len(fake.writes) != 0 || len(device.frame.offscreenInstances) != 0 || len(device.atlas.slots) != 0 {
		t.Errorf("lost %t, %d writes, %d instances, %d slots", device.lost, len(fake.writes), len(device.frame.offscreenInstances), len(device.atlas.slots))
	}
}

func TestReleaseLetsGoOfTheAtlas(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 32)
	offscreen.DrawText(render.Face{Source: monoSource(t), Size: 13}, "bye", 2, 2, red)
	offscreen.ReadPixels()

	device.release()

	if len(fake.made) != 1 || releasedTextures(fake) != 1 || len(device.atlas.pages) != 0 || len(device.atlas.slots) != 0 || len(device.lines.lines) != 0 {
		t.Errorf("%d textures made, %d released; %d pages, %d slots, %d lines held",
			len(fake.made), releasedTextures(fake), len(device.atlas.pages), len(device.atlas.slots), len(device.lines.lines))
	}
}

func TestShapedLinesAreKeptAndBounded(t *testing.T) {
	source := monoSource(t)

	t.Run("a line drawn again is not shaped again", func(t *testing.T) {
		var cache lineCache
		first := cache.shaped(source, 13, "again")
		second := cache.shaped(source, 13, "again")
		if len(first) != 5 || len(second) != 5 || &first[0] != &second[0] || len(cache.lines) != 1 || cache.glyphs != 5 {
			t.Errorf("%d and %d glyphs, %d lines of %d kept", len(first), len(second), len(cache.lines), cache.glyphs)
		}
	})
	tests := map[string]struct {
		count  int
		length int
	}{
		"many lines": {3 * maxCachedLines, 4},
		"long lines": {100, maxCachedLineLength},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var cache lineCache
			most, glyphs := 0, 0
			for i := range test.count {
				line := fmt.Sprintf("%0*d", test.length, i)
				if got := cache.shaped(source, 13, line); len(got) != test.length {
					t.Fatalf("%d glyphs of %d", len(got), test.length)
				}
				most, glyphs = max(most, len(cache.lines)), max(glyphs, cache.glyphs)
			}
			if most > maxCachedLines || glyphs > maxCachedGlyphs || most == 0 {
				t.Errorf("at most %d lines of %d glyphs kept", most, glyphs)
			}
		})
	}
	t.Run("a long text is not kept", func(t *testing.T) {
		var cache lineCache
		line := strings.Repeat("a", maxCachedLineLength+1)
		if got := cache.shaped(source, 13, line); len(got) != len(line) || len(cache.lines) != 0 || cache.glyphs != 0 {
			t.Errorf("%d glyphs, %d lines of %d kept", len(got), len(cache.lines), cache.glyphs)
		}
	})
}

// A key with a size that is not a number never matches itself, so each draw
// would add one.
func TestASizeThatIsNoSizeDrawsAndKeepsNothing(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(64, 32)
	source := monoSource(t)
	for _, size := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, -13, 1<<16 + 1} {
		offscreen.DrawText(render.Face{Source: source, Size: size}, "no", 2, 2, red)
		offscreen.DrawText(render.Face{Source: source, Size: size}, "no", 2, 2, red)
	}

	if len(device.lines.lines) != 0 || len(device.atlas.slots) != 0 || len(fake.writes) != 0 || len(device.frame.offscreenInstances) != 0 {
		t.Errorf("%d lines, %d slots, %d writes, %d instances", len(device.lines.lines), len(device.atlas.slots), len(fake.writes), len(device.frame.offscreenInstances))
	}
}

type foreignFont struct{ render.FontSource }

func TestFontsOfOtherRenderersPanic(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	for name, face := range map[string]render.Face{"another renderer's": {Source: foreignFont{}, Size: 12}, "none": {}} {
		t.Run(name, func(t *testing.T) {
			expectPanic(t, "wgpurender: font source from another renderer", func() { offscreen.DrawText(face, "a", 0, 0, red) })
		})
	}
}
