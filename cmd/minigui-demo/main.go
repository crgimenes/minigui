// Command minigui-demo is a sandbox for the minigui package: a panel with a
// label, a button and an editable text field, so the immediate-mode toolkit can
// be exercised on its own. It loads a system font so non-Latin text (Japanese
// here) renders, falling back to the built-in debug font when none is found.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/crgimenes/minigui"
)

type demo struct {
	gui    minigui.Context
	count  int
	name   string
	notes  string
	items  []string
	sel    int
	volume float64
	step   int
	zoom   float64
}

func (d *demo) Update() error {
	in := minigui.InputFromEbiten()
	if in.Pinch > 0 {
		d.zoom *= in.Pinch
	}
	d.gui.Begin(in, 40, 40)
	d.gui.Label("minigui demo — 日本語 / CJK")
	if d.gui.Button("inc", fmt.Sprintf("count: %d", d.count)) {
		d.count++
	}
	d.gui.TextField("name", &d.name)
	d.gui.Label(fmt.Sprintf("volume: %3.0f%%", d.volume))
	d.gui.Slider("volume", &d.volume, 0, 100)
	d.gui.Combo("step", []string{"0.1 mm", "1 mm", "10 mm"}, &d.step)
	d.gui.List("items", d.items, &d.sel)
	d.gui.Label(fmt.Sprintf("selected: %s", d.items[d.sel]))
	d.gui.Label(fmt.Sprintf("pinch zoom: x%.2f", d.zoom))
	d.gui.Label("notes (multi-line):")
	d.gui.TextArea("notes", &d.notes, 4)
	d.gui.End()
	return nil
}

func (d *demo) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x06, 0x08, 0x0c, 0xff})
	d.gui.Render(screen)
}

func (d *demo) Layout(int, int) (int, int) {
	return 520, 620
}

func main() {
	items := make([]string, 12)
	for i := range items {
		items[i] = fmt.Sprintf("item %02d", i)
	}

	d := &demo{name: "world", notes: "type here\nmultiple lines\nshift+arrows select", items: items, volume: 40, zoom: 1}
	face, err := minigui.SystemFace(16)
	if err != nil {
		log.Printf("minigui-demo: %v; using debug font", err)
	} else {
		d.gui.SetFace(face)
	}

	ebiten.SetWindowSize(520, 620)
	ebiten.SetWindowTitle("minigui demo")
	err = ebiten.RunGame(d)
	if err != nil {
		panic(err)
	}
}
