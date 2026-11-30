package window

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

// xkbKeys is the key each XKB key name stands for, written from the names (they
// say the place of a key on the keyboard), apart from the table under test.
var xkbKeys = map[string]render.Key{
	"ESC": render.KeyEscape, "TLDE": render.KeyBackquote, "BKSP": render.KeyBackspace, "TAB": render.KeyTab,
	"RTRN": render.KeyEnter, "SPCE": render.KeySpace, "BKSL": render.KeyBackslash, "LSGT": render.KeyIntlBackslash,
	"AE01": render.KeyDigit1, "AE02": render.KeyDigit2, "AE03": render.KeyDigit3, "AE04": render.KeyDigit4,
	"AE05": render.KeyDigit5, "AE06": render.KeyDigit6, "AE07": render.KeyDigit7, "AE08": render.KeyDigit8,
	"AE09": render.KeyDigit9, "AE10": render.KeyDigit0, "AE11": render.KeyMinus, "AE12": render.KeyEqual,
	"AD01": render.KeyQ, "AD02": render.KeyW, "AD03": render.KeyE, "AD04": render.KeyR, "AD05": render.KeyT,
	"AD06": render.KeyY, "AD07": render.KeyU, "AD08": render.KeyI, "AD09": render.KeyO, "AD10": render.KeyP,
	"AD11": render.KeyBracketLeft, "AD12": render.KeyBracketRight,
	"AC01": render.KeyA, "AC02": render.KeyS, "AC03": render.KeyD, "AC04": render.KeyF, "AC05": render.KeyG,
	"AC06": render.KeyH, "AC07": render.KeyJ, "AC08": render.KeyK, "AC09": render.KeyL,
	"AC10": render.KeySemicolon, "AC11": render.KeyQuote,
	"AB01": render.KeyZ, "AB02": render.KeyX, "AB03": render.KeyC, "AB04": render.KeyV, "AB05": render.KeyB,
	"AB06": render.KeyN, "AB07": render.KeyM, "AB08": render.KeyComma, "AB09": render.KeyPeriod,
	"AB10": render.KeySlash,
	"LFSH": render.KeyShiftLeft, "RTSH": render.KeyShiftRight, "LCTL": render.KeyControlLeft,
	"RCTL": render.KeyControlRight, "LALT": render.KeyAltLeft, "RALT": render.KeyAltRight,
	// AltGr, under its other names.
	"LVL3": render.KeyAltRight, "MDSW": render.KeyAltRight,
	"LWIN": render.KeyMetaLeft, "RWIN": render.KeyMetaRight, "MENU": render.KeyContextMenu,
	"CAPS": render.KeyCapsLock, "NMLK": render.KeyNumLock, "SCLK": render.KeyScrollLock,
	"PRSC": render.KeyPrintScreen, "PAUS": render.KeyPause,
	"INS": render.KeyInsert, "DELE": render.KeyDelete, "HOME": render.KeyHome, "END": render.KeyEnd,
	"PGUP": render.KeyPageUp, "PGDN": render.KeyPageDown, "UP": render.KeyArrowUp, "DOWN": render.KeyArrowDown,
	"LEFT": render.KeyArrowLeft, "RGHT": render.KeyArrowRight,
	"FK01": render.KeyF1, "FK02": render.KeyF2, "FK03": render.KeyF3, "FK04": render.KeyF4, "FK05": render.KeyF5,
	"FK06": render.KeyF6, "FK07": render.KeyF7, "FK08": render.KeyF8, "FK09": render.KeyF9, "FK10": render.KeyF10,
	"FK11": render.KeyF11, "FK12": render.KeyF12, "FK13": render.KeyF13, "FK14": render.KeyF14,
	"FK15": render.KeyF15, "FK16": render.KeyF16, "FK17": render.KeyF17, "FK18": render.KeyF18,
	"FK19": render.KeyF19, "FK20": render.KeyF20, "FK21": render.KeyF21, "FK22": render.KeyF22,
	"FK23": render.KeyF23, "FK24": render.KeyF24,
	"KP0": render.KeyNumpad0, "KP1": render.KeyNumpad1, "KP2": render.KeyNumpad2, "KP3": render.KeyNumpad3,
	"KP4": render.KeyNumpad4, "KP5": render.KeyNumpad5, "KP6": render.KeyNumpad6, "KP7": render.KeyNumpad7,
	"KP8": render.KeyNumpad8, "KP9": render.KeyNumpad9, "KPDL": render.KeyNumpadDecimal,
	"KPDV": render.KeyNumpadDivide, "KPMU": render.KeyNumpadMultiply, "KPSU": render.KeyNumpadSubtract,
	"KPAD": render.KeyNumpadAdd, "KPEN": render.KeyNumpadEnter, "KPEQ": render.KeyNumpadEqual,
}

// byKeysym are the keycodes whose name says no key, which Ebitengine tells by
// the keysym instead, so the window does too: <I129> (alias <KPPT>) is KP_Decimal
// and <I218> is Print, in `xmodmap -pke` of the same server.
var byKeysym = map[int]render.Key{129: render.KeyNumpadDecimal, 218: render.KeyPrintScreen}

