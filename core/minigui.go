package core

import (
	"image"
	"image/color"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ID identifies a widget across frames, used to track which one holds focus.
type ID string

// Face is the text face used to render widget labels. It is an alias for
// Ebitengine's text/v2 Face, so a caller can supply any font: a system font (see
// SystemFace), an embedded TTF, or a bitmap face. When a Context has no face it
// falls back to Ebitengine's built-in debug font.
type Face = text.Face

// Default metrics in logical pixels. charW/charH are the built-in debug font's
// fixed cell, used only when no face is set; the rest seed DefaultStyle and can
// be overridden per Context through a Style.
const (
	charW  = 6
	charH  = 16
	rowH   = 22
	pad    = 6
	gap    = 4
	fieldW = 200
)

// Style holds the look of a Context: the text face, the widget colors and the
// layout metrics. Start from DefaultStyle, override the fields you want, then
// apply it with (*Context).SetStyle, so a host application can give the toolkit
// its own palette and sizing.
type Style struct {
	Face Face // text face; nil uses the built-in debug font

	Text      color.RGBA // label and field text
	Border    color.RGBA // widget outline
	Button    color.RGBA // button/toggle background
	ButtonHot color.RGBA // hovered button background
	ButtonOn  color.RGBA // active toggle background
	Field     color.RGBA // text field and list background
	Focus     color.RGBA // focused outline, caret and selection accent
	Selection color.RGBA // background of selected text

	RowH   float64 // height of a standard widget row
	Pad    float64 // inner padding
	Gap    float64 // gap between adjacent widgets
	FieldW float64 // width of text fields and lists
}

// DefaultStyle returns the toolkit's built-in look: a dark, cyan-tinted scheme
// with the v1 metrics. A zero-value Context uses it until SetStyle is called.
func DefaultStyle() Style {
	return Style{
		Text:      color.RGBA{0xc8, 0xf0, 0xff, 0xff},
		Border:    color.RGBA{0x40, 0x80, 0x90, 0xff},
		Button:    color.RGBA{0x12, 0x20, 0x2a, 0xff},
		ButtonHot: color.RGBA{0x1e, 0x38, 0x44, 0xff},
		ButtonOn:  color.RGBA{0x1e, 0x44, 0x52, 0xff},
		Field:     color.RGBA{0x06, 0x0c, 0x12, 0xff},
		Focus:     color.RGBA{0x80, 0xff, 0xff, 0xff},
		Selection: color.RGBA{0x24, 0x48, 0x55, 0xff},
		RowH:      rowH,
		Pad:       pad,
		Gap:       gap,
		FieldW:    fieldW,
	}
}

// Input is the per-frame input snapshot. It is plain data so the toolkit can be
// driven from tests; InputFromEbiten builds it from the live ebiten state.
type Input struct {
	MouseX, MouseY float64
	MouseDown      bool    // left button held
	MouseClicked   bool    // left button pressed this frame
	WheelY         float64 // vertical scroll this frame (ebiten wheel dy)
	Pinch          float64 // two-finger zoom factor since the last frame (>1 spreads); 0 when no pinch
	PinchX, PinchY float64 // midpoint of the pinching fingers, where a zoom stays anchored
	Chars          []rune
	Backspace      bool
	Left, Right    bool
	Up, Down       bool
	Home, End      bool
	Enter          bool
	Shift          bool // shift held, to extend the selection with Left/Right/Home/End
	Copy           bool // Ctrl/Cmd+C this frame
	Cut            bool // Ctrl/Cmd+X this frame
	Paste          bool // Ctrl/Cmd+V this frame
	SelectAll      bool // Ctrl/Cmd+A this frame
	Undo           bool // Ctrl/Cmd+Z this frame
}

type cmdKind int

const (
	cmdFill cmdKind = iota
	cmdBorder
	cmdText
	cmdCircle
	cmdIcon
)

type drawCmd struct {
	kind       cmdKind
	x, y, w, h float64 // circle: x,y is the center and w the radius
	col        color.RGBA
	s          string
	clip       image.Rectangle // text only: clip the glyphs to this rect when set
	icon       *Icon           // icon only; w is its side in pixels
}

// Context holds immediate-mode state that persists across frames (focus, caret)
// plus this frame's input, layout cursor and draw-command buffer.
type Context struct {
	in           Input
	x0, y0       float64
	x, y         float64
	cmds         []drawCmd
	focus        ID
	caret        int
	selAnchor    int               // other end of the selection; == caret means no selection
	clickedField bool              // a field captured the click this frame
	scroll       map[ID]float64    // persisted horizontal scroll per field/list
	vscroll      map[ID]float64    // persisted vertical scroll per text area, in lines
	listSel      map[ID]int        // last-seen selection per list, to scroll external changes into view
	undo         map[ID][]undoSnap // per-field undo history (pre-edit snapshots)
	undoCoalesce ID                // field whose run of typing is being coalesced

	// Geometry of the last widget, so SameLine can place the next one beside it.
	lastX, lastY, lastW float64

	itemW float64 // fixed width for buttons/toggles (0 = size to text)

	style    Style // colors, metrics and face; defaults to DefaultStyle
	styleSet bool  // whether style has been initialized

	// Panel state, used between BeginPanel and EndPanel. Panels do not nest.
	inPanel              bool
	panelBgIdx           int // draw-command index of the panel background fill
	panelTitleIdx        int // draw-command index of the title-bar fill
	panelX, panelY       float64
	panelMaxX, panelMaxY float64 // running content extent, for auto-sizing
	savedX0              float64 // layout origin saved across the panel

	// Window state. dragWin/dragDX/dragDY persist across frames while dragging.
	curWin         *Window
	dragWin        *Window
	dragDX, dragDY float64

	// Text-selection mouse state. frame counts frames for double-click timing.
	frame          int
	dragField      ID
	lastClickFrame int
	lastClickField ID

	// Slider currently held by the mouse; released by Begin when the button is up.
	dragSlider ID

	// Drop-down state. The open list is modal: Begin hides the click from every
	// widget but its Combo, which reads it from popClick.
	popup     ID              // the Combo whose list is open
	popSeen   bool            // that Combo was drawn this frame; a list with no Combo closes
	popClick  bool            // the click this frame, taken by the open list
	popRect   image.Rectangle // the list drawn this frame
	popWas    image.Rectangle // the list drawn last frame
	over      []drawCmd       // the list's draw commands, appended after all others by End
	selectAll bool            // FocusAll: the focused field selects its text when next drawn
	caretEnd  bool            // FocusEnd: the focused field puts the caret after its text
}

// Begin starts a frame, laying widgets out from the given top-left position.
func (c *Context) Begin(in Input, x, y float64) {
	c.ensureStyle()
	c.frame++
	c.in = in
	c.x0, c.y0 = x, y
	c.x, c.y = x, y
	c.cmds = c.cmds[:0]
	c.over = c.over[:0]
	if !c.popSeen {
		c.popup = "" // its Combo is gone: a list nobody draws must not keep the clicks
	}
	c.popSeen, c.popClick = false, false
	c.popWas, c.popRect = c.popRect, image.Rectangle{}
	if c.popup != "" {
		c.popClick, c.in.MouseClicked = in.MouseClicked, false
	}
	c.clickedField = false
	c.itemW = 0
	c.inPanel = false
	if !in.MouseDown {
		// Release a held slider here, not in the widget, so the grab cannot go
		// stale if the slider stops being drawn mid-drag.
		c.dragSlider = ""
	}
}

// SetItemWidth fixes the width of subsequent buttons and toggles so a column of
// them can share one size (0 sizes each to its text). Reset every frame by Begin.
func (c *Context) SetItemWidth(w float64) {
	c.itemW = w
}

// SetStyle sets the colors, metrics and face used to draw widgets. Start from
// DefaultStyle and override what you need. It persists across frames.
func (c *Context) SetStyle(s Style) {
	c.style = s
	c.styleSet = true
}

// Style returns the Context's current style, initializing it to DefaultStyle if
// it has not been set, so callers can read or tweak individual fields.
func (c *Context) Style() Style {
	c.ensureStyle()
	return c.style
}

// SetFace sets the text face used to measure and draw widget labels, leaving the
// rest of the style untouched. Pass nil to fall back to Ebitengine's built-in
// debug font (a fixed 6x16 cell, ASCII only). A real face also lets non-Latin
// text (e.g. Japanese) render. It persists across frames.
func (c *Context) SetFace(f Face) {
	c.ensureStyle()
	c.style.Face = f
}

// ensureStyle initializes the style to DefaultStyle the first time it is needed,
// so a zero-value Context works without an explicit SetStyle.
func (c *Context) ensureStyle() {
	if !c.styleSet {
		c.style = DefaultStyle()
		c.styleSet = true
	}
}

// End finishes the frame, clearing focus when the click missed every field.
func (c *Context) End() {
	c.cmds = append(c.cmds, c.over...)
	if c.in.MouseClicked && !c.clickedField {
		c.focus = ""
		c.selAnchor = c.caret
	}
}

// HasFocus reports whether a text field owns keyboard input, so the caller can
// suspend single-key shortcuts while the user types.
func (c *Context) HasFocus() bool {
	return c.focus != ""
}

// ClearFocus drops keyboard focus, e.g. when the panel owning the field is hidden.
func (c *Context) ClearFocus() {
	c.focus = ""
	c.selAnchor = c.caret
}

// Focus gives keyboard focus to the field with the given id, e.g. to focus a text
// field as soon as its window opens, with the caret at the start of the text. It
// marks the click as handled so End does not clear the focus on the same frame as
// the click that triggered the focusing.
func (c *Context) Focus(id ID) {
	c.selectAll, c.caretEnd = false, false
	c.focus = id
	c.caret = 0
	c.selAnchor = 0
	c.clickedField = true
}

// FocusAll gives keyboard focus to the field with the given id with all of its
// text selected, so that what is typed next replaces it: a field opened on a value
// to change. Like Focus, it marks the click as handled.
func (c *Context) FocusAll(id ID) {
	c.Focus(id)
	c.selectAll, c.caretEnd = true, false
}

// FocusEnd gives keyboard focus to the field with the given id with the caret
// after its text, so that what is typed next goes on from it. Like Focus, it marks
// the click as handled.
func (c *Context) FocusEnd(id ID) {
	c.Focus(id)
	c.caretEnd = true
}

// placeCaret puts the caret of the focused field, of n runes, where FocusAll or
// FocusEnd asked, once: neither knows the text when it is called.
func (c *Context) placeCaret(n int) {
	switch {
	case c.selectAll:
		c.caret, c.selAnchor = n, 0
	case c.caretEnd:
		c.caret, c.selAnchor = n, n
	}
	c.selectAll, c.caretEnd = false, false
}

// Submitted reports whether Enter was pressed this frame while the field with the
// given id had keyboard focus — handy to run a command typed into a TextField.
// Call it after the field so focus reflects this frame's clicks.
func (c *Context) Submitted(id ID) bool {
	return c.focus == id && c.in.Enter
}

// SameLine places the next widget to the right of the one just drawn, on the
// same row, instead of on a new line below it.
func (c *Context) SameLine() {
	c.x = c.lastX + c.lastW + c.style.Gap
	c.y = c.lastY
}

// Label draws a line of static text.
func (c *Context) Label(s string) {
	rh := c.rowHeight()
	c.textAt(c.x, c.y+(rh-c.fontH())/2, s, c.style.Text)
	c.advance(c.textWidth(s), rh)
}

// Button draws a clickable button and reports whether it was clicked this frame.
func (c *Context) Button(id ID, label string) bool {
	return c.buttonWith(nil, label, c.style.Button, c.style.Border)
}

// Toggle is a button that shows an active state, used for tools and on/off
// options; it reports whether it was clicked this frame.
func (c *Context) Toggle(id ID, label string, on bool) bool {
	if on {
		return c.buttonWith(nil, label, c.style.ButtonOn, c.style.Focus)
	}
	return c.buttonWith(nil, label, c.style.Button, c.style.Border)
}

// swatchSize is the side of a color swatch in logical pixels.
const swatchSize = 18

// Swatch draws a clickable color square, highlighted when selected, and reports
// whether it was clicked this frame.
func (c *Context) Swatch(id ID, col color.RGBA, selected bool) bool {
	w, h := float64(swatchSize), float64(swatchSize)
	hot := within(c.in.MouseX, c.in.MouseY, c.x, c.y, w, h)

	c.fill(c.x, c.y, w, h, col)
	border := c.style.Border
	switch {
	case selected:
		border = c.style.Focus
	case hot:
		border = c.style.Text
	}
	c.border(c.x, c.y, w, h, border)

	clicked := hot && c.in.MouseClicked
	c.advance(w, h)
	return clicked
}

// buttonWith draws a box with an optional icon and a label, the given fill and
// border, brightening on hover, and reports a click. The content is centered;
// the width sizes to it unless a fixed item width is set (SetItemWidth).
// Shared core of the button and toggle widgets.
func (c *Context) buttonWith(icon *Icon, label string, fill, border color.RGBA) bool {
	textW := c.textWidth(label)
	contentW := textW
	px := 0
	if icon != nil {
		px = c.iconPx()
		contentW = float64(px)
		if label != "" {
			contentW += c.style.Gap + textW
		}
	}
	w := contentW + 2*c.style.Pad
	if c.itemW > w {
		w = c.itemW
	}
	h := c.rowHeight()
	hot := within(c.in.MouseX, c.in.MouseY, c.x, c.y, w, h)
	if hot {
		fill = c.style.ButtonHot
	}
	c.fill(c.x, c.y, w, h, fill)
	c.border(c.x, c.y, w, h, border)
	x := c.x + (w-contentW)/2
	if icon != nil {
		c.icon(x, c.y+(h-float64(px))/2, icon, px, c.style.Text)
		x += float64(px) + c.style.Gap
	}
	if label != "" {
		c.textAt(x, c.y+(h-c.fontH())/2, label, c.style.Text)
	}

	clicked := hot && c.in.MouseClicked
	c.advance(w, h)
	return clicked
}

// Render flushes the frame's draw commands into dst.
func (c *Context) Render(dst *ebiten.Image) {
	for i := range c.cmds {
		cmd := &c.cmds[i]
		switch cmd.kind {
		case cmdFill:
			vector.FillRect(dst, float32(cmd.x), float32(cmd.y), float32(cmd.w), float32(cmd.h), cmd.col, false)
		case cmdBorder:
			vector.StrokeRect(dst, float32(cmd.x), float32(cmd.y), float32(cmd.w), float32(cmd.h), 1, cmd.col, true)
		case cmdText:
			c.drawText(dst, cmd)
		case cmdCircle:
			vector.FillCircle(dst, float32(cmd.x), float32(cmd.y), float32(cmd.w), cmd.col, true)
		case cmdIcon:
			c.drawIcon(dst, cmd)
		}
	}
}

// drawText renders one text command, clipped to cmd.clip when set. With a face it
// uses text/v2 (honoring the command's color); without one it falls back to
// Ebitengine's debug font, which ignores color.
func (c *Context) drawText(dst *ebiten.Image, cmd *drawCmd) {
	target := dst
	if !cmd.clip.Empty() {
		clip := cmd.clip.Intersect(dst.Bounds())
		if clip.Empty() {
			return
		}
		target = dst.SubImage(clip).(*ebiten.Image)
	}
	if c.style.Face == nil {
		ebitenutil.DebugPrintAt(target, cmd.s, int(cmd.x), int(cmd.y))
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(cmd.x, cmd.y)
	op.ColorScale.ScaleWithColor(cmd.col)
	text.Draw(target, cmd.s, c.style.Face, op)
}

// textWidth returns the rendered width of s in logical pixels under the current
// face, or the fixed-cell width when no face is set.
func (c *Context) textWidth(s string) float64 {
	if c.style.Face == nil {
		return float64(utf8.RuneCountInString(s)) * charW
	}
	// The end of the line is the whole width, and len(s) is already the byte
	// index of it, so this needs none of caretX's rune counting.
	return text.AdvanceAt(s, len(s), c.style.Face)
}

// caretX returns the distance from the start of line to the caret that sits
// before rune runeIndex, in logical pixels.
//
// Measuring a prefix on its own is not the same as measuring it in place: a
// ligature, a contextual form or kerning across the cut can all move the
// boundary. AdvanceAt shapes the whole line and then reports the offset within
// it, so the caret and the selection edges land where the glyphs really are.
func (c *Context) caretX(line string, runeIndex int) float64 {
	n := utf8.RuneCountInString(line)
	if runeIndex > n {
		runeIndex = n
	}
	if runeIndex < 0 {
		runeIndex = 0
	}
	if c.style.Face == nil {
		return float64(runeIndex) * charW
	}
	return text.AdvanceAt(line, byteIndexOfRune(line, runeIndex), c.style.Face)
}

// byteIndexOfRune converts a rune offset into the byte offset AdvanceAt takes.
// Editing works in runes so multi-byte characters stay whole, while the text
// package indexes by byte, and this is the seam between the two.
func byteIndexOfRune(s string, runeIndex int) int {
	if runeIndex <= 0 {
		return 0
	}
	n := 0
	for i := range s {
		if n == runeIndex {
			return i
		}
		n++
	}
	return len(s)
}

// fontH returns the text height used to vertically center labels: the face's line
// height when set, or the fixed debug-font cell height otherwise.
func (c *Context) fontH() float64 {
	if c.style.Face == nil {
		return charH
	}
	m := c.style.Face.Metrics()
	return m.HAscent + m.HDescent
}

// rowHeight is the height of a standard widget row. Without a face it is the
// style's RowH; with one it grows to fit the font's line height.
func (c *Context) rowHeight() float64 {
	if c.style.Face == nil {
		return c.style.RowH
	}
	h := c.fontH() + 2*c.style.Pad
	if h < c.style.RowH {
		h = c.style.RowH
	}
	return h
}

// advance records the just-drawn widget's geometry (so SameLine can use it) and
// moves the layout cursor to the next row.
func (c *Context) advance(w, h float64) {
	c.lastX = c.x
	c.lastY = c.y
	c.lastW = w
	if c.inPanel {
		r := c.x + w
		if r > c.panelMaxX {
			c.panelMaxX = r
		}
		b := c.y + h
		if b > c.panelMaxY {
			c.panelMaxY = b
		}
	}
	c.newlineH(h)
}

// newlineH advances the layout cursor to the next row, leaving room for a widget
// of the given height.
func (c *Context) newlineH(h float64) {
	c.y += h + c.style.Gap
	c.x = c.x0
}

// setScroll stores a list's scroll position, lazily creating the map.
func (c *Context) setScroll(id ID, v float64) {
	if c.scroll == nil {
		c.scroll = map[ID]float64{}
	}
	c.scroll[id] = v
}

func (c *Context) fill(x, y, w, h float64, col color.RGBA) {
	c.cmds = append(c.cmds, drawCmd{kind: cmdFill, x: x, y: y, w: w, h: h, col: col})
}

func (c *Context) border(x, y, w, h float64, col color.RGBA) {
	c.cmds = append(c.cmds, drawCmd{kind: cmdBorder, x: x, y: y, w: w, h: h, col: col})
}

func (c *Context) circle(x, y, r float64, col color.RGBA) {
	c.cmds = append(c.cmds, drawCmd{kind: cmdCircle, x: x, y: y, w: r, col: col})
}

func (c *Context) textAt(x, y float64, s string, col color.RGBA) {
	c.cmds = append(c.cmds, drawCmd{kind: cmdText, x: x, y: y, s: s, col: col})
}

func (c *Context) textClip(x, y float64, s string, col color.RGBA, clip image.Rectangle) {
	c.cmds = append(c.cmds, drawCmd{kind: cmdText, x: x, y: y, s: s, col: col, clip: clip})
}

func within(px, py, x, y, w, h float64) bool {
	return px >= x && px < x+w && py >= y && py < y+h
}

// InputFromEbiten samples the live ebiten input into an Input snapshot.
func InputFromEbiten() Input {
	mx, my := ebiten.CursorPosition()
	in := Input{
		MouseX:       float64(mx),
		MouseY:       float64(my),
		MouseDown:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		MouseClicked: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Backspace:    repeatKey(ebiten.KeyBackspace),
		Left:         repeatKey(ebiten.KeyArrowLeft),
		Right:        repeatKey(ebiten.KeyArrowRight),
		Up:           repeatKey(ebiten.KeyArrowUp),
		Down:         repeatKey(ebiten.KeyArrowDown),
		Home:         inpututil.IsKeyJustPressed(ebiten.KeyHome),
		End:          inpututil.IsKeyJustPressed(ebiten.KeyEnd),
		Enter:        inpututil.IsKeyJustPressed(ebiten.KeyEnter),
	}
	// A finger drives the same pointer fields as the mouse; see touch.go.
	var tx, ty int
	touches := ebiten.AppendTouchIDs(nil)
	active := len(touches) > 0
	if active {
		tx, ty = ebiten.TouchPosition(touches[0])
	}
	pressed := len(inpututil.AppendJustPressedTouchIDs(nil)) > 0
	in = pointer.apply(in, float64(tx), float64(ty), active, pressed)
	pts := make([]touchPoint, len(touches))
	for i, id := range touches {
		x, y := ebiten.TouchPositionF(id)
		pts[i] = touchPoint{id: int(id), x: x, y: y}
	}
	in = pointer.pinch(in, pts, ebiten.Tick())

	in.Chars = ebiten.AppendInputChars(nil)
	_, wy := ebiten.Wheel()
	in.WheelY = wy

	in.Shift = ebiten.IsKeyPressed(ebiten.KeyShift)
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		// A Ctrl/Cmd modifier is held: read shortcuts, and drop text input so the
		// letter is not also typed into a field.
		in.Chars = nil
		in.Copy = inpututil.IsKeyJustPressed(ebiten.KeyC)
		in.Cut = inpututil.IsKeyJustPressed(ebiten.KeyX)
		in.Paste = inpututil.IsKeyJustPressed(ebiten.KeyV)
		in.SelectAll = inpututil.IsKeyJustPressed(ebiten.KeyA)
		in.Undo = !in.Shift && inpututil.IsKeyJustPressed(ebiten.KeyZ) // leave Shift+Z for redo
	}
	return in
}

// repeatKey reports a key as pressed on the initial press and then on a steady
// repeat while held, so backspace and the arrow keys feel right while typing.
func repeatKey(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	if d == 1 {
		return true
	}
	return d >= 30 && (d-30)%4 == 0
}
