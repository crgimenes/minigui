package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/crgimenes/minigui"
)

type id = minigui.ID

func vga(i int) color.RGBA {
	var c color.RGBA
	c.A = 255
	_, err := fmt.Sscanf(minigui.VGAPalette[i], "#%02x%02x%02x", &c.R, &c.G, &c.B)
	if err != nil {
		panic(err)
	}
	return c
}

// scenes are the ones the project page runs live, by the name in its URL.
var scenes = map[string]func() *stage{
	"buttons":   buttonsScene,
	"combo":     comboScene,
	"hero":      heroScene,
	"list":      listScene,
	"panel":     panelScene,
	"slider":    sliderScene,
	"textarea":  textareaScene,
	"textfield": textfieldScene,
	"window":    windowsScene,
}

func svgIcon(body string) *minigui.Icon {
	return minigui.MustIcon([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">` + body + `</svg>`))
}

func heroScene() *stage {
	name, shape, col, size, filled := "sun", 0, 14, 40.0, true
	shapes := []string{"circle", "square"}
	win := minigui.Window{Title: "Shape", X: 16, Y: 16, Open: true, NoClose: true}
	s := newStage(520, 290, func(g *ctx) {
		if !g.BeginWindow(&win) {
			return
		}
		g.TextField("name", &name)
		g.Combo("shape", shapes, &shape)
		g.SameLine()
		if g.Toggle("fill", "filled", filled) {
			filled = !filled
		}
		for i := 8; i < 16; i++ {
			if i > 8 {
				g.SameLine()
			}
			if g.Swatch(id(fmt.Sprint(i)), vga(i), i == col) {
				col = i
			}
		}
		g.Label(fmt.Sprintf("size: %.0f", size))
		g.Slider("size", &size, 10, 80)
		g.EndWindow()
	})
	s.under = func(dst *ebiten.Image) {
		cx, cy, r, c := float32(385), float32(125), float32(size), vga(col)
		switch {
		case shape == 0 && filled:
			vector.FillCircle(dst, cx, cy, r, c, true)
		case shape == 0:
			vector.StrokeCircle(dst, cx, cy, r, 3, c, true)
		case filled:
			vector.FillRect(dst, cx-r, cy-r, 2*r, 2*r, c, true)
		default:
			vector.StrokeRect(dst, cx-r, cy-r, 2*r, 2*r, 3, c, true)
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(385-tw(name)/2, 235)
		op.ColorScale.ScaleWithColor(minigui.DefaultStyle().Text)
		text.Draw(dst, name, face, op)
	}
	return s
}

func hero() {
	s := heroScene()
	x, y := 22.0, 16+rh+6
	yCombo := y + rh + 4
	ySw := yCombo + rh + 4
	ySl := ySw + 22 + rh + 4
	comboW := max(tw("circle"), tw("square")) + 4 + tw("v") + 12
	s.wait(10)
	s.move(x+200*30/70, ySl+rh/2, 14)
	s.press()
	s.move(x+200*62/70, ySl+rh/2, 16)
	s.move(x+200*45/70, ySl+rh/2, 10)
	s.release()
	s.wait(5)
	s.click(x+4*22+9, ySw+9)
	s.click(x+20, yCombo+rh/2)
	s.click(x+20, yCombo+rh*2.5)
	s.click(x+comboW+4+20, yCombo+rh/2)
	s.move(x+tw("sun")+20, y+rh/2, 10)
	s.press()
	s.release()
	s.key(func(in *minigui.Input) { in.SelectAll = true }, 1)
	s.move(240, 250, 8)
	s.wait(4)
	s.typ("kite 凧")
	s.wait(30)
	s.gif("minigui.gif")
}

func buttonsScene() *stage {
	play := svgIcon(`<path d="M4 2 L14 8 L4 14 Z"/>`)
	stop := svgIcon(`<rect x="3" y="3" width="10" height="10"/>`)
	plus := svgIcon(`<path d="M7 2h2v5h5v2h-5v5h-2v-5h-5v-2h5z"/>`)
	ring := svgIcon(`<path fill-rule="evenodd" d="M8 1a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM8 4a4 4 0 1 1 0 8a4 4 0 1 1 0-8z"/>`)
	n, on, rec, col := 0, false, true, 9
	return newStage(400, 200, func(g *ctx) {
		g.Label("Label: static text, 日本語 too")
		if g.Button("inc", fmt.Sprintf("Button: %d", n)) {
			n++
		}
		g.SameLine()
		if g.Toggle("tog", "Toggle", on) {
			on = !on
		}
		g.IconButton("play", play, "play")
		g.SameLine()
		g.IconButton("stop", stop, "stop")
		g.SameLine()
		g.IconButton("add", plus, "")
		g.SameLine()
		if g.IconToggle("rec", ring, "IconToggle", rec) {
			rec = !rec
		}
		g.Label("Swatch:")
		for i := range 16 {
			if i%8 != 0 {
				g.SameLine()
			}
			if g.Swatch(id(fmt.Sprint(i)), vga(i), i == col) {
				col = i
			}
		}
	})
}

func buttons() {
	s := buttonsScene()
	y1 := 16 + rh + 4
	y2 := y1 + rh + 4
	ySw := y2 + 2*(rh+4)
	bw := tw("Button: 0") + 12
	s.wait(8)
	s.click(16+bw/2, y1+rh/2)
	s.press()
	s.release()
	s.wait(4)
	s.press()
	s.release()
	s.wait(6)
	s.click(16+bw+4+25, y1+rh/2)
	pw := 16 + 4 + 12.0
	xr := 16 + pw + tw("play") + 4 + pw + tw("stop") + 4 + 28 + 4
	s.click(xr+50, y2+rh/2)
	s.click(16+4*22+9, ySw+22+9)
	s.wait(20)
	s.gif("buttons.gif")
}

func textfieldScene() *stage {
	v := ""
	return newStage(400, 100, func(g *ctx) {
		g.Label("TextField")
		g.TextField("f", &v)
		g.SameLine()
		g.Label(fmt.Sprintf("%d runes", len([]rune(v))))
	})
}

func textfield() {
	s := textfieldScene()
	y := 16 + rh + 4 + rh/2
	s.wait(6)
	s.click(60, y)
	s.move(340, 60, 6)
	s.typ("hello wrld")
	s.key(func(in *minigui.Input) { in.Left = true }, 3)
	s.typ("o")
	s.key(func(in *minigui.Input) { in.End = true }, 1)
	s.wait(6)
	s.key(func(in *minigui.Input) { in.Left, in.Shift = true, true }, 5)
	s.wait(8)
	s.typ("日本語, long text scrolls")
	s.wait(24)
	s.gif("textfield.gif")
}

func textareaScene() *stage {
	v := ""
	return newStage(300, 150, func(g *ctx) {
		g.Label("TextArea")
		g.TextArea("a", &v, 4)
	})
}

func textarea() {
	s := textareaScene()
	top := 16 + rh + 4
	s.wait(6)
	s.click(60, top+20)
	s.move(262, 110, 6)
	s.typ("first line\nsecond line\nthird")
	s.wait(8)
	s.key(func(in *minigui.Input) { in.Up, in.Shift = true, true }, 1)
	s.wait(6)
	s.key(func(in *minigui.Input) { in.Up, in.Shift = true, true }, 1)
	s.wait(12)
	s.typ("!")
	s.wait(12)
	s.key(func(in *minigui.Input) { in.Undo = true }, 1)
	s.wait(24)
	s.gif("textarea.gif")
}

func comboScene() *stage {
	items, sel, on := []string{"0.1 mm", "1 mm", "10 mm"}, 1, false
	return newStage(300, 176, func(g *ctx) {
		g.Label("Combo")
		g.Combo("c", items, &sel)
		if g.Toggle("t", "drawn below the list", on) {
			on = !on
		}
		g.Label("step: " + items[sel])
	})
}

func combo() {
	s := comboScene()
	y := 16 + rh + 4
	s.wait(6)
	s.click(40, y+rh/2)
	s.move(44, y+rh*1.5, 6)
	s.wait(3)
	s.click(48, y+rh*3.5)
	s.wait(10)
	s.click(40, y+rh/2)
	s.click(44, y+rh*1.5)
	s.wait(20)
	s.gif("combo.gif")
}

func listScene() *stage {
	names := []string{"black", "blue", "green", "cyan", "red", "magenta", "brown", "light gray", "dark gray", "light blue", "light green", "light cyan", "light red", "light magenta", "yellow", "white"}
	files := []string{"main.go", "panel.go", "list.go", "combo.go"}
	a, b := 0, 1
	var slots []minigui.IconSlot
	s := newStage(440, 230, func(g *ctx) {
		g.Label("List and ListWithIcons")
		g.List("l", files, &a)
		g.SameLine()
		_, _, slots = g.ListWithIcons("i", names, &b, 16)
	})
	s.over = func(dst *ebiten.Image) {
		for _, sl := range slots {
			vector.FillRect(dst, float32(sl.X), float32(sl.Y), float32(sl.Size), float32(sl.Size), vga(sl.Index), false)
			vector.StrokeRect(dst, float32(sl.X), float32(sl.Y), float32(sl.Size), float32(sl.Size), 1, minigui.DefaultStyle().Border, false)
		}
	}
	return s
}

func list() {
	s := listScene()
	y := 16 + rh + 4
	s.wait(6)
	s.click(70, y+rh*2.5)
	s.click(320, y+rh*3.5)
	for range 8 {
		s.in.WheelY = -1
		s.wait(3)
	}
	s.wait(4)
	s.click(320, y+rh*4.5)
	for range 8 {
		s.in.WheelY = 1
		s.wait(2)
	}
	s.wait(20)
	s.gif("list.gif")
}

func sliderScene() *stage {
	v := 40.0
	return newStage(300, 100, func(g *ctx) {
		g.Label(fmt.Sprintf("Slider: %3.0f%%", v))
		g.Slider("v", &v, 0, 100)
	})
}

func slider() {
	s := sliderScene()
	y := 16 + rh + 4 + rh/2
	s.wait(6)
	s.move(16+80, y, 12)
	s.press()
	s.move(16+180, y, 14)
	s.move(16+50, y+14, 18)
	s.release()
	s.wait(4)
	s.click(16+130, y)
	s.wait(20)
	s.gif("slider.gif")
}

func windowsScene() *stage {
	tools := minigui.Window{Title: "Tools", X: 24, Y: 60, Open: true}
	info := minigui.Window{Title: "Info", X: 230, Y: 60, Open: true}
	draw, erase := true, false
	return newStage(440, 260, func(g *ctx) {
		if g.Button("open", "open Info") {
			info.Open = true
		}
		if g.BeginWindow(&tools) {
			if g.Toggle("d", "draw", draw) {
				draw, erase = true, false
			}
			if g.Toggle("e", "erase", erase) {
				draw, erase = false, true
			}
			g.Label("drag the title bar")
			g.EndWindow()
		}
		if g.BeginWindow(&info) {
			g.Label("x closes the window")
			g.Label("state is the caller's")
			g.EndWindow()
		}
	})
}

func windows() {
	s := windowsScene()
	infoW := max(tw("x closes the window"), tw("state is the caller's")) + 12
	s.wait(8)
	s.move(60, 60+rh/2, 10)
	s.press()
	s.move(60, 116+rh/2, 14)
	s.release()
	s.wait(4)
	s.move(260, 60+rh/2, 10)
	s.press()
	s.move(230, 30+rh/2, 12)
	s.release()
	s.wait(4)
	s.click(200+infoW-rh/2, 30+rh/2)
	s.wait(8)
	s.click(50, 16+rh/2)
	s.wait(20)
	s.gif("window.gif")
}

func panelScene() *stage {
	drawing, sel := true, 0
	return newStage(164, 196, func(g *ctx) {
		g.BeginPanel("Tools", 16, 16)
		g.SetItemWidth(120)
		if g.Toggle("draw", "Draw", drawing) {
			drawing = true
		}
		if g.Toggle("erase", "Erase", !drawing) {
			drawing = false
		}
		g.Combo("size", []string{"small", "large"}, &sel)
		g.Button("clear", "Clear")
		g.EndPanel()
	})
}

func panel() {
	s := panelScene()
	s.still, s.in.MouseX = true, -1
	s.wait(1)
	s.png("panel.png")
}

func sample(g *ctx, title string, x float64) {
	name, v, on, sel := "a field", 60.0, true, 1
	g.BeginPanel(title, x, 16)
	g.TextField("n", &name)
	g.Slider("v", &v, 0, 100)
	g.Button("b", "Button")
	g.SameLine()
	g.Toggle("t", "Toggle", on)
	g.List("l", []string{"one", "two", "three"}, &sel)
	g.EndPanel()
}

func theming() {
	rgb := func(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }
	light := minigui.DefaultStyle()
	light.Face = face
	light.Text, light.Border = rgb(0x202830), rgb(0x8896a4)
	light.Button, light.ButtonHot, light.ButtonOn = rgb(0xdde3e9), rgb(0xb9d2ec), rgb(0x9cc4ee)
	light.Field, light.Focus, light.Selection = rgb(0xf7f9fb), rgb(0x1a6fc4), rgb(0xb9d2ec)
	amber := minigui.DefaultStyle()
	amber.Face = face
	amber.Text, amber.Border = rgb(0xffc266), rgb(0x8a5a1c)
	amber.Button, amber.ButtonHot, amber.ButtonOn = rgb(0x2a1a08), rgb(0x4a2e0c), rgb(0x5c390e)
	amber.Field, amber.Focus, amber.Selection = rgb(0x140c04), rgb(0xffa020), rgb(0x5c390e)
	amber.Gap = 8
	var c2, c3 ctx
	c2.SetStyle(light)
	c3.SetStyle(amber)
	s := newStage(712, 264, func(g *ctx) { sample(g, "DefaultStyle", 16) })
	s.over = func(dst *ebiten.Image) {
		off := minigui.Input{MouseX: -1, MouseY: -1}
		c2.Begin(off, 0, 0)
		sample(&c2, "light", 250)
		c2.End()
		c2.Render(dst)
		c3.Begin(off, 0, 0)
		sample(&c3, "amber, wider gap", 484)
		c3.End()
		c3.Render(dst)
	}
	s.still, s.in.MouseX = true, -1
	s.wait(1)
	s.png("theming.png")
}

func faces() {
	var dbg ctx
	name := "caret follows"
	draw := func(g *ctx, title, l string, x float64) {
		g.BeginPanel(title, x, 16)
		g.Label(l)
		g.TextField("n", &name)
		g.Button("b", "Button")
		g.EndPanel()
	}
	s := newStage(478, 164, func(g *ctx) { draw(g, "SystemFace(16)", "Japanese: 日本語", 250) })
	s.over = func(dst *ebiten.Image) {
		dbg.Begin(minigui.Input{MouseX: -1, MouseY: -1}, 0, 0)
		draw(&dbg, "debug font", "ASCII only", 16)
		dbg.End()
		dbg.Render(dst)
	}
	s.still, s.in.MouseX = true, -1
	s.wait(1)
	s.png("fonts.png")
}

// social is the card GitHub and the project page show when a link is shared:
// 1280x640, with everything that matters inside a 40 px margin.
func social() {
	const k = 1.75
	src := face.(*text.GoTextFace).Source
	sized := func(px float64) minigui.Face { return &text.GoTextFace{Source: src, Size: px} }
	st := minigui.DefaultStyle()
	st.Face = sized(16 * k)
	st.RowH, st.Pad, st.Gap, st.FieldW = st.RowH*k, st.Pad*k, st.Gap*k, 330
	name, shape, size, tool, filled := "kite 凧", 0, 62.0, 1, true
	win := minigui.Window{Title: "Shape", X: 700, Y: 70, Open: true}
	s := newStage(1280, 640, func(g *ctx) {
		if !g.BeginWindow(&win) {
			return
		}
		g.TextField("name", &name)
		g.Combo("shape", []string{"circle", "square"}, &shape)
		g.SameLine()
		g.Toggle("fill", "filled", filled)
		g.Label(fmt.Sprintf("size: %.0f", size))
		g.Slider("size", &size, 10, 80)
		g.List("tool", []string{"draw", "erase", "select"}, &tool)
		g.Button("apply", "Apply")
		g.SameLine()
		g.Button("cancel", "Cancel")
		g.EndWindow()
	})
	s.gui.SetStyle(st)
	s.under = func(dst *ebiten.Image) {
		vector.FillCircle(dst, 1098, 462, 130, vga(14), true)
		line := func(t string, size, y float64, c color.Color) {
			op := &text.DrawOptions{}
			op.GeoM.Translate(72, y)
			op.ColorScale.ScaleWithColor(c)
			text.Draw(dst, t, sized(size), op)
		}
		line("minigui", 124, 150, st.Focus)
		line("Immediate-mode GUI", 44, 322, st.Text)
		line("for Ebitengine, in Go", 44, 382, st.Text)
		line("github.com/crgimenes/minigui", 27, 490, st.Text)
	}
	s.still, s.in.MouseX = true, -1
	s.wait(1)
	s.png("social.png")
}
