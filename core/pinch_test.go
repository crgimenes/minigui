package core

import "testing"

// frame runs one call of the touch pipeline the way InputFromEbiten does: the
// first finger drives the pointer, then the pinch reads every finger.
func frame(s *touchState, n int64, pressed bool, pts ...touchPoint) Input {
	var x, y float64
	if len(pts) > 0 {
		x, y = pts[0].x, pts[0].y
	}
	in := s.apply(Input{}, x, y, len(pts) > 0, pressed)
	return s.pinch(in, pts, n)
}

func TestPinchSpreadZoomsAtMidpoint(t *testing.T) {
	var s touchState

	frame(&s, 1, true, touchPoint{0, 100, 100})
	got := frame(&s, 2, true, touchPoint{0, 100, 100}, touchPoint{1, 200, 100})
	if got.Pinch != 1 {
		t.Errorf("Pinch = %v on the frame the second finger lands, want 1 (baseline only)", got.Pinch)
	}
	if got.MouseDown || got.MouseClicked {
		t.Error("the second finger landing should lift the pointer, not click")
	}

	got = frame(&s, 3, false, touchPoint{0, 50, 100}, touchPoint{1, 200, 100})
	if got.Pinch != 1.5 {
		t.Errorf("Pinch = %v, want 1.5 for fingers spreading from 100 to 150 apart", got.Pinch)
	}
	if got.PinchX != 125 || got.PinchY != 100 {
		t.Errorf("pinch centre = (%v, %v), want the midpoint (125, 100)", got.PinchX, got.PinchY)
	}
}

// InputFromEbiten is called several times per frame; every call has to see the
// same factor, not 1 on the second call.
func TestPinchIdempotentWithinFrame(t *testing.T) {
	var s touchState

	frame(&s, 1, true, touchPoint{0, 0, 0}, touchPoint{1, 100, 0})
	a := frame(&s, 2, false, touchPoint{0, 0, 0}, touchPoint{1, 50, 0})
	b := frame(&s, 2, false, touchPoint{0, 0, 0}, touchPoint{1, 50, 0})
	if a.Pinch != 0.5 || b.Pinch != 0.5 {
		t.Errorf("Pinch = %v then %v within one frame, want 0.5 both times", a.Pinch, b.Pinch)
	}
}

func TestPinchLeftoverFingerDoesNotDrag(t *testing.T) {
	var s touchState

	frame(&s, 1, true, touchPoint{0, 0, 0}, touchPoint{1, 100, 0})
	got := frame(&s, 2, false, touchPoint{1, 100, 0})
	if got.MouseDown || got.Pinch != 0 {
		t.Errorf("finger left after a pinch: down=%v pinch=%v, want the pointer up and no pinch", got.MouseDown, got.Pinch)
	}

	frame(&s, 3, false)
	got = frame(&s, 4, true, touchPoint{2, 30, 40})
	if !got.MouseDown || !got.MouseClicked {
		t.Error("once every finger has lifted, a new single touch should click again")
	}
}

func TestSingleTouchIsNoPinch(t *testing.T) {
	var s touchState

	got := frame(&s, 1, true, touchPoint{0, 40, 25})
	if got.Pinch != 0 || !got.MouseDown {
		t.Errorf("one finger: pinch=%v down=%v, want no pinch and the pointer held", got.Pinch, got.MouseDown)
	}
}

// A third finger with a lower ID changes the measured pair; the distance jump
// between two different pairs is not a zoom.
func TestPinchNewPairResetsBaseline(t *testing.T) {
	var s touchState

	frame(&s, 1, true, touchPoint{5, 0, 0}, touchPoint{6, 100, 0})
	got := frame(&s, 2, true, touchPoint{5, 0, 0}, touchPoint{6, 100, 0}, touchPoint{1, 0, 400})
	if got.Pinch != 1 {
		t.Errorf("Pinch = %v when the pair changed, want 1", got.Pinch)
	}
}

func TestLowestTwoIgnoresListOrder(t *testing.T) {
	a, b := lowestTwo([]touchPoint{{9, 0, 0}, {4, 0, 0}, {7, 0, 0}, {2, 0, 0}})
	if a.id != 2 || b.id != 4 {
		t.Errorf("lowestTwo = %d, %d, want 2, 4", a.id, b.id)
	}
}
