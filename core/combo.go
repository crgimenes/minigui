package core

import "image"

// comboMark is drawn at the right of a drop-down's button; it is ASCII so the
// built-in debug font has it.
const comboMark = "v"

// Combo draws a drop-down bound to *selected (the chosen index): a button showing
// the chosen item, which opens the list of items under it. A click on an item
// chooses it and closes the list; a click anywhere else only closes it. It reports
// whether the selection changed this frame. The button is as wide as the widest
// item, or the fixed item width when that is wider (SetItemWidth), so it keeps its
// size whichever item is chosen.
//
// The open list is drawn over whatever is below it and takes every click while it
// is open. It is not part of the layout, nor of the rectangle a panel or window
// returns: a host that lets clicks through to what lies under the GUI should check
// Popup as well.
func (c *Context) Combo(id ID, items []string, selected *int) bool {
	rh := c.rowHeight()
	markW := c.textWidth(comboMark)
	w := 0.0
	for _, it := range items {
		w = max(w, c.textWidth(it))
	}
	w += c.style.Gap + markW + 2*c.style.Pad
	if c.itemW > w {
		w = c.itemW
	}
	x, y := c.x, c.y
	listH := float64(len(items)) * rh
	hot := within(c.in.MouseX, c.in.MouseY, x, y, w, rh)

	changed := false
	switch {
	case c.popup == id && c.popClick:
		// The click the open list took: on an item it chooses, and anywhere it
		// closes the list, on the button too.
		c.popup = ""
		if within(c.in.MouseX, c.in.MouseY, x, y+rh, w, listH) {
			i := int((c.in.MouseY - y - rh) / rh)
			changed = i != *selected
			*selected = i
		}
	case c.popup == id:
		c.popSeen = true
	case hot && c.in.MouseClicked:
		c.popup, c.popSeen = id, true
	}
	open := c.popup == id

	fill, border := c.style.Button, c.style.Border
	if hot {
		fill = c.style.ButtonHot
	}
	if open {
		border = c.style.Focus
	}
	c.fill(x, y, w, rh, fill)
	c.border(x, y, w, rh, border)
	ty := y + (rh-c.fontH())/2
	if *selected >= 0 && *selected < len(items) {
		clip := image.Rect(int(x)+1, int(y)+1, int(x+w-markW-c.style.Pad), int(y+rh)-1)
		c.textClip(x+c.style.Pad, ty, items[*selected], c.style.Text, clip)
	}
	c.textAt(x+w-c.style.Pad-markW, ty, comboMark, c.style.Text)

	if open {
		c.popRect = image.Rect(int(x), int(y+rh), int(x+w+0.5), int(y+rh+listH+0.5))
		// Kept for the end of the frame: above the widgets drawn after this one.
		saved := c.cmds
		c.cmds = c.over
		c.fill(x, y+rh, w, listH, c.style.Field)
		for i, it := range items {
			iy := y + rh + float64(i)*rh
			switch {
			case within(c.in.MouseX, c.in.MouseY, x, iy, w, rh):
				c.fill(x, iy, w, rh, c.style.ButtonHot)
			case i == *selected:
				c.fill(x, iy, w, rh, c.style.ButtonOn)
			}
			c.textAt(x+c.style.Pad, iy+(rh-c.fontH())/2, it, c.style.Text)
		}
		c.border(x, y+rh, w, listH, c.style.Focus)
		c.over, c.cmds = c.cmds, saved
	}

	c.advance(w, rh)
	return changed
}

// Popup returns the rectangle of the drop-down list open this frame, or of the one
// a click closed this frame; the empty rectangle when there is none. While it is
// not empty the click of this frame was the list's, wherever it fell.
func (c *Context) Popup() image.Rectangle {
	return c.popWas.Union(c.popRect)
}
