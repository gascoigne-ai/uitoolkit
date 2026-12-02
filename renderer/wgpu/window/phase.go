package wgpuwindow

// phase is where the window is in its life. The numbers start at 1, so a cell
// of transitions that nobody wrote is told from every phase.
type phase uint8

const (
	// phaseOpening is a window that was not shown yet.
	phaseOpening phase = iota + 1
	// phaseShown is a window on screen, the only one that is drawn.
	phaseShown
	// phaseHidden is a window that is not on screen, as a minimized one. Ticks
	// go on.
	phaseHidden
	// phaseClosed is a window that was asked to close: Run returns nil.
	phaseClosed
	// phaseFailed is a window that cannot go on: Run returns the error.
	phaseFailed

	phaseCount
)

// phaseEventKind is what moves a window from phase to phase.
type phaseEventKind uint8

const (
	eventMapped phaseEventKind = iota
	eventUnmapped
	eventCloseRequested
	eventFailed

	phaseEventCount
)

// transitions is the phase a window is in after an event, by the phase it was
// in. It is looked up once for each phase event. A map keyed by pairs was
// rejected for a two-dimensional array of two small enums; look again at a
// sixth phase.
var transitions = [phaseCount][phaseEventCount]phase{
	//                    mapped       unmapped      closeRequested  failed
	phaseOpening: {phaseShown, phaseOpening, phaseClosed, phaseFailed},
	phaseShown:   {phaseShown, phaseHidden, phaseClosed, phaseFailed},
	phaseHidden:  {phaseShown, phaseHidden, phaseClosed, phaseFailed},
	phaseClosed:  {phaseClosed, phaseClosed, phaseClosed, phaseClosed},
	phaseFailed:  {phaseFailed, phaseFailed, phaseFailed, phaseFailed},
}
