package wgpuwindow

import "time"

// nextTurn is the deadline of the next poll, the zero time for no deadline. It
// is the next tick, not before, when a turn is owed, a key or a button is
// held, or the host's time is not later than it; the host's time when that is
// later; and without any of them no deadline, so that an idle window sleeps
// until an event or a wake. A host that is no Scheduler is drawn at every tick,
// and at once after a frame, as presenting waits for the screen.
func nextTurn(now time.Time, owed, held bool, asked time.Time, scheduler, presented bool, next time.Time) time.Time {
	tick := next
	if tick.IsZero() {
		tick = now
	}
	switch {
	case !scheduler && presented:
		return now
	case !scheduler, owed, held:
		return tick
	case asked.IsZero():
		return time.Time{}
	case asked.After(tick):
		return asked
	}
	return tick
}

// idleSlice is the longest a poll sleeps at a time, so that a wake, which a
// window system without a way to end a sleep cannot be told of, is taken within
// it.
const idleSlice = 10 * time.Millisecond

// napTime is how long a poll sleeps for deadline at now: none when it has
// passed, never more than idleSlice, and idleSlice when there is none.
func napTime(deadline, now time.Time) time.Duration {
	if deadline.IsZero() {
		return idleSlice
	}
	return min(max(deadline.Sub(now), 0), idleSlice)
}

// nap sleeps for wait or until woken says something, and takes the wake.
func nap(woken chan struct{}, wait time.Duration) {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-woken:
	case <-timer.C:
	}
}

// signal puts a wake in woken, once: it does not wait when one is there.
func signal(woken chan struct{}) {
	select {
	case woken <- struct{}{}:
	default:
	}
}
