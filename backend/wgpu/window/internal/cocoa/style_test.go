package cocoa

import "testing"

func TestWindowStyleAndFullScreenBehavior(t *testing.T) {
	const decorated = styleTitled | styleClosable | styleMiniaturizable
	t.Run("a fixed window has no full screen of its own", func(t *testing.T) {
		style, behavior := windowStyle(Spec{})

		if style != decorated || behavior != fullScreenNone {
			t.Errorf("style %#x and behavior %#x, want %#x and %#x", style, behavior, decorated, fullScreenNone)
		}
	})
	t.Run("a resizable window is managed and may go full screen", func(t *testing.T) {
		style, behavior := windowStyle(Spec{Resizable: true})

		if style != decorated|styleResizable || behavior != managed|fullScreenPrimary {
			t.Errorf("style %#x and behavior %#x, want %#x and %#x",
				style, behavior, decorated|styleResizable, managed|fullScreenPrimary)
		}
	})
	t.Run("fullscreen changes neither", func(t *testing.T) {
		fixedStyle, fixedBehavior := windowStyle(Spec{Fullscreen: true})
		resizableStyle, resizableBehavior := windowStyle(Spec{Resizable: true, Fullscreen: true})

		if fixedStyle != decorated || fixedBehavior != fullScreenNone ||
			resizableStyle != decorated|styleResizable || resizableBehavior != managed|fullScreenPrimary {
			t.Errorf("a fullscreen window has the style and behavior %#x %#x and %#x %#x", fixedStyle, fixedBehavior,
				resizableStyle, resizableBehavior)
		}
	})
	tests := []struct {
		name            string
		current, wanted uint64
	}{
		{"none becomes primary", fullScreenNone, fullScreenPrimary},
		{"a managed primary window is unchanged", managed | fullScreenPrimary, managed | fullScreenPrimary},
		{"the other bits are kept", managed | fullScreenNone, managed | fullScreenPrimary},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fullScreenBehavior(test.current); got != test.wanted {
				t.Errorf("fullScreenBehavior(%#x) = %#x, want %#x", test.current, got, test.wanted)
			}
		})
	}
}
