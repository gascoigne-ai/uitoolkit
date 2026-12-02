package ebitenrender

import "time"

// drawnWindow is how long frames are counted before the rate is renewed.
const drawnWindow = time.Second

// drawnFrames measures the frames the host drew. Ebitengine calls Draw at every
// refresh, and ebiten.ActualFPS counts those, so it says nothing of whether the
// screen changed. Each second of the clock given to note, the count of the second
// just passed becomes the rate.
type drawnFrames struct {
	start, last time.Time
	count       int
	perSecond   float64
}

// note counts a frame the host drew at now.
func (meter *drawnFrames) note(now time.Time) {
	meter.last = now
	if meter.start.IsZero() {
		meter.start = now
	}
	meter.count++
	elapsed := now.Sub(meter.start)
	if elapsed < drawnWindow {
		return
	}
	meter.perSecond = float64(meter.count) / elapsed.Seconds()
	meter.start, meter.count = now, 0
}

// rate is the frames a second of the last second that had frames, and 0 once a
// whole second has passed with none, as a window that shows nothing new is idle.
func (meter *drawnFrames) rate(now time.Time) float64 {
	if meter.last.IsZero() || now.Sub(meter.last) >= drawnWindow {
		return 0
	}
	return meter.perSecond
}
