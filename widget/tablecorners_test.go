package widget

import (
	"image/color"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// tableFills lays out a table alone in a column, draws it with the pointer at
// (posX, posY) and returns the context, the table and what was painted.
func tableFills(t *testing.T, spec TableSpec, posX, posY int) (*core.Ctx, *El, []rendertest.Op) {
	t.Helper()
	ctx := testCtx(t)
	ctx.In = core.Input{X: posX, Y: posY}
	table := Table(spec)
	root := Col(table)
	canvas := rendertest.NewCanvas(400, 400)
	Layout(ctx, root, 400, 400)
	Draw(ctx, root, canvas)
	return ctx, table, canvas.Ops()
}

// assertFill fails unless the one fill of rect in the token's color is rounded
// at corners with the table's radius, or is a plain FillRect when corners is 0.
func assertFill(t *testing.T, ctx *core.Ctx, ops []rendertest.Op, rect core.Rect, token core.Token, corners core.Corners) {
	t.Helper()
	box := render.Box{
		X0: float32(rect.X), Y0: float32(rect.Y),
		X1: float32(rect.X + rect.W), Y1: float32(rect.Y + rect.H),
	}
	clr := ctx.Color(token)
	var found []rendertest.Op
	for _, op := range ops {
		var at render.Box
		var painted color.RGBA
		switch fill := op.(type) {
		case rendertest.FillRect:
			at, painted = fill.Box, fill.Color
		case rendertest.FillRoundRect:
			at, painted = fill.Box, fill.Top
		case rendertest.FillRectGradient:
			at, painted = fill.Box, fill.Top
		default:
			continue
		}
		if at == box && painted == clr {
			found = append(found, op)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d fills of %v in %q, want 1: %#v", len(found), rect, token, found)
	}
	if corners == 0 {
		if _, ok := found[0].(rendertest.FillRect); !ok {
			t.Errorf("fill of %v in %q = %#v, want a square FillRect", rect, token, found[0])
		}
		return
	}
	rounded, ok := found[0].(rendertest.FillRoundRect)
	if !ok {
		t.Errorf("fill of %v in %q = %#v, want a FillRoundRect", rect, token, found[0])
		return
	}
	if want := float32(ctx.Radius("table") * ctx.Scale); rounded.Corners != corners || rounded.Radius != want {
		t.Errorf("fill of %v in %q has corners %v radius %v, want %v radius %v", rect, token, rounded.Corners, rounded.Radius, corners, want)
	}
}

// headerRect is where the header of a table is: its first row.
func headerRect(ctx *core.Ctx, table *El) core.Rect {
	rect := table.Rect()
	rect.H = ctx.Sizes.Row
	return rect
}

// away is a pointer position outside every table of these tests.
const away = 399

func rowsSpec(count int) TableSpec {
	spec := TableSpec{Columns: []string{"a", "b"}, Weights: []float64{1, 1}}
	for range count {
		spec.Rows = append(spec.Rows, TableRow{Cells: []string{"x", "y"}})
	}
	return spec
}

func TestTableHeaderFillFollowsTheTableCorners(t *testing.T) {
	ctx, table, ops := tableFills(t, rowsSpec(2), away, away)
	assertFill(t, ctx, ops, headerRect(ctx, table), core.Panel, core.CornersTop)
}

func TestTableLastRowFillsFollowTheTableCorners(t *testing.T) {
	zebra := func(count int) TableSpec {
		spec := rowsSpec(count)
		spec.Zebra = true
		return spec
	}
	selected := func(row int) TableSpec {
		spec := rowsSpec(3)
		spec.Selected = &row
		return spec
	}
	editable := zebra(1) // the placeholder is the second row
	editable.Editable = true
	editableSelected := editable
	first := 0
	editableSelected.Selected = &first
	detail := selected(2)
	detail.RowDetail = func(row int) Node {
		if row != 2 {
			return nil
		}
		return Row(H(20))
	}
	for _, tc := range []struct {
		name    string
		spec    TableSpec
		row     int
		token   core.Token
		corners core.Corners
	}{
		{"zebra last row", zebra(2), 1, core.Alt, core.CornersBottom},
		{"selected last row", selected(2), 2, core.Selected, core.CornersBottom},
		{"selected middle row", selected(1), 1, core.Selected, 0},
		{"zebra middle row", zebra(4), 1, core.Alt, 0},
		{"editable zebra placeholder", editable, 1, core.Alt, core.CornersBottom},
		{"editable data row above the placeholder", editableSelected, 0, core.Selected, 0},
		{"last row with a detail", detail, 2, core.Selected, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, table, ops := tableFills(t, tc.spec, away, away)
			row := rowsOf(table)[tc.row]
			if tc.spec.RowDetail != nil {
				row = row.Children()[0] // the line, without the detail under it
			}
			assertFill(t, ctx, ops, row.Rect(), tc.token, tc.corners)
		})
	}
}

func TestTableHeaderWithResizableColumnsIsRounded(t *testing.T) {
	spec := rowsSpec(2)
	spec.State = &TableState{}
	ctx, table, ops := tableFills(t, spec, away, away)
	assertFill(t, ctx, ops, headerRect(ctx, table), core.Panel, core.CornersTop)
}

func TestEmptyTableHeaderRoundsAllCorners(t *testing.T) {
	ctx, table, ops := tableFills(t, rowsSpec(0), away, away)
	assertFill(t, ctx, ops, headerRect(ctx, table), core.Panel, core.CornersAll)
}

func TestHoveredTableRowFillFollowsTheTableCornersOnlyOnTheLastRow(t *testing.T) {
	for _, tc := range []struct {
		name    string
		row     int
		corners core.Corners
	}{
		{"last row", 2, core.CornersBottom},
		{"middle row", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, table, ops := tableFills(t, rowsSpec(3), 100, cellY(tc.row))
			assertFill(t, ctx, ops, rowsOf(table)[tc.row].Rect(), core.Hover, tc.corners)
		})
	}
}
