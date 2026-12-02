package wgpuwindow

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

func TestPhysicalKeysNameEachCodeOnce(t *testing.T) {
	evdevSeen := map[evdevCode]render.Key{}
	macSeen := map[macCode]render.Key{}
	named := map[render.Key]bool{}
	for _, row := range physicalKeys {
		if row.evdev == noEvdev && row.mac == noMac {
			t.Errorf("%v has a row with a code on no platform", row.key)
		}
		if row.evdev != noEvdev {
			if int(row.evdev)+8 > 255 {
				t.Errorf("%v: evdev code %d has no X keycode", row.key, row.evdev)
			}
			if first, dup := evdevSeen[row.evdev]; dup {
				t.Errorf("evdev code %d is both %v and %v", row.evdev, first, row.key)
			}
			evdevSeen[row.evdev] = row.key
		}
		if row.mac != noMac {
			if row.mac >= 128 {
				t.Errorf("%v: mac code %#x is not below 128", row.key, row.mac)
			}
			if first, dup := macSeen[row.mac]; dup {
				t.Errorf("mac code %#x is both %v and %v", row.mac, first, row.key)
			}
			macSeen[row.mac] = row.key
		}
		named[row.key] = true
	}
	for key := render.KeyUnknown + 1; key < render.KeyAlt; key++ {
		if !named[key] {
			t.Errorf("%v is in no row", key)
		}
	}
	for key := render.KeyAlt; key <= render.KeyMax; key++ {
		if named[key] {
			t.Errorf("%v is an aggregate and has a row", key)
		}
	}
}

// What no row names is no key: the tables hold KeyUnknown there.
func TestX11KeysAgreeWithPhysicalKeys(t *testing.T) {
	var want [256]render.Key
	for _, row := range physicalKeys {
		if row.evdev != noEvdev {
			want[int(row.evdev)+8] = row.key
		}
	}
	for code, key := range x11Keys {
		if key != want[code] {
			t.Errorf("X keycode %d is %v, the table says %v", code, key, want[code])
		}
	}
}

func TestCocoaKeysAgreeWithPhysicalKeys(t *testing.T) {
	var want [128]render.Key
	for _, row := range physicalKeys {
		if row.mac != noMac {
			want[row.mac] = row.key
		}
	}
	for code, key := range cocoaKeys {
		if key != want[code] {
			t.Errorf("virtual key code %#x is %v, the table says %v", code, key, want[code])
		}
	}
}
