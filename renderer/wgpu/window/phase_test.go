package wgpuwindow

import "testing"

func TestEveryTransitionIsListed(t *testing.T) {
	for from := phaseOpening; from < phaseCount; from++ {
		for kind := range phaseEventCount {
			if to := transitions[from][kind]; to < phaseOpening || to >= phaseCount {
				t.Errorf("phase %d, event %d: no transition", from, kind)
			}
		}
	}
}

func TestPhaseTransitions(t *testing.T) {
	tests := []struct {
		name                                     string
		from                                     phase
		mapped, unmapped, closeRequested, failed phase
	}{
		{"opening", phaseOpening, phaseShown, phaseOpening, phaseClosed, phaseFailed},
		{"shown", phaseShown, phaseShown, phaseHidden, phaseClosed, phaseFailed},
		{"hidden", phaseHidden, phaseShown, phaseHidden, phaseClosed, phaseFailed},
		{"closed", phaseClosed, phaseClosed, phaseClosed, phaseClosed, phaseClosed},
		{"failed", phaseFailed, phaseFailed, phaseFailed, phaseFailed, phaseFailed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want := [phaseEventCount]phase{
				eventMapped: test.mapped, eventUnmapped: test.unmapped,
				eventCloseRequested: test.closeRequested, eventFailed: test.failed,
			}
			if got := transitions[test.from]; got != want {
				t.Errorf("transitions %v, want %v", got, want)
			}
		})
	}
}
