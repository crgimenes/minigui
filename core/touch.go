package core

import "math"

// Touch support maps a finger onto the same pointer fields the widgets already
// read, so a tablet drives buttons, sliders and lists without any widget
// knowing that touch exists.
//
// Ebitengine reports touches separately and never synthesizes mouse input from
// them, so an app that only reads the mouse renders correctly on a tablet and
// then ignores every tap.

// touchState carries the little history that folding a touch onto a mouse
// needs, kept in one place so the merge itself stays testable.
type touchState struct {
	lastX, lastY float64
	seen         bool // a touch has happened, so the mouse position is not to be trusted

	mouseX, mouseY float64
	haveMouse      bool

	pinching            bool  // two fingers came down; the pointer stays up until every finger lifts
	pinchA, pinchB      int   // touch IDs of the measured pair
	pinchFrame          int64 // frame pinchCur belongs to
	pinchPrev, pinchCur float64
}

type touchPoint struct {
	id   int
	x, y float64
}

// Below this finger distance the ratio is noise, not a gesture.
const minPinchDist = 1.0

// pointer is the process-wide touch history behind InputFromEbiten. Ebitengine
// calls Update from a single goroutine, and this is only ever reached from
// there, so it needs no lock.
var pointer touchState

// apply folds the current touch into the pointer fields of in.
//
// active says a finger is down this frame, at (x, y); pressed says it went down
// this frame, which is what makes a tap read as a click.
//
// Three details earn their keep. A finger that lifts stops reporting a position
// at all, so the spot it left is held rather than snapping to the origin. Once
// any touch has been seen, the mouse reading is ignored: a device with no mouse
// reports (0, 0) forever, which would otherwise leave whatever widget sits in
// the corner permanently lit. And a mouse that genuinely moves takes the
// pointer back, so a laptop with both a touchscreen and a trackpad keeps
// working with either after the screen has been tapped.
func (t *touchState) apply(in Input, x, y float64, active, pressed bool) Input {
	if t.haveMouse && (in.MouseX != t.mouseX || in.MouseY != t.mouseY) {
		t.seen = false
	}
	t.mouseX, t.mouseY = in.MouseX, in.MouseY
	t.haveMouse = true

	if pressed {
		in.MouseClicked = true
	}
	if active {
		t.lastX, t.lastY = x, y
		t.seen = true
		in.MouseX, in.MouseY = x, y
		in.MouseDown = true
		return in
	}
	if t.seen {
		in.MouseX, in.MouseY = t.lastX, t.lastY
	}
	return in
}

// pinch reads two fingers as a zoom: Pinch is how much their distance grew
// since the previous frame, anchored at their midpoint.
//
// While two fingers are down the pointer is lifted, and it stays lifted until
// every finger is gone, so a pinch never drags whatever sat under the first
// finger, nor does the finger left behind start a drag of its own. frame tells
// a new frame from a repeated call within one: InputFromEbiten is called several
// times per frame and every call has to report the same factor.
func (t *touchState) pinch(in Input, pts []touchPoint, frame int64) Input {
	switch len(pts) {
	case 0:
		t.pinching = false
		return in
	case 1:
		if t.pinching {
			in.MouseDown, in.MouseClicked = false, false
		}
		return in
	}

	a, b := lowestTwo(pts)
	d := math.Hypot(b.x-a.x, b.y-a.y)
	if frame != t.pinchFrame {
		t.pinchPrev = t.pinchCur
		t.pinchFrame = frame
	}
	if !t.pinching || a.id != t.pinchA || b.id != t.pinchB {
		t.pinchPrev = d
		t.pinchA, t.pinchB = a.id, b.id
	}
	t.pinching = true
	t.pinchCur = d

	in.Pinch = 1
	if t.pinchPrev >= minPinchDist && d >= minPinchDist {
		in.Pinch = d / t.pinchPrev
	}
	in.PinchX, in.PinchY = (a.x+b.x)/2, (a.y+b.y)/2
	in.MouseDown, in.MouseClicked = false, false
	return in
}

// lowestTwo picks the two oldest-numbered fingers, so the measured pair does
// not depend on the order the platform lists touches in. len(pts) >= 2.
func lowestTwo(pts []touchPoint) (touchPoint, touchPoint) {
	a, b := pts[0], pts[1]
	if b.id < a.id {
		a, b = b, a
	}
	for _, p := range pts[2:] {
		switch {
		case p.id < a.id:
			a, b = p, a
		case p.id < b.id:
			b = p
		}
	}
	return a, b
}
