package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"sort"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/crgimenes/minigui"
)

const frameDelay = 5 // hundredths of a second

var (
	face minigui.Face
	rh   float64 // row height the toolkit derives from face
	bg   = color.RGBA{0x10, 0x16, 0x1e, 0xff}
)

type ctx = minigui.Context

func tw(s string) float64 { return text.AdvanceAt(s, len(s), face) }

// stage runs one scene on an offscreen image, keeping every frame.
type stage struct {
	w, h   int
	gui    ctx
	in     minigui.Input
	under  func(*ebiten.Image) // what the host draws below the GUI
	body   func(*ctx)
	over   func(*ebiten.Image) // and above it
	img    *ebiten.Image
	frames []*image.RGBA
	still  bool
}

func newStage(w, h int, body func(*ctx)) *stage {
	s := &stage{w: w, h: h, body: body, img: ebiten.NewImage(w, h)}
	s.gui.SetFace(face)
	s.in.MouseX, s.in.MouseY = float64(w)-30, float64(h)-30
	return s
}

func (s *stage) step() {
	s.gui.Begin(s.in, 16, 16)
	s.body(&s.gui)
	s.gui.End()
	s.paint(s.img)
	if !s.still {
		pointer(s.img, s.in.MouseX, s.in.MouseY)
	}
	f := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
	s.img.ReadPixels(f.Pix)
	s.frames = append(s.frames, f)
	s.in = minigui.Input{MouseX: s.in.MouseX, MouseY: s.in.MouseY, MouseDown: s.in.MouseDown}
}

func (s *stage) paint(dst *ebiten.Image) {
	dst.Fill(bg)
	if s.under != nil {
		s.under(dst)
	}
	s.gui.Render(dst)
	if s.over != nil {
		s.over(dst)
	}
}

func (s *stage) wait(n int) {
	for range n {
		s.step()
	}
}

func (s *stage) move(x, y float64, n int) {
	x0, y0 := s.in.MouseX, s.in.MouseY
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		t = t * t * (3 - 2*t)
		s.in.MouseX, s.in.MouseY = x0+(x-x0)*t, y0+(y-y0)*t
		s.step()
	}
}

func (s *stage) press() {
	s.in.MouseDown, s.in.MouseClicked = true, true
	s.step()
}

func (s *stage) release() {
	s.in.MouseDown = false
	s.step()
}

func (s *stage) click(x, y float64) {
	s.move(x, y, 10)
	s.wait(3)
	s.press()
	s.release()
	s.wait(6)
}

func (s *stage) typ(t string) {
	for _, r := range t {
		if r == '\n' {
			s.key(func(in *minigui.Input) { in.Enter = true }, 1)
			continue
		}
		s.in.Chars = []rune{r}
		s.wait(2)
	}
}

func (s *stage) key(f func(*minigui.Input), n int) {
	for range n {
		f(&s.in)
		s.wait(2)
	}
}

func pointer(dst *ebiten.Image, x, y float64) {
	pts := [][2]float32{{0, 0}, {0, 16}, {3.8, 12.6}, {6.4, 18.2}, {8.8, 17.1}, {6.3, 11.6}, {11.4, 11.6}}
	var p vector.Path
	for i, q := range pts {
		if i == 0 {
			p.MoveTo(float32(x)+q[0], float32(y)+q[1])
			continue
		}
		p.LineTo(float32(x)+q[0], float32(y)+q[1])
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.Black)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 2.5, LineJoin: vector.LineJoinRound}, op)
	op = &vector.DrawPathOptions{AntiAlias: true}
	vector.FillPath(dst, &p, nil, op)
}

// await blocks until p settles. The browser's own fetch is enough here, and
// net/http's client would add over 1 MB to what the project page downloads.
func await(p js.Value) js.Value {
	type result struct {
		v  js.Value
		ok bool
	}
	ch := make(chan result, 1)
	settle := func(ok bool) js.Func {
		return js.FuncOf(func(_ js.Value, args []js.Value) any {
			ch <- result{args[0], ok}
			return nil
		})
	}
	resolve, reject := settle(true), settle(false)
	defer resolve.Release()
	defer reject.Release()
	p.Call("then", resolve, reject)
	r := <-ch
	if !r.ok {
		panic(r.v.Call("toString").String())
	}
	return r.v
}

func fetch(path string, opts map[string]any) js.Value {
	r := await(js.Global().Call("fetch", path, opts))
	if !r.Get("ok").Bool() {
		panic(fmt.Sprintf("%s: HTTP %d", path, r.Get("status").Int()))
	}
	return r
}

func post(path string, data []byte) {
	body := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(body, data)
	fetch(path, map[string]any{"method": "POST", "body": body})
}

func (s *stage) png(name string) {
	var b bytes.Buffer
	err := png.Encode(&b, s.frames[len(s.frames)-1])
	if err != nil {
		panic(err)
	}
	post("/save/"+name, b.Bytes())
}

// gif stores only the rectangle that changed, over one palette for the clip.
func (s *stage) gif(name string) {
	count := map[color.RGBA]int{}
	for _, f := range s.frames {
		for i := 0; i < len(f.Pix); i += 4 {
			count[color.RGBA{f.Pix[i], f.Pix[i+1], f.Pix[i+2], 255}]++
		}
	}
	cols := make([]color.RGBA, 0, len(count))
	for c := range count {
		cols = append(cols, c)
	}
	sort.Slice(cols, func(i, j int) bool {
		if count[cols[i]] != count[cols[j]] {
			return count[cols[i]] > count[cols[j]]
		}
		a, b := cols[i], cols[j]
		return int(a.R)<<16|int(a.G)<<8|int(a.B) < int(b.R)<<16|int(b.G)<<8|int(b.B)
	})
	pal := color.Palette{}
	for _, c := range cols[:min(256, len(cols))] {
		pal = append(pal, c)
	}
	idx := map[color.RGBA]uint8{}
	for _, c := range cols {
		idx[c] = uint8(pal.Index(c))
	}
	g := &gif.GIF{Config: image.Config{ColorModel: pal, Width: s.w, Height: s.h}}
	var prev *image.RGBA
	for _, f := range s.frames {
		r := f.Rect
		if prev != nil {
			r = diff(prev, f)
			if r.Empty() {
				g.Delay[len(g.Delay)-1] += frameDelay
				continue
			}
		}
		p := image.NewPaletted(r, pal)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				c := f.RGBAAt(x, y)
				c.A = 255
				p.SetColorIndex(x, y, idx[c])
			}
		}
		g.Image = append(g.Image, p)
		g.Delay = append(g.Delay, frameDelay)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
		prev = f
	}
	var b bytes.Buffer
	err := gif.EncodeAll(&b, g)
	if err != nil {
		panic(err)
	}
	post("/save/"+name, b.Bytes())
}

func diff(a, b *image.RGBA) image.Rectangle {
	r := image.Rectangle{}
	for y := range a.Rect.Dy() {
		for x := range a.Rect.Dx() {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}
