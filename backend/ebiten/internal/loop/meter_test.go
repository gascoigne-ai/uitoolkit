package loop

import (
	"testing"
	"time"
)

// The rate counts the frames the host drew. Ebitengine draws at every refresh
// whether the host drew anything or not, so ebiten.ActualFPS says nothing of it.
func TestDrawnFramesRateIsOfTheFramesNoted(t *testing.T) {
	var meter Meter
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i := range 130 {
		meter.Note(start.Add(time.Duration(i) * time.Second / 60))
	}
	if got := meter.Rate(start.Add(2200 * time.Millisecond)); got < 59 || got > 61 {
		t.Errorf("rate %v for 60 frames a second, want about 60", got)
	}
}

func TestDrawnFramesRateFallsToZeroWhenNothingIsDrawn(t *testing.T) {
	var meter Meter
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i := range 130 {
		meter.Note(start.Add(time.Duration(i) * time.Second / 60))
	}
	last := start.Add(129 * time.Second / 60)
	if got := meter.Rate(last.Add(500 * time.Millisecond)); got == 0 {
		t.Errorf("rate 0 half a second after the last frame, want the last rate")
	}
	if got := meter.Rate(last.Add(time.Second)); got != 0 {
		t.Errorf("rate %v a second after the last frame, want 0", got)
	}
}

func TestDrawnFramesBeforeTheFirstFrameIsZero(t *testing.T) {
	var meter Meter
	if got := meter.Rate(time.Now()); got != 0 {
		t.Errorf("rate %v with no frame, want 0", got)
	}
}
