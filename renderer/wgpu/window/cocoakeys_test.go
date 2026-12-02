package wgpuwindow

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// cocoaKeyNames is the key of each constant of Events.h that is one, as
// Ebitengine 2.10.5 reads them on macOS (createKeyTables of its GLFW and
// glfwKeyToUIKey). So F13, which a PC keyboard prints PrintScreen on, is
// PrintScreen, Help is Insert, and the Clear of the keypad is NumLock.
var cocoaKeyNames = map[string]render.Key{
	"kVK_ANSI_A": render.KeyA, "kVK_ANSI_B": render.KeyB, "kVK_ANSI_C": render.KeyC, "kVK_ANSI_D": render.KeyD,
	"kVK_ANSI_E": render.KeyE, "kVK_ANSI_F": render.KeyF, "kVK_ANSI_G": render.KeyG, "kVK_ANSI_H": render.KeyH,
	"kVK_ANSI_I": render.KeyI, "kVK_ANSI_J": render.KeyJ, "kVK_ANSI_K": render.KeyK, "kVK_ANSI_L": render.KeyL,
	"kVK_ANSI_M": render.KeyM, "kVK_ANSI_N": render.KeyN, "kVK_ANSI_O": render.KeyO, "kVK_ANSI_P": render.KeyP,
	"kVK_ANSI_Q": render.KeyQ, "kVK_ANSI_R": render.KeyR, "kVK_ANSI_S": render.KeyS, "kVK_ANSI_T": render.KeyT,
	"kVK_ANSI_U": render.KeyU, "kVK_ANSI_V": render.KeyV, "kVK_ANSI_W": render.KeyW, "kVK_ANSI_X": render.KeyX,
	"kVK_ANSI_Y": render.KeyY, "kVK_ANSI_Z": render.KeyZ,
	"kVK_ANSI_0": render.KeyDigit0, "kVK_ANSI_1": render.KeyDigit1, "kVK_ANSI_2": render.KeyDigit2,
	"kVK_ANSI_3": render.KeyDigit3, "kVK_ANSI_4": render.KeyDigit4, "kVK_ANSI_5": render.KeyDigit5,
	"kVK_ANSI_6": render.KeyDigit6, "kVK_ANSI_7": render.KeyDigit7, "kVK_ANSI_8": render.KeyDigit8,
	"kVK_ANSI_9":     render.KeyDigit9,
	"kVK_ANSI_Equal": render.KeyEqual, "kVK_ANSI_Minus": render.KeyMinus, "kVK_ANSI_Grave": render.KeyBackquote,
	"kVK_ANSI_LeftBracket": render.KeyBracketLeft, "kVK_ANSI_RightBracket": render.KeyBracketRight,
	"kVK_ANSI_Quote": render.KeyQuote, "kVK_ANSI_Semicolon": render.KeySemicolon,
	"kVK_ANSI_Backslash": render.KeyBackslash, "kVK_ANSI_Comma": render.KeyComma,
	"kVK_ANSI_Slash": render.KeySlash, "kVK_ANSI_Period": render.KeyPeriod,
	"kVK_ISO_Section":  render.KeyIntlBackslash,
	"kVK_ANSI_Keypad0": render.KeyNumpad0, "kVK_ANSI_Keypad1": render.KeyNumpad1,
	"kVK_ANSI_Keypad2": render.KeyNumpad2, "kVK_ANSI_Keypad3": render.KeyNumpad3,
	"kVK_ANSI_Keypad4": render.KeyNumpad4, "kVK_ANSI_Keypad5": render.KeyNumpad5,
	"kVK_ANSI_Keypad6": render.KeyNumpad6, "kVK_ANSI_Keypad7": render.KeyNumpad7,
	"kVK_ANSI_Keypad8": render.KeyNumpad8, "kVK_ANSI_Keypad9": render.KeyNumpad9,
	"kVK_ANSI_KeypadDecimal": render.KeyNumpadDecimal, "kVK_ANSI_KeypadMultiply": render.KeyNumpadMultiply,
	"kVK_ANSI_KeypadPlus": render.KeyNumpadAdd, "kVK_ANSI_KeypadMinus": render.KeyNumpadSubtract,
	"kVK_ANSI_KeypadDivide": render.KeyNumpadDivide, "kVK_ANSI_KeypadEnter": render.KeyNumpadEnter,
	"kVK_ANSI_KeypadEquals": render.KeyNumpadEqual, "kVK_ANSI_KeypadClear": render.KeyNumLock,
	"kVK_Return": render.KeyEnter, "kVK_Tab": render.KeyTab, "kVK_Space": render.KeySpace,
	"kVK_Delete": render.KeyBackspace, "kVK_ForwardDelete": render.KeyDelete, "kVK_Escape": render.KeyEscape,
	"kVK_Command": render.KeyMetaLeft, "kVK_RightCommand": render.KeyMetaRight,
	"kVK_Shift": render.KeyShiftLeft, "kVK_RightShift": render.KeyShiftRight,
	"kVK_Option": render.KeyAltLeft, "kVK_RightOption": render.KeyAltRight,
	"kVK_Control": render.KeyControlLeft, "kVK_RightControl": render.KeyControlRight,
	"kVK_CapsLock": render.KeyCapsLock, "kVK_ContextualMenu": render.KeyContextMenu,
	"kVK_F1": render.KeyF1, "kVK_F2": render.KeyF2, "kVK_F3": render.KeyF3, "kVK_F4": render.KeyF4,
	"kVK_F5": render.KeyF5, "kVK_F6": render.KeyF6, "kVK_F7": render.KeyF7, "kVK_F8": render.KeyF8,
	"kVK_F9": render.KeyF9, "kVK_F10": render.KeyF10, "kVK_F11": render.KeyF11, "kVK_F12": render.KeyF12,
	"kVK_F13": render.KeyPrintScreen, "kVK_F14": render.KeyF14, "kVK_F15": render.KeyF15,
	"kVK_F16": render.KeyF16, "kVK_F17": render.KeyF17, "kVK_F18": render.KeyF18, "kVK_F19": render.KeyF19,
	"kVK_F20":  render.KeyF20,
	"kVK_Help": render.KeyInsert, "kVK_Home": render.KeyHome, "kVK_End": render.KeyEnd,
	"kVK_PageUp": render.KeyPageUp, "kVK_PageDown": render.KeyPageDown,
	"kVK_LeftArrow": render.KeyArrowLeft, "kVK_RightArrow": render.KeyArrowRight,
	"kVK_UpArrow": render.KeyArrowUp, "kVK_DownArrow": render.KeyArrowDown,
}

