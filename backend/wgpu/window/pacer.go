package wgpuwindow

import "time"

const (
	tickPeriod = time.Second / ticksPerSecond
	// maxLag is how far behind the ticks may fall. Past it, as after the system
	// slept, the debt is dropped, or Update would be called thousands of times
	// in a row.
	maxLag = 100 * time.Millisecond
)

// pacer says how many ticks are owed. next is when the next one is, zero before
// the first.
type pacer struct{ next time.Time }

// due is how many ticks are owed at now.
func (pacer *pacer) due(now time.Time) int {
	if pacer.next.IsZero() || now.Sub(pacer.next) > maxLag {
		pacer.next = now
	}
	owed := 0
	for !now.Before(pacer.next) {
		pacer.next = pacer.next.Add(tickPeriod)
		owed++
	}
	return owed
}

// wait is how long it is from now to the next tick.
func (pacer *pacer) wait(now time.Time) time.Duration { return max(pacer.next.Sub(now), 0) }
