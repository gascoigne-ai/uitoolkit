package core

import (
	"testing"
	"time"
)

type caretOwner struct{ caret bool }

func (*caretOwner) HasFocus() bool       { return true }
func (*caretOwner) SetFocus(bool)        {}
func (owner *caretOwner) HasCaret() bool { return owner.caret }

// A focused button has no caret, so it must not wake a host that draws only on
// a change.
func TestNoCaretFlipForAnOwnerWithoutACaret(t *testing.T) {
	for _, caret := range []bool{false, true} {
		ctx := &Ctx{FocusOwner: &caretOwner{caret}, CaretSince: time.Unix(1, 0)}
		if due := !ctx.NextCaretFlip().IsZero(); due != caret {
			t.Errorf("caret %v: flip due %v", caret, due)
		}
	}
}