// virtualKeyCodes is testdata/virtual-keycodes.txt, which is Events.h of the
// SDK: the code of each constant.
func virtualKeyCodes(t *testing.T) map[string]int {
	t.Helper()
	data, err := os.ReadFile("testdata/virtual-keycodes.txt")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		name, value, _ := strings.Cut(line, " ")
		code, err := strconv.ParseInt(value, 0, 32)
		if err != nil {
			t.Fatalf("line %q: %v", line, err)
		}
		codes[name] = int(code)
	}
	return codes
}

func TestVirtualKeyTableAgreesWithTheHeader(t *testing.T) {
	codes := virtualKeyCodes(t)
	want := [len(cocoaKeys)]render.Key{}
	for name, key := range cocoaKeyNames {
		code, ok := codes[name]
		if !ok {
			t.Fatalf("Events.h has no %s", name)
		}
		want[code] = key
	}

	for code, key := range cocoaKeys {
		if key != want[code] {
			t.Errorf("virtual key %#02x maps to %q, want %q", code, key, want[code])
		}
	}
}

func TestVirtualKeyTableNamesEveryKeyAMacHasOnce(t *testing.T) {
	// What Ebitengine reports for no key of a Mac keyboard.
	missing := []render.Key{
		render.KeyF13, render.KeyF21, render.KeyF22, render.KeyF23, render.KeyF24,
		render.KeyPause, render.KeyScrollLock,
	}
	codes := map[render.Key]int{}
	for _, key := range cocoaKeys {
		codes[key]++
	}

	for key := render.KeyUnknown + 1; key <= render.KeyMax; key++ {
		want := 1
		if key >= render.KeyAlt || slices.Contains(missing, key) {
			want = 0
		}
		if codes[key] != want {
			t.Errorf("Key%v has %d virtual keys, want %d", key, codes[key], want)
		}
	}
}
