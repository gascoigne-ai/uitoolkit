package widget

import (
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// Button is an outlined chip with a centered label; it brightens on hover.
// A W is a minimum: the button widens to show its label when the row has
// room, so a label is cut with an ellipsis only when there is none.
func Button(label string, opts ...Option) *El {
	return Row(With([]Item{
		Bg(core.Sunken), Control("button"), Lighten(), PadXOf(core.ButtonPadXOf),
		Text(label, TextCenter(), Ellipsis(), Grow(1), Color(core.ChipText)),
	}, fitted(opts))...)
}

// LinkButton is a quiet text button: accent-colored text on no
// background, lit softly under the pointer. It sizes to its label.
func LinkButton(label string, opts ...Option) *El {
	return Row(With([]Item{
		PadXOf(core.LooseGapOf), HoverBg(core.Hover),
		Text(label, TextCenter(), Color(core.AccentLine)),
	}, opts)...)
}

// PrimaryButton is the accent-colored call-to-action variant of Button.
func PrimaryButton(label string, opts ...Option) *El {
	return Row(With([]Item{
		Bg(core.Accent), Control("primary"), Lighten(), PadXOf(core.ButtonPadXOf),
		Text(label, TextCenter(), Ellipsis(), Grow(1), Color(core.AccentText)),
	}, fitted(opts))...)
}

// SegmentChip is one chip of a segmented choice: a Button, with the soft accent
// fill and an accent outline when it is the selected one. It is never filled
// like a PrimaryButton, of which a view has one. Options (W, H, OnClick,
// KeepInView) apply to both.
func SegmentChip(label string, selected bool, opts ...Option) *El {
	return Button(label, append([]Option{When(selected, selectedSegment())}, opts...)...)
}

// SegmentIconChip is SegmentChip with the icon called name in place of the
// label.
func SegmentIconChip(name string, selected bool, opts ...Option) *El {
	return Row(With([]Item{
		Bg(core.Sunken), Control("button"), Lighten(), Icon(name, Grow(1), Color(core.ChipText)),
		When(selected, selectedSegment()),
	}, opts)...)
}

// selectedSegment is the look of the chosen chip. The outline carries it: the
// soft fill alone is close to the unselected one.
func selectedSegment() Option {
	return func(chip *El) {
		Bg(core.AccentSoft)(chip)
		Border(core.AccentLine)(chip)
	}
}

// IconButton is Button with an icon in place of the label.
func IconButton(glyph *El, opts ...Option) *El {
	return Row(With([]Item{Bg(core.Sunken), Control("icon-button"), Lighten(), glyph}, opts)...)
}

// fitted is opts followed by FitW, so a button's W is its minimum.
func fitted(opts []Option) []Option {
	return append(append([]Option(nil), opts...), FitW())
}
