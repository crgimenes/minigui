package core

import (
	"image"
	"testing"
)

// Default geometry: rows are RowH (22) tall and the debug font is 6 px a rune, so
// with the widest item "medium" the combo at (0, 0) is 36 + Gap + 6 + 2*Pad wide;
// its list is the three rows from y=22 to y=88.

var comboItems = []string{"low", "medium", "high"}

// comboFrame draws a combo with a button under it, where the open list falls, and
// reports whether the selection changed and whether the button was clicked.
func comboFrame(c *Context, in Input, sel *int) (changed, under bool) {
	c.Begin(in, 0, 0)
	changed = c.Combo("c", comboItems, sel)
	under = c.Button("b", "under")
	c.End()
	return changed, under
}

func TestComboOpensAndChooses(t *testing.T) {
	var c Context
	sel := 0
	changed, _ := comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	if changed || c.popup != "c" || c.Popup().Empty() {
		t.Fatalf("a click on the button: changed=%v popup=%q rect=%v", changed, c.popup, c.Popup())
	}
	if got, want := c.Popup(), image.Rect(0, 22, int(comboWidth(&c)+0.5), 88); got != want {
		t.Fatalf("the list at %v, want %v", got, want)
	}

	// The third row, over the button below: the list takes the click.
	changed, under := comboFrame(&c, Input{MouseX: 5, MouseY: 22 + 2*22 + 5, MouseClicked: true}, &sel)
	if !changed || sel != 2 || under || c.popup != "" {
		t.Fatalf("a click on the third item: changed=%v sel=%d under=%v popup=%q", changed, sel, under, c.popup)
	}
	if c.Popup().Empty() {
		t.Fatal("the frame of the click that chose does not say the list took it")
	}

	_, under = comboFrame(&c, Input{MouseX: 5, MouseY: 22 + 5, MouseClicked: true}, &sel)
	if !under || !c.Popup().Empty() {
		t.Fatalf("the button under, with the list closed: under=%v popup=%v", under, c.Popup())
	}
}

func TestComboClosesOnAClickElsewhere(t *testing.T) {
	var c Context
	sel := 1
	comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	changed, under := comboFrame(&c, Input{MouseX: 400, MouseY: 300, MouseClicked: true}, &sel)
	if changed || sel != 1 || under || c.popup != "" {
		t.Fatalf("a click away: changed=%v sel=%d under=%v popup=%q", changed, sel, under, c.popup)
	}

	// A click on the button of an open list closes it, and the item already
	// chosen, clicked again, changes nothing.
	comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	if c.popup != "" {
		t.Fatal("a second click on the button left the list open")
	}
	comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	changed, _ = comboFrame(&c, Input{MouseX: 5, MouseY: 22 + 22 + 5, MouseClicked: true}, &sel)
	if changed || sel != 1 || c.popup != "" {
		t.Fatalf("the chosen item clicked again: changed=%v sel=%d popup=%q", changed, sel, c.popup)
	}
}

// The list is drawn after every other widget of the frame, and a list whose combo
// is no longer drawn closes instead of keeping the clicks.
func TestComboListIsDrawnLastAndClosesWithItsCombo(t *testing.T) {
	var c Context
	sel := 0
	comboFrame(&c, Input{MouseX: 5, MouseY: 11, MouseClicked: true}, &sel)
	last := c.cmds[len(c.cmds)-1]
	if last.kind != cmdBorder || last.y != 22 || last.h != 66 {
		t.Fatalf("the last command drawn: %+v", last)
	}

	c.Begin(Input{}, 0, 0)
	c.End()
	c.Begin(Input{MouseX: 5, MouseY: 5, MouseClicked: true}, 0, 0)
	clicked := c.Button("b", "alone")
	c.End()
	if !clicked || c.popup != "" {
		t.Fatalf("with the combo gone: clicked=%v popup=%q", clicked, c.popup)
	}
}

// comboWidth is the width the combo of comboItems takes with no item width set.
func comboWidth(c *Context) float64 {
	return c.textWidth("medium") + c.style.Gap + c.textWidth(comboMark) + 2*c.style.Pad
}

func TestComboKeepsItsWidth(t *testing.T) {
	var c Context
	for sel := range comboItems {
		c.Begin(Input{}, 0, 0)
		c.Combo("c", comboItems, &sel)
		if c.lastW != comboWidth(&c) {
			t.Fatalf("item %d: %v wide, want %v", sel, c.lastW, comboWidth(&c))
		}
		c.SetItemWidth(300)
		c.Combo("d", comboItems, &sel)
		if c.lastW != 300 {
			t.Fatalf("item %d with a fixed width: %v wide", sel, c.lastW)
		}
		c.End()
	}
}

func TestFocusAllSelectsTheText(t *testing.T) {
	var c Context
	s := "40"
	c.FocusAll("f")
	c.Begin(Input{}, 0, 0)
	c.TextField("f", &s)
	c.End()
	if c.caret != 2 || c.selAnchor != 0 || c.focus != "f" {
		t.Fatalf("after FocusAll: caret=%d anchor=%d focus=%q", c.caret, c.selAnchor, c.focus)
	}
	c.Begin(Input{Chars: []rune("7")}, 0, 0)
	changed := c.TextField("f", &s)
	c.End()
	if !changed || s != "7" {
		t.Fatalf("typing over the selection: changed=%v text=%q", changed, s)
	}
}

func TestFocusEndGoesOnFromTheText(t *testing.T) {
	var c Context
	s := "40"
	c.FocusAll("f")
	c.FocusEnd("f")
	c.Begin(Input{Chars: []rune("7")}, 0, 0)
	changed := c.TextField("f", &s)
	c.End()
	if !changed || s != "407" || c.caret != 3 || c.selAnchor != 3 {
		t.Fatalf("typing after FocusEnd: changed=%v text=%q caret=%d anchor=%d", changed, s, c.caret, c.selAnchor)
	}
	c.FocusEnd("f")
	c.Focus("f")
	c.Begin(Input{Chars: []rune("1")}, 0, 0)
	c.TextField("f", &s)
	c.End()
	if s != "1407" {
		t.Fatalf("typing after Focus: %q", s)
	}
}