// testdata/xkb-keycodes.txt is the xkb_keycodes section of what
// `xkbcomp -xkb $DISPLAY -` prints under Xvfb 21.1.22 on Ubuntu 26.04.
func TestEvdevTableAgreesWithTheServer(t *testing.T) {
	data, err := os.ReadFile("testdata/xkb-keycodes.txt")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, found := range regexp.MustCompile(`(?m)^\s*<([^>]+)> = (\d+);`).FindAllStringSubmatch(string(data), -1) {
		code, err := strconv.Atoi(found[2])
		if err != nil {
			t.Fatal(err)
		}
		codes[found[1]] = code
	}
	// want is the key of each keycode by its name, or by an alias of the name.
	want := map[int]render.Key{}
	names := map[int]string{}
	for name, code := range codes {
		if key, ok := xkbKeys[name]; ok {
			want[code], names[code] = key, name
		}
	}
	for _, found := range regexp.MustCompile(`alias <([^>]+)> =\s+<([^>]+)>;`).FindAllStringSubmatch(string(data), -1) {
		code, ok := codes[found[2]]
		if _, named := want[code]; !ok || named {
			continue
		}
		if key, ok := xkbKeys[found[1]]; ok {
			want[code], names[code] = key, found[1]
		}
	}
	for code, key := range byKeysym {
		want[code], names[code] = key, "by keysym"
	}
	if len(want) < 120 {
		t.Fatalf("only %d keycodes of the fixture name a key", len(want))
	}
	for code := range x11Keys {
		if got := x11Keys[code]; got != want[code] {
			t.Errorf("%v: keycode %d (%s) maps to %q, want %q", want[code], code, names[code], got, want[code])
		}
	}
}

func TestKeyTableNamesEveryPhysicalKeyOnce(t *testing.T) {
	keycodes := map[render.Key][]int{}
	for code, key := range x11Keys {
		keycodes[key] = append(keycodes[key], code)
	}
	// Some keys of a PC keyboard have other keycodes too.
	several := map[render.Key]int{render.KeyAltRight: 3, render.KeyNumpadDecimal: 2, render.KeyPrintScreen: 2}
	for key := render.KeyUnknown + 1; key < render.KeyAlt; key++ {
		want := max(several[key], 1)
		if got := keycodes[key]; len(got) != want {
			t.Errorf("Key%v has keycodes %v, want %d", key, got, want)
		}
	}
	for key := render.KeyAlt; key <= render.KeyMax; key++ {
		if got := keycodes[key]; len(got) != 0 {
			t.Errorf("the aggregate %v has keycodes %v", key, got)
		}
	}
}

// recordedKeysyms reads a keyboard mapping recorded from a real server (package
// x11, TestRecordKeysyms).
func recordedKeysyms(t *testing.T, name string) *x11.Keysyms {
	t.Helper()
	data, err := os.ReadFile("internal/x11/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var keysyms x11.Keysyms
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		fields := strings.Fields(line)
		code, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		for column := range keysyms[code] {
			if keysyms[code][column], err = strconv.ParseUint(fields[column+1], 16, 64); err != nil {
				t.Fatal(err)
			}
		}
	}
	return &keysyms
}

const newKeymap, unboundKeymap = "keysyms-xkeyboard-config-2.49.txt", "keysyms-93-unbound.txt"

// With xkeyboard-config 2.49 keycode 93 gives F24 and Ebitengine reports it, by
// its keysym. The fixed table had no row for 93, so the window reported no key.
func TestKeysymsGiveTheKeysTheNamesLack(t *testing.T) {
	for name, want := range map[string]render.Key{newKeymap: render.KeyF24, unboundKeymap: render.KeyUnknown} {
		if got := x11KeysOf(recordedKeysyms(t, name))[93]; got != want {
			t.Errorf("%s: keycode 93 is %v, want %v", name, got, want)
		}
	}
}

// 191 and 200 are FK13 and FK22, whose keysyms are XF86Tools and
// XF86TouchpadOn: a key with a name keeps its key.
func TestNamesWinOverKeysyms(t *testing.T) {
	keys := x11KeysOf(recordedKeysyms(t, newKeymap))

	for code, want := range x11Keys {
		if want != render.KeyUnknown && keys[code] != want {
			t.Errorf("keycode %d is %v, want %v", code, keys[code], want)
		}
	}
}

// The numbers are those of <X11/keysymdef.h>.
func TestAKeysymNamesItsKey(t *testing.T) {
	for _, test := range []struct {
		primary, secondary uint64
		want               render.Key
	}{
		{0xffd5, 0x1008ffa9, render.KeyF24}, {0xffbe, 0, render.KeyF1}, {0xff1b, 0, render.KeyEscape},
		{0x61, 0x41, render.KeyA}, {0x31, 0x21, render.KeyDigit1}, {0x3c, 0x3e, render.KeyIntlBackslash},
		{0x20, 0, render.KeySpace}, {0x2d, 0x5f, render.KeyMinus}, {0xfe03, 0, render.KeyAltRight},
		{0xffeb, 0, render.KeyMetaLeft}, {0xff9e, 0xffb0, render.KeyNumpad0}, {0xff9e, 0, render.KeyNumpad0},
		{0xff95, 0xffb7, render.KeyNumpad7}, {0xffae, 0xffae, render.KeyNumpadDecimal},
		{0xff9f, 0xffac, render.KeyNumpadDecimal}, {0xffaf, 0, render.KeyNumpadDivide},
		{0xff8d, 0, render.KeyNumpadEnter}, {0xff61, 0, render.KeyPrintScreen}, {0xff67, 0, render.KeyContextMenu},
		{0, 0, render.KeyUnknown}, {0x1008ff81, 0, render.KeyUnknown}, {0xffd6, 0, render.KeyUnknown},
	} {
		var keysyms x11.Keysyms
		// Keycode 8 has no name.
		keysyms[8] = [2]uint64{test.primary, test.secondary}

		if got := x11KeysOf(&keysyms)[8]; got != test.want {
			t.Errorf("keysyms %x and %x: %v, want %v", test.primary, test.secondary, got, test.want)
		}
	}
}
