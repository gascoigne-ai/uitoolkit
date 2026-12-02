package wgpuwindow

import (
	"testing"
	"time"
)

func TestPacerRunsSixtyTicksASecond(t *testing.T) {
	tests := []struct {
		name string
		step time.Duration
	}{
		{"a loop that spins", time.Millisecond},
		{"a loop at 144 frames a second", time.Second / 144},
		{"a loop at 30 frames a second", time.Second / 30},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var paced pacer
			ticks := 0
			for at := time.Duration(0); at < time.Second; at += test.step {
				ticks += paced.due(epoch.Add(at))
			}

			if ticks < 59 || ticks > 61 {
				t.Errorf("%d ticks in a second", ticks)
			}
		})
	}
}

func TestPacerOwesOneTickAtFirst(t *testing.T) {
	var paced pacer

	first, again := paced.due(epoch), paced.due(epoch)

	if first != 1 || again != 0 {
		t.Errorf("owed %d, then %d at the same time, want 1 and 0", first, again)
	}
}

func TestPacerDropsTheDebtAfterAStall(t *testing.T) {
	var paced pacer
	paced.due(epoch)

	slow := paced.due(epoch.Add(maxLag))
	stalled := paced.due(epoch.Add(time.Hour))
	next := paced.due(epoch.Add(time.Hour + tickPeriod))

	if slow != 6 {
		t.Errorf("owed %d after %v, want 6", slow, maxLag)
	}
	if stalled != 1 || next != 1 {
		t.Errorf("owed %d after an hour and %d a period later, want 1 and 1", stalled, next)
	}
}

func TestPacerWaitsForTheNextTick(t *testing.T) {
	var paced pacer
	paced.due(epoch)

	if wait := paced.wait(epoch.Add(time.Millisecond)); wait != tickPeriod-time.Millisecond {
		t.Errorf("wait %v, want %v", wait, tickPeriod-time.Millisecond)
	}
	if wait := paced.wait(epoch.Add(time.Second)); wait != 0 {
		t.Errorf("wait %v for a tick that is late, want 0", wait)
	}
}
