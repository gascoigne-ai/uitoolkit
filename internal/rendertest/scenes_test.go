package rendertest

import (
	"image"
	"image/draw"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

func TestSceneNamesAreUniqueAndFileSafe(t *testing.T) {
	if len(scenes) == 0 {
		t.Fatal("the suite has no scenes")
	}
	safe := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, listed := range scenes {
		if !safe.MatchString(listed.name) {
			t.Errorf("scene name %q is not lower case words joined by hyphens", listed.name)
		}
		if seen[listed.name] {
			t.Errorf("scene name %q is used twice", listed.name)
		}
		seen[listed.name] = true
	}
}

// recordingDevice is a Device of fakes that keeps what a scene asked it for.
type recordingDevice struct {
	offscreens []*Offscreen
	images     []*image.RGBA // the content of every NewImage
}

func (d *recordingDevice) NewFontSource([]byte) (render.FontSource, error) {
	return &FixedFont{AdvanceEm: 0.5, AscentEm: 0.9, DescentEm: 0.2}, nil
}

func (d *recordingDevice) NewOffscreen(width, height int) render.Offscreen {
	made := NewOffscreen(width, height)
	d.offscreens = append(d.offscreens, made)
	return made
}

func (d *recordingDevice) NewImage(source image.Image) render.Image {
	content := image.NewRGBA(source.Bounds())
	draw.Draw(content, content.Bounds(), source, source.Bounds().Min, draw.Src)
	d.images = append(d.images, content)
	return &Image{Rect: source.Bounds()}
}

// subSpy notes the depth and the result of every Sub.
type subSpy struct {
	render.Canvas
	depth int
	subs  *[]subCall
}

type subCall struct {
	depth          int
	parent, bounds image.Rectangle
}

func (spy subSpy) Sub(clip image.Rectangle) render.Canvas {
	part := spy.Canvas.Sub(clip)
	*spy.subs = append(*spy.subs, subCall{spy.depth + 1, spy.Bounds(), part.Bounds()})
	return subSpy{Canvas: part, depth: spy.depth + 1, subs: spy.subs}
}

// spySurface is a fake surface whose Subs are watched.
type spySurface struct {
	*Offscreen
	subs *[]subCall
}

func (s spySurface) Sub(clip image.Rectangle) render.Canvas {
	return subSpy{Canvas: s.Offscreen, subs: s.subs}.Sub(clip)
}

// recording is what one scene did on fakes.
type recording struct {
	surface []Op   // what reached the surface, the runner's Clear and backdrop first
	other   [][]Op // what reached each offscreen the scene made
	subs    []subCall
	device  *recordingDevice
}

func record(painted scene) recording {
	device := &recordingDevice{}
	font, _ := device.NewFontSource(nil)
	surface := NewOffscreen(sceneW, sceneH)
	var subs []subCall
	paintScene(stage{device: device, font: font}, spySurface{surface, &subs}, painted)
	made := recording{surface: surface.Ops(), subs: subs, device: device}
	for _, offscreen := range device.offscreens {
		made.other = append(made.other, offscreen.Ops())
	}
	return made
}

// drawn is the ops of a scene itself: the runner's two are dropped.
func (r recording) drawn() []Op {
	var ops []Op
	if len(r.surface) > 2 {
		ops = slices.Clone(r.surface[2:])
	}
	for _, other := range r.other {
		ops = append(ops, other...)
	}
	return ops
}

// stageOf names the wgpu stage that brings up op; Clear belongs to the first.
func stageOf(op Op) string {
	switch op.(type) {
	case FillPath, StrokePath, DrawImage, DrawMask:
		return "pictures and paths"
	case DrawText:
		return "text"
	case Clear:
		return ""
	}
	return "geometry"
}

// features is what one op shows of the contract.
func features(op Op) []string {
	found := []string{reflect.TypeOf(op).Name()}
	box := func(box render.Box) {
		for _, edge := range []float32{box.X0, box.Y0, box.X1, box.Y1} {
			if edge != float32(int(edge)) {
				found = append(found, "fractional box")
				return
			}
		}
	}
	value := reflect.ValueOf(op)
	for i := range value.NumField() {
		if clr, ok := value.Field(i).Interface().(interface{ RGBA() (_, _, _, _ uint32) }); ok {
			if _, _, _, alpha := clr.RGBA(); alpha > 0 && alpha < 0xffff {
				found = append(found, "translucent color")
			}
		}
	}
	corners := map[render.Corners]string{render.CornersAll: "corners all", render.CornersTop: "corners top",
		render.CornersBottom: "corners bottom", render.CornerTL: "one corner", render.CornerTR: "one corner",
		render.CornerBR: "one corner", render.CornerBL: "one corner"}
	switch call := op.(type) {
	case FillRect:
		box(call.Box)
	case FillRectGradient:
		box(call.Box)
		if call.Top != call.Bottom {
			found = append(found, "gradient")
		}
	case FillRoundRect:
		box(call.Box)
		found = append(found, corners[call.Corners])
		if call.Top != call.Bottom {
			found = append(found, "round gradient")
		}
	case StrokePath:
		found = append(found, []string{"butt cap", "round cap", "square cap"}[call.Stroke.Cap],
			[]string{"miter join", "bevel join", "round join"}[call.Stroke.Join])
		if call.Stroke.Join == render.LineJoinMiter && call.Stroke.MiterLimit == 0 {
			found = append(found, "no miter limit")
		}
		if call.Stroke.Join == render.LineJoinMiter && call.Stroke.MiterLimit > 0 {
			found = append(found, "miter limit")
		}
	case DrawImage:
		found = append(found, []string{"nearest filter", "linear filter"}[call.Filter])
	}
	return found
}

func TestScenesCoverEveryCanvasOp(t *testing.T) {
	covered := map[string]bool{}
	for _, listed := range scenes {
		made := record(listed)
		stages := map[string]bool{}
		for _, op := range made.drawn() {
			for _, feature := range features(op) {
				covered[feature] = true
			}
			if name := stageOf(op); name != "" {
				stages[name] = true
			}
		}
		if len(stages) != 1 {
			t.Errorf("scene %q uses the ops of %d stages %v, want one", listed.name, len(stages), stages)
		}
		for _, op := range made.surface[min(1, len(made.surface)):] {
			if _, cleared := op.(Clear); cleared {
				t.Errorf("scene %q clears the surface, which loses the backdrop", listed.name)
			}
		}
		for _, call := range made.subs {
			switch {
			case call.bounds.Empty():
				covered["disjoint Sub"] = true
			case call.bounds != call.parent:
				covered["narrower Sub"] = true
				if call.depth > 1 {
					covered["nested Sub"] = true
				}
			}
		}
		for i, offscreen := range made.device.offscreens {
			if !offscreen.surface.released {
				t.Errorf("scene %q does not release offscreen %d", listed.name, i)
			}
		}
	}
	for _, feature := range []string{
		"FillRect", "FillRectGradient", "FillRoundRect", "StrokeRect", "StrokeRoundRect", "StrokeLine",
		"FillPath", "StrokePath", "DrawImage", "DrawMask", "DrawText", "Clear",
		"butt cap", "round cap", "square cap", "miter join", "bevel join", "round join",
		"no miter limit", "miter limit", "nearest filter", "linear filter", "gradient", "round gradient",
		"corners all", "corners top", "corners bottom", "one corner",
		"narrower Sub", "nested Sub", "disjoint Sub", "fractional box", "translucent color",
	} {
		if !covered[feature] {
			t.Errorf("no scene shows: %s", feature)
		}
	}
}

func TestScenesAreDeterministic(t *testing.T) {
	if len(scenes) == 0 {
		t.Fatal("the suite has no scenes")
	}
	for _, listed := range scenes {
		first, second := record(listed), record(listed)
		if len(first.drawn()) == 0 {
			t.Errorf("scene %q draws nothing", listed.name)
		}
		if !reflect.DeepEqual(first, second) {
			t.Errorf("scene %q does not draw the same twice", listed.name)
		}
	}
}

// Every color of the suite is alpha-premultiplied, in ops and in images.
func TestSceneColorsArePremultiplied(t *testing.T) {
	if len(scenes) == 0 {
		t.Fatal("the suite has no scenes")
	}
	for _, listed := range scenes {
		made := record(listed)
		for _, content := range made.device.images {
			for i := 0; i < len(content.Pix); i += 4 {
				if max(content.Pix[i], content.Pix[i+1], content.Pix[i+2]) > content.Pix[i+3] {
					t.Fatalf("scene %q: an image has the pixel %v", listed.name, content.Pix[i:i+4])
				}
			}
		}
		for _, op := range made.drawn() {
			value := reflect.ValueOf(op)
			for i := range value.NumField() {
				field := value.Field(i)
				if field.Type().String() != "color.RGBA" {
					continue
				}
				parts := []uint64{field.Field(0).Uint(), field.Field(1).Uint(), field.Field(2).Uint()}
				if slices.Max(parts) > field.Field(3).Uint() {
					t.Errorf("scene %q: %#v has a color that is not premultiplied", listed.name, op)
				}
			}
		}
	}
}
