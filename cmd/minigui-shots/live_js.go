package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/crgimenes/minigui"
)

// snugFace trims the tall line box of the M+ font to the one the recordings
// were laid out with, so the scenes fit the same sizes live.
type snugFace struct{ *text.GoTextFace }

func (snugFace) Metrics() text.Metrics { return text.Metrics{HAscent: 14, HDescent: 2} }

// live runs a scene with the visitor's own input, for the project page.
type live struct{ *stage }

func (l live) Update() error {
	l.gui.Begin(minigui.InputFromEbiten(), 16, 16)
	l.body(&l.gui)
	l.gui.End()
	return nil
}

func (l live) Draw(screen *ebiten.Image) { l.paint(screen) }

func (l live) Layout(int, int) (w, h int) { return l.w, l.h }
