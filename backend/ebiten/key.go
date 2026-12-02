package ebitenrender

import (
	"github.com/gascoigne-ai/uitoolkit/backend/ebiten/internal/loop"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// KeyFromEbiten is the render key of the same name as key, and KeyUnknown for
// a value outside 0 to ebiten.KeyMax.
func KeyFromEbiten(key ebiten.Key) render.Key { return loop.FromEbiten(key) }

// KeyToEbiten is the ebiten key of the same name as key. It reports false for
// KeyUnknown and for a value above render.KeyMax.
func KeyToEbiten(key render.Key) (ebiten.Key, bool) { return loop.ToEbiten(key) }

// cursorShapes is the ebiten shape of each render cursor.
var cursorShapes = map[render.Cursor]ebiten.CursorShapeType{
	render.CursorDefault:    ebiten.CursorShapeDefault,
	render.CursorResizeH:    ebiten.CursorShapeEWResize,
	render.CursorResizeV:    ebiten.CursorShapeNSResize,
	render.CursorResizeNWSE: ebiten.CursorShapeNWSEResize,
	render.CursorResizeNESW: ebiten.CursorShapeNESWResize,
	render.CursorMove:       ebiten.CursorShapeMove,
}
