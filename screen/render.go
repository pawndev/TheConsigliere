package screen

import (
	"fmt"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

var (
	colorBg      = sdl.Color{R: 10, G: 10, B: 10, A: 255}
	colorTitle   = sdl.Color{R: 200, G: 160, B: 60, A: 255}  // amber
	colorPress   = sdl.Color{R: 100, G: 220, B: 100, A: 255} // green
	colorRelease = sdl.Color{R: 180, G: 80, B: 80, A: 255}   // red
	colorMeta    = sdl.Color{R: 120, G: 120, B: 120, A: 255} // grey
	colorHint    = sdl.Color{R: 80, G: 80, B: 80, A: 255}
)

func (s *InputLogger) render() {
	w := gaba.GetWindow()
	r := renderer()
	if r == nil {
		return
	}

	W := w.GetWidth()
	H := w.GetHeight()

	r.SetDrawColor(colorBg.R, colorBg.G, colorBg.B, colorBg.A)
	r.Clear()

	margin := int32(20)
	y := margin

	y = drawText(r, s.font, "TheConsigliere — input log", W/2, y, colorTitle, true)
	y += 4

	r.SetDrawColor(colorTitle.R, colorTitle.G, colorTitle.B, colorTitle.A)
	r.DrawLine(margin, y, W-margin, y)
	y += 8

	start := 0
	if len(s.events) > maxVisible {
		start = len(s.events) - maxVisible
	}
	for _, e := range s.events[start:] {
		c := colorMeta
		if e.Action == "PRESS" {
			c = colorPress
		} else if e.Action == "RELEASE" {
			c = colorRelease
		}
		y = drawText(r, s.font, e.String(), margin, y, c, false)
	}

	remaining := inactivityLimit - time.Since(s.lastInput)
	if remaining < 0 {
		remaining = 0
	}
	hint := fmt.Sprintf("ESC or close window to quit  —  auto-exit in %.0fs", remaining.Seconds())
	drawText(r, s.font, hint, W/2, H-margin-20, colorHint, true)

	w.Present()
}

func drawText(r *sdl.Renderer, font *ttf.Font, text string, x, y int32, color sdl.Color, center bool) int32 {
	if text == "" {
		_, h, _ := font.SizeUTF8(" ")
		return y + int32(h) + 2
	}
	surface, err := font.RenderUTF8Blended(text, color)
	if err != nil {
		return y + 20
	}
	defer surface.Free()

	texture, err := r.CreateTextureFromSurface(surface)
	if err != nil {
		return y + 20
	}
	defer texture.Destroy()

	w, h := surface.W, surface.H
	destX := x
	if center {
		destX = x - w/2
	}
	r.Copy(texture, nil, &sdl.Rect{X: destX, Y: y, W: w, H: h})
	return y + h + 2
}
