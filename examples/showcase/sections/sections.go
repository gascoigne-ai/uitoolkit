package sections

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/view"
)

// builder makes one part of the view from the state.
type builder = func(*Showcase, *core.Ctx) view.Node

// Section is one page of the showcase, built with the Go DSL.
type Section struct {
	ID, Label string
	Build     builder
	// Poses are the states a golden screenshot is taken in besides the plain
	// one of a section that has none. A menu and a dialog are modal, which
	// turns hover off under them, so a menu, a tooltip and a dialog cannot be
	// seen at once and each has its own pose.
	Poses []Pose
}

// Pose puts a section that has been drawn once into a state worth a
// screenshot and returns where the pointer rests, in logical pixels.
type Pose struct {
	Name  string // "" for the only pose of a section
	Apply func(*Showcase, *core.Ctx) image.Point
}

// OffCanvas is a pointer that is over nothing.
var OffCanvas = image.Pt(-1, -1)

// Sections are the pages in the order of the nav. A new page is a new row.
var Sections = []Section{
	{ID: "buttons", Label: "Buttons and chips", Build: buttonsGo},
	{ID: "text", Label: "Text input", Build: textGo, Poses: textPoses},
	{ID: "toggles", Label: "Toggles and sliders", Build: togglesGo},
	{ID: "lists", Label: "Lists and panes", Build: listsGo, Poses: listsPoses},
	{ID: "layout", Label: "Layout and custom", Build: layoutGo},
	{ID: "overlays", Label: "Menus and dialogs", Build: overlaysGo, Poses: overlaysPoses},
	{ID: "code", Label: "Code view", Build: codeGo, Poses: codePoses},
	{ID: "images", Label: "Images and icons", Build: imagesGo},
	{ID: "typography", Label: "Typography", Build: typographyGo},
	{ID: "theming", Label: "Theming", Build: themingGo},
	{ID: systemID, Label: "System", Build: systemGo},
}
