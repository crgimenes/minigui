package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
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
	for _, scene := range []func(){hero, buttons, textfield, textarea, combo, list, slider, windows, panel, theming, fonts} {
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

func loadFace() minigui.Face {
	defer report(false)
	r, err := http.Get(origin + "/font") // #nosec G107 -- the page's own server
	if err != nil {
		panic(err)
	}
	data, err := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if err != nil {
		panic(err)
	}
	src, err := text.NewGoTextFaceSourcesFromCollection(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return &text.GoTextFace{Source: src[0], Size: 16}
}

func main() {
	origin = js.Global().Get("location").Get("origin").String()
	face = loadFace()
	err := ebiten.RunGame(&game{})
	if err != nil {
		panic(err)
	}
}
