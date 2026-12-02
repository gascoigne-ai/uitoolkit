package widget

import (
	"strconv"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

var toastStart = time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)

func TestAnInfoToastFadesAnErrorStays(t *testing.T) {
	var stack ToastStack
	stack.Show("saved", ToastInfo, toastStart, core.Feel{})
	stack.Show("failed", ToastError, toastStart, core.Feel{})
	if stack.Prune(toastStart.Add(3*time.Second - time.Millisecond)) {
		t.Fatal("nothing has expired yet")
	}
	if !stack.Prune(toastStart.Add(3*time.Second)) || len(stack) != 1 || stack[0].Kind != ToastError {
		t.Fatalf("after the time only the error is left: %+v", stack)
	}
	if stack.Prune(toastStart.Add(time.Hour)) {
		t.Fatal("an error toast stays until dismissed")
	}
}

func TestTheSameErrorIsShownOnce(t *testing.T) {
	var stack ToastStack
	if !stack.Show("boom", ToastError, toastStart, core.Feel{}) {
		t.Fatal("the first one is shown")
	}
	if stack.Show("boom", ToastError, toastStart, core.Feel{}) || len(stack) != 1 {
		t.Fatalf("a repeated failure is one message: %+v", stack)
	}
	if !stack.Show("boom", ToastInfo, toastStart, core.Feel{}) {
		t.Fatal("an info toast with the same text is a different message")
	}
}

func TestOlderToastsAreDroppedBeyondTheMaximum(t *testing.T) {
	var stack ToastStack
	for i := range ToastMax + 3 {
		stack.Show(strconv.Itoa(i), ToastError, toastStart, core.Feel{})
	}
	if len(stack) != ToastMax || stack[0].Text != "3" || stack[ToastMax-1].Text != strconv.Itoa(ToastMax+2) {
		t.Fatalf("stack = %+v", stack)
	}
}

func TestDismissRemovesOneToast(t *testing.T) {
	var stack ToastStack
	stack.Show("a", ToastError, toastStart, core.Feel{})
	stack.Show("b", ToastError, toastStart, core.Feel{})
	stack.Dismiss(0)
	if len(stack) != 1 || stack[0].Text != "b" {
		t.Fatalf("stack = %+v", stack)
	}
}

// The toasts stack up from the bottom-right corner of the window, above the
// bottom inset; a click dismisses the toast under it.
func TestToastsStackAboveTheInsetAndAClickDismissesOne(t *testing.T) {
	c := testCtx(t)
	var stack ToastStack
	stack.Show("saved", ToastInfo, toastStart, core.Feel{})
	stack.Show("boom", ToastError, toastStart, core.Feel{})
	view := Toasts(&stack, 800, 600, 28)
	root := Stack(view)
	Layout(c, root, 800, 600)

	first, second := view.Children()[0].Rect(), view.Children()[1].Rect()
	if view.Rect().X+view.Rect().W != 800-core.DefaultSizes().Gutter {
		t.Errorf("toasts end at x=%d, want the gutter %d from the right edge", view.Rect().X+view.Rect().W, core.DefaultSizes().Gutter)
	}
	if second.Y+second.H > 600-28 || first.Y >= second.Y {
		t.Errorf("rows at %d and %d, want oldest on top and the stack above the inset", first.Y, second.Y)
	}
	click(c, first.X+5, first.Y+5)
	Update(c, root)
	if len(stack) != 1 || stack[0].Text != "boom" {
		t.Fatalf("clicking the first toast left %+v", stack)
	}
}

func TestNoToastsNoView(t *testing.T) {
	var stack ToastStack
	if Toasts(&stack, 800, 600, 28) != nil {
		t.Fatal("an empty stack draws nothing")
	}
}

func TestToastStackNextExpiry(t *testing.T) {
	feel := core.Feel{}
	var empty, errorsOnly, mixed ToastStack
	errorsOnly.Show("failed", ToastError, toastStart, feel)
	mixed.Show("later", ToastInfo, toastStart.Add(time.Second), feel)
	mixed.Show("sooner", ToastInfo, toastStart, feel)
	mixed.Show("failed", ToastError, toastStart, feel)
	cases := []struct {
		name  string
		stack ToastStack
		want  time.Time
	}{
		{"none", empty, time.Time{}},
		{"an error stays, so it expires never", errorsOnly, time.Time{}},
		{"the earliest of the info toasts", mixed, toastStart.Add(3 * time.Second)},
	}
	for _, testCase := range cases {
		if got := testCase.stack.NextExpiry(); !got.Equal(testCase.want) {
			t.Errorf("%s: NextExpiry = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}
