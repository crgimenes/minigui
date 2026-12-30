package main

import (
	"bytes"
	"fmt"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/crgimenes/minigui"
)

// game exists because pixels can only be read back once Ebitengine is running;
// the first Update renders every scene.
type game struct{ done bool }

func (g *game) Update() error {
	if g.done {
		return nil
	}
	g.done = true
	defer report(true)
	st := minigui.DefaultStyle()
	m := face.Metrics()
	rh = max(st.RowH, m.HAscent+m.HDescent+2*st.Pad)
	for _, scene := range []func(){hero, buttons, textfield, textarea, combo, list, slider, windows, panel, theming, faces, social} {
		scene()
	}
	return nil
}

func (g *game) Draw(*ebiten.Image) {}

func (g *game) Layout(int, int) (w, h int) { return 100, 100 }

// report ends the run with the panic being recovered, if any, or with an empty
// body for success once the last scene is done.
func report(last bool) {
	r := recover()
	switch {
	case r != nil:
		post("/done", fmt.Append(nil, r))
	case last:
		post("/done", nil)
	}
}

func parseFace(data []byte) *text.GoTextFace {
	src, err := text.NewGoTextFaceSourcesFromCollection(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return &text.GoTextFace{Source: src[0], Size: 16}
}

func loadFace() *text.GoTextFace {
	defer report(false)
	buf := js.Global().Get("Uint8Array").New(await(fetch("/font", nil).Call("arrayBuffer")))
	data := make([]byte, buf.Length())
	js.CopyBytesToGo(data, buf)
	return parseFace(data)
}

func main() {
	var g ebiten.Game = &game{}
	// play.html names the scene to run live; the page this command serves does not.
	scene := js.Global().Get("miniguiScene")
	if scene.IsUndefined() {
		face = loadFace()
	} else {
		face = snugFace{parseFace(fonts.MPlus1pRegular_ttf)}
		build := scenes[scene.String()]
		if build == nil {
			panic("no such scene: " + scene.String())
		}
		g = live{build()}
	}
	err := ebiten.RunGame(g)
	if err != nil {
		panic(err)
	}
}
